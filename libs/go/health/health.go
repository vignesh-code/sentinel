// Package health serves the two health endpoints every Sentinel service has.
//
// # Why two endpoints
//
// They answer different questions, asked by different callers:
//
//	GET /healthz  liveness:  "Is the process alive, or stuck?"
//	              If this fails, the orchestrator RESTARTS the container.
//	              It never checks dependencies.
//
//	GET /readyz   readiness: "Can I take traffic right now?"
//	              If this fails, traffic is routed AWAY, but nothing restarts.
//	              It checks dependencies (Postgres, Kafka, ...).
//
// Example of why they must not be mixed: Postgres restarts and is down for 30
// seconds. If /healthz pinged Postgres, every service would be declared dead
// and restarted at once, turning a 30-second database blip into a full
// outage. With the split, /readyz returns 503 so traffic pauses, /healthz
// stays 200 so nothing restarts, and everything resumes when Postgres is back.
//
// # Usage
//
//	h := health.New(health.Options{CheckTimeout: 2 * time.Second})
//	h.Register("postgres", func(ctx context.Context) error {
//		return db.PingContext(ctx)
//	})
//	h.Mount(mux) // adds GET /healthz and GET /readyz
//
//	// On SIGTERM, before stopping the server:
//	h.MarkShuttingDown()
package health

import (
	"context"
	"encoding/json"
	"net/http"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

// CheckFunc reports whether one dependency is usable. It must return when ctx
// is done; ctx carries the per-check timeout.
type CheckFunc func(ctx context.Context) error

// DefaultCheckTimeout is used when Options.CheckTimeout is zero.
const DefaultCheckTimeout = 2 * time.Second

// Response statuses.
const (
	StatusOK           = "ok"
	StatusUnavailable  = "unavailable"
	StatusShuttingDown = "shutting_down"
)

// Options configures New.
type Options struct {
	// CheckTimeout bounds each readiness check. A dependency that doesn't
	// answer in time counts as down, so /readyz itself always answers quickly.
	CheckTimeout time.Duration
}

// Response is the JSON body of both endpoints.
type Response struct {
	Status string `json:"status"`
	// Checks maps each dependency to "ok" or its error message (readiness only).
	Checks map[string]string `json:"checks,omitempty"`
}

// Checker holds the readiness checks and the shutdown flag. It is safe for
// concurrent use.
type Checker struct {
	timeout      time.Duration
	mu           sync.RWMutex
	checks       map[string]CheckFunc
	shuttingDown atomic.Bool
}

// New returns a Checker with no checks registered.
func New(opts Options) *Checker {
	timeout := opts.CheckTimeout
	if timeout <= 0 {
		timeout = DefaultCheckTimeout
	}
	return &Checker{timeout: timeout, checks: make(map[string]CheckFunc)}
}

// Register adds a readiness check. It panics on an empty name, a nil check or
// a duplicate name: those are wiring mistakes that should stop the service at
// startup, not show up later as a confusing health result.
func (c *Checker) Register(name string, check CheckFunc) {
	if name == "" || check == nil {
		panic("health: Register needs a name and a check")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, exists := c.checks[name]; exists {
		panic("health: check registered twice: " + name)
	}
	c.checks[name] = check
}

// MarkShuttingDown makes readiness fail from now on, while liveness keeps
// passing.
//
// Why: on SIGTERM a service should stop receiving NEW requests, finish the
// ones in flight, then exit (graceful shutdown). Failing readiness first tells
// the load balancer to stop routing to this instance; liveness staying 200
// means nothing kills the process while it drains.
func (c *Checker) MarkShuttingDown() {
	c.shuttingDown.Store(true)
}

// Mount registers GET /healthz and GET /readyz on mux.
func (c *Checker) Mount(mux *http.ServeMux) {
	mux.Handle("GET /healthz", c.LivenessHandler())
	mux.Handle("GET /readyz", c.ReadinessHandler())
}

// LivenessHandler always answers 200 while the process can serve HTTP at all.
func (c *Checker) LivenessHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, Response{Status: StatusOK})
	})
}

// ReadinessHandler runs every check concurrently, each with the configured
// timeout, and answers 200 if all pass or 503 naming the ones that failed.
func (c *Checker) ReadinessHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if c.shuttingDown.Load() {
			writeJSON(w, http.StatusServiceUnavailable, Response{Status: StatusShuttingDown})
			return
		}

		results := c.run(r.Context())
		resp := Response{Status: StatusOK, Checks: results}
		code := http.StatusOK
		for _, result := range results {
			if result != StatusOK {
				resp.Status = StatusUnavailable
				code = http.StatusServiceUnavailable
				break
			}
		}
		writeJSON(w, code, resp)
	})
}

// run executes all checks in parallel, so total time is the slowest check,
// not the sum of all of them.
func (c *Checker) run(ctx context.Context) map[string]string {
	c.mu.RLock()
	names := make([]string, 0, len(c.checks))
	for name := range c.checks {
		names = append(names, name)
	}
	sort.Strings(names)
	checks := make([]CheckFunc, len(names))
	for i, name := range names {
		checks[i] = c.checks[name]
	}
	c.mu.RUnlock()

	results := make([]string, len(names))
	var wg sync.WaitGroup
	for i, check := range checks {
		wg.Go(func() {
			results[i] = c.runOne(ctx, check)
		})
	}
	wg.Wait()

	out := make(map[string]string, len(names))
	for i, name := range names {
		out[name] = results[i]
	}
	return out
}

// runOne runs one check with a timeout. If the check ignores its context and
// keeps running, the timeout still wins: the endpoint answers on time and the
// stray goroutine finishes in the background.
func (c *Checker) runOne(ctx context.Context, check CheckFunc) string {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	done := make(chan error, 1) // buffered, so a late check never blocks forever
	go func() { done <- check(ctx) }()

	select {
	case err := <-done:
		if err != nil {
			return err.Error()
		}
		return StatusOK
	case <-ctx.Done():
		return ctx.Err().Error()
	}
}

func writeJSON(w http.ResponseWriter, code int, body Response) {
	w.Header().Set("Content-Type", "application/json")
	// Health answers must always be fresh, never served from a cache.
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(body) // the client may be gone; nothing to do then
}
