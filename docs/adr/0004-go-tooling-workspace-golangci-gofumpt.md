# ADR-0004: Go tooling: go.work, golangci-lint, gofumpt

| | |
|---|---|
| **Status** | Accepted |
| **Date** | 2026-12-14 |
| **Deciders** | Vignesh |

## Context

Go code will live in several places: shared packages in `libs/go` and services such as `services/router`. We need to decide how Go modules are organized in the monorepo, and which linter and formatter enforce a consistent style.

## Decision drivers

- Each service should declare only the dependencies it actually uses.
- Changing a shared package and a service together should need no publishing or `replace` hacks.
- One strict, consistent style, checked automatically.

## Options considered

### Module layout

- **One module per service and per shared lib, joined by `go.work`** — Good: dependencies stay separate; images only pull what they need; local edits across modules just work. Bad: more `go.mod` files to maintain.
- **One Go module for the whole repo** — Good: simplest setup. Bad: every service shares one dependency graph; one upgrade affects all services.

### Lint

- **golangci-lint** — Good: runs many linters in one pass with one config; widely used. Bad: config needs tuning to avoid noise.
- **`go vet` only** — Good: zero config. Bad: misses many real bugs and style issues.

### Format

- **gofumpt** — Good: a stricter superset of `gofmt`; removes style debates. Bad: not the default formatter.
- **gofmt** — Good: the default. Bad: allows more variation.

## Decision

We choose:
- **One module per service and per shared lib**, joined by a root **`go.work`** for local development and CI.
- **golangci-lint** (v2) with a repo-level `.golangci.yml`: the `standard` set (errcheck, govet, ineffassign, staticcheck, unused) plus bodyclose, contextcheck, errorlint, gosec, misspell, noctx, revive, sloglint, unconvert, unparam and usestdlibvars. Pre-commit runs the quick subset with `golangci-lint run --fast-only`; CI runs the full set.
- **gofumpt** (plus goimports) for formatting, run through `golangci-lint fmt` (enforced in `make fmt`, pre-commit and CI).
- `go test -race` for unit tests; integration tests behind the `//go:build integration` tag.
- **Go 1.27** (the current stable line). The exact patch release is pinned in `.mise.toml`; every `go.mod` declares `go 1.27`.

## Consequences

**Good**
- A service's `go.mod` shows exactly what it depends on.
- Shared code in `libs/go` is used directly through the workspace, no publishing.

**Bad / what we give up**
- Docker builds must copy the shared module(s) a service needs, since `go.work` is for local use. The Dockerfiles in task 8 must handle this.
- Several `go.mod` files to keep in sync (Dependabot helps).

## Revisit when

A linter produces mostly noise for real code (many `//nolint` comments): drop it from the set rather than ignore it everywhere.

## Links

- [M0 design doc §5, §6.6, §6.8](../design/M0-foundations.md#5-decisions)
- [Go workspaces](https://go.dev/doc/tutorial/workspaces)
- [golangci-lint](https://golangci-lint.run/) · [gofumpt](https://github.com/mvdan/gofumpt)
