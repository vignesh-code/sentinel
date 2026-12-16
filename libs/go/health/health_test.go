package health_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/vignesh-code/sentinel/libs/go/health"
)

// get calls a path on a mux without starting a real server: httptest records
// the response in memory.
func get(t *testing.T, mux *http.ServeMux, path string) (int, health.Response) {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q", ct)
	}
	var body health.Response
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not JSON: %v: %s", err, rec.Body.String())
	}
	return rec.Code, body
}

func ok(context.Context) error { return nil }

func TestReadiness(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		checks     map[string]health.CheckFunc
		wantCode   int
		wantStatus string
		wantChecks map[string]string
	}{
		{
			name:       "no checks means ready",
			wantCode:   http.StatusOK,
			wantStatus: health.StatusOK,
		},
		{
			name:       "all checks pass",
			checks:     map[string]health.CheckFunc{"postgres": ok, "kafka": ok},
			wantCode:   http.StatusOK,
			wantStatus: health.StatusOK,
			wantChecks: map[string]string{"postgres": "ok", "kafka": "ok"},
		},
		{
			name: "one failing check makes the service unavailable",
			checks: map[string]health.CheckFunc{
				"postgres": func(context.Context) error { return errors.New("connection refused") },
				"kafka":    ok,
			},
			wantCode:   http.StatusServiceUnavailable,
			wantStatus: health.StatusUnavailable,
			wantChecks: map[string]string{"postgres": "connection refused", "kafka": "ok"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			h := health.New(health.Options{})
			for name, check := range tt.checks {
				h.Register(name, check)
			}
			mux := http.NewServeMux()
			h.Mount(mux)

			code, body := get(t, mux, "/readyz")
			if code != tt.wantCode || body.Status != tt.wantStatus {
				t.Errorf("got %d %q, want %d %q", code, body.Status, tt.wantCode, tt.wantStatus)
			}
			for name, want := range tt.wantChecks {
				if body.Checks[name] != want {
					t.Errorf("check %s = %q, want %q", name, body.Checks[name], want)
				}
			}
		})
	}
}

// Liveness never depends on checks: a dead database must not get the
// service restarted.
func TestLivenessIgnoresChecks(t *testing.T) {
	t.Parallel()

	h := health.New(health.Options{})
	h.Register("postgres", func(context.Context) error { return errors.New("down") })
	mux := http.NewServeMux()
	h.Mount(mux)

	code, body := get(t, mux, "/healthz")
	if code != http.StatusOK || body.Status != health.StatusOK {
		t.Errorf("liveness = %d %q, want 200 ok", code, body.Status)
	}
}

// A check that hangs (and even ignores its context) must not hang /readyz.
func TestSlowCheckTimesOut(t *testing.T) {
	t.Parallel()

	release := make(chan struct{})
	t.Cleanup(func() { close(release) }) // let the stray goroutine finish

	h := health.New(health.Options{CheckTimeout: 50 * time.Millisecond})
	h.Register("stuck", func(context.Context) error {
		<-release // ignores ctx on purpose: the worst case
		return nil
	})
	h.Register("fast", ok)
	mux := http.NewServeMux()
	h.Mount(mux)

	start := time.Now()
	code, body := get(t, mux, "/readyz")
	elapsed := time.Since(start)

	if code != http.StatusServiceUnavailable {
		t.Errorf("code = %d, want 503", code)
	}
	if body.Checks["stuck"] != context.DeadlineExceeded.Error() {
		t.Errorf("stuck = %q, want %q", body.Checks["stuck"], context.DeadlineExceeded.Error())
	}
	if body.Checks["fast"] != "ok" {
		t.Errorf("fast = %q", body.Checks["fast"])
	}
	if elapsed > time.Second {
		t.Errorf("readiness took %v; the timeout should cap it near 50ms", elapsed)
	}
}

// Checks run in parallel: three 100ms checks take ~100ms, not ~300ms.
func TestChecksRunConcurrently(t *testing.T) {
	t.Parallel()

	slow := func(ctx context.Context) error {
		select {
		case <-time.After(100 * time.Millisecond):
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	h := health.New(health.Options{CheckTimeout: time.Second})
	h.Register("a", slow)
	h.Register("b", slow)
	h.Register("c", slow)
	mux := http.NewServeMux()
	h.Mount(mux)

	start := time.Now()
	code, _ := get(t, mux, "/readyz")
	if code != http.StatusOK {
		t.Fatalf("code = %d", code)
	}
	if elapsed := time.Since(start); elapsed > 250*time.Millisecond {
		t.Errorf("took %v; checks look sequential", elapsed)
	}
}

func TestMarkShuttingDown(t *testing.T) {
	t.Parallel()

	h := health.New(health.Options{})
	h.Register("postgres", ok)
	mux := http.NewServeMux()
	h.Mount(mux)

	if code, _ := get(t, mux, "/readyz"); code != http.StatusOK {
		t.Fatalf("before shutdown: %d", code)
	}

	h.MarkShuttingDown()

	code, body := get(t, mux, "/readyz")
	if code != http.StatusServiceUnavailable || body.Status != health.StatusShuttingDown {
		t.Errorf("readiness after shutdown = %d %q", code, body.Status)
	}
	if code, _ := get(t, mux, "/healthz"); code != http.StatusOK {
		t.Errorf("liveness must stay 200 while draining, got %d", code)
	}
}

func TestRegisterPanicsOnMistakes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		do   func(h *health.Checker)
	}{
		{name: "empty name", do: func(h *health.Checker) { h.Register("", ok) }},
		{name: "nil check", do: func(h *health.Checker) { h.Register("db", nil) }},
		{name: "duplicate", do: func(h *health.Checker) { h.Register("db", ok); h.Register("db", ok) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			defer func() {
				if recover() == nil {
					t.Error("expected a panic")
				}
			}()
			tt.do(health.New(health.Options{}))
		})
	}
}

func TestOnlyGET(t *testing.T) {
	t.Parallel()

	h := health.New(health.Options{})
	mux := http.NewServeMux()
	h.Mount(mux)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/healthz", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST /healthz = %d, want 405", rec.Code)
	}
}
