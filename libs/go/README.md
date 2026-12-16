# libs/go

Shared Go packages every Sentinel Go service uses. Standard library only.

Module: `github.com/vignesh-code/sentinel/libs/go` (joined to services through the root `go.work`, [ADR-0004](../../docs/adr/0004-go-tooling-workspace-golangci-gofumpt.md)).

| Package | Answers | Key idea |
|---|---|---|
| [`config`](config) | "What are my settings?" | Read `SENTINEL_*` env vars once at startup, typed and validated; exit with **every** problem listed. Secrets print as `***`. |
| [`logging`](logging) | "What happened?" | JSON lines with key-value fields and a `service` field, so one query works across all services. |
| [`health`](health) | "Are you OK?" | `/healthz` = alive (never checks dependencies), `/readyz` = can take traffic (checks dependencies, in parallel, with timeouts). |

## How a service uses all three

```go
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"github.com/vignesh-code/sentinel/libs/go/config"
	"github.com/vignesh-code/sentinel/libs/go/health"
	"github.com/vignesh-code/sentinel/libs/go/logging"
)

type Config struct {
	config.Base
	APIKey config.Secret
}

func main() {
	// 1. Config: fail fast, with every error at once.
	l := config.NewLoader(os.LookupEnv)
	cfg := Config{Base: config.LoadBase(l), APIKey: l.Secret("ANTHROPIC_API_KEY")}
	if err := l.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "config error:\n"+err.Error())
		os.Exit(1)
	}

	// 2. Logging: structured, tagged with the service name.
	logger := logging.New(os.Stdout, logging.Options{
		Service: "router", Level: cfg.LogLevel, Format: cfg.LogFormat,
	})

	// 3. Health: liveness and readiness.
	h := health.New(health.Options{})
	h.Register("upstream", func(ctx context.Context) error { return nil })
	mux := http.NewServeMux()
	h.Mount(mux)

	logger.Info("listening", "port", cfg.HTTPPort, "config", cfg) // APIKey shows as "***"
	// http.Server setup and graceful shutdown: M0 task 6.
}
```

## Tests

```bash
make test            # from the repo root; runs go test -race for this module
```
