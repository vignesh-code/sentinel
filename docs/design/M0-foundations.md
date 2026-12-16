# M0 — Foundations

| | |
|---|---|
| **Status** | Draft (for review) |
| **Author** | Vignesh |
| **Milestone** | M0 of 13 |
| **Last updated** | 2026-12-14 |

## 1. Context

Sentinel is an incident-response agent platform. Alerts come in, an agent investigates using metrics, logs, traces and cluster state, it proposes a fix, a human approves it, and the agent writes a postmortem.

The platform will grow to about ten services in two languages (Go and Python, with TypeScript for the UI in M8), plus Kafka, Postgres and an observability stack. Every later milestone depends on the repository being easy to build, test and run. M0 sets that up before any product code exists.

## 2. Goals

1. **One command to run.** `make up` starts the whole local stack on a laptop, healthy, in under two minutes.
2. **One command to check.** `make check` runs formatting, linting, type checks and tests across both languages, exactly as CI does.
3. **CI on every pull request** that is fast (under 5 minutes) and only runs the jobs for what changed.
4. **A walking skeleton:** two "hello" services (one Go, one Python) that are built, containerized, started by Compose and smoke-tested in CI. Every later milestone grows these, so they are never thrown away.
5. **Pinned, reproducible toolchains:** a fresh clone on a new machine gives the same versions.
6. **Decisions written down** as ADRs from day one.
7. **No secrets in git**, enforced by tooling, not by memory.

## 3. Non-goals

- Any product logic: routing, agents, tools (M2 and later).
- The observability stack: Prometheus, Grafana, Loki, Tempo (M1).
- Kubernetes, Terraform, cloud deployment (M11).
- The UI and TypeScript tooling (M8).
- Release versioning and changelogs (decided in M11).

## 4. Repository layout

```
sentinel/
├── services/                  # Deployable units: one folder, one container image
│   ├── router/                # Go: LLM gateway and model router (M2). Hello service in M0
│   └── runtime/               # Python: agent runtime (M3). Hello service in M0
├── libs/                      # Shared code, never deployed alone
│   ├── go/                    # Shared Go packages (config, logging, health)
│   └── python/
│       └── sentinel-core/     # Shared Python package (config, logging, health)
├── proto/                     # Protobuf contracts (buf). Source of truth for gRPC APIs
│   └── sentinel/v1/
├── demo/                      # The system Sentinel investigates (M1)
├── deploy/
│   ├── compose/               # Docker Compose files for local development
│   ├── k8s/                   # (M11)
│   └── terraform/             # (M11)
├── docs/
│   ├── design/                # One design doc per milestone (this file)
│   ├── adr/                   # Architecture decision records
│   └── runbooks/              # (M12)
├── tools/                     # Repo scripts (bootstrap, codegen helpers)
├── .github/                   # Workflows, PR template, CODEOWNERS, dependabot
├── Makefile                   # The single entry point for every task
├── .mise.toml                 # Pinned tool versions
├── pyproject.toml             # uv workspace root
├── go.work                    # Go workspace
├── buf.yaml / buf.gen.yaml    # Protobuf lint, breaking checks, codegen
├── .pre-commit-config.yaml
├── .env.example
└── README.md
```

**Rules**

- `services/*` may import `libs/*`. `libs/*` never imports `services/*`. Services never import each other's code; they talk over gRPC, REST or Kafka, through contracts in `proto/`.
- Each service owns its `Dockerfile`, tests and README.
- Generated code is never edited by hand and lives in a `gen/` folder inside the consuming package.

## 5. Decisions

Each decision gets its own ADR in `docs/adr/`. Summary:

| # | Decision | Chosen | Alternatives considered | Why |
|---|---|---|---|---|
| [ADR-0001](../adr/0001-record-architecture-decisions.md) | Record decisions | MADR-format ADRs in `docs/adr/` | Wiki, Notion | Decisions live next to the code and are reviewed in PRs |
| [ADR-0002](../adr/0002-monorepo.md) | Repo shape | Monorepo | Repo per service | One PR can change a contract and both sides; one CI; easier for a small team |
| [ADR-0003](../adr/0003-python-tooling-uv-ruff-pyright.md) | Python tooling | **uv** workspace, **ruff** (lint and format), **pyright** (strict on new code), **pytest** | Poetry, black + flake8, mypy | uv is fast and handles workspaces and lockfiles; ruff replaces several tools; pyright is fast and strict |
| [ADR-0004](../adr/0004-go-tooling-workspace-golangci-gofumpt.md) | Go tooling | **go.work** workspace, **golangci-lint**, **gofumpt** | One Go module for everything | Separate modules per service keep dependencies apart; the workspace keeps local development simple |
| [ADR-0005](../adr/0005-api-contracts-protobuf-buf.md) | API contracts | **Protobuf + buf** (lint, breaking-change detection, codegen for Go and Python) | Hand-written OpenAPI, protoc scripts | Contract-first; buf blocks breaking changes in CI |
| [ADR-0006](../adr/0006-make-as-task-runner.md) | Task runner | **Make** as the only entry point | Taskfile, just, Nx | Installed everywhere, CI and humans run the same targets |
| [ADR-0007](../adr/0007-pin-tool-versions-with-mise.md) | Tool versions | **mise** (`.mise.toml`) pins Python, Go, buf, golangci-lint | asdf, manual installs | One file, fast, works on macOS and in CI |
| [ADR-0008](../adr/0008-twelve-factor-typed-config.md) | Configuration | **12-factor** environment variables, typed at startup (pydantic-settings in Python, a typed struct in Go). Fail fast on bad config | Config files per environment | The same image runs everywhere; bad config fails at boot, not at 3 a.m. |
| [ADR-0009](../adr/0009-local-kafka-kraft.md) | Local Kafka | **Apache Kafka in KRaft mode** (single broker) | Redpanda | Matches production behavior; no ZooKeeper. Revisit if memory on the laptop becomes a problem |
| [ADR-0010](../adr/0010-container-image-strategy.md) | Container images | Multi-stage builds; Go on **distroless static**, Python on **slim** with a non-root user; multi-arch (amd64 and arm64) | Single-stage, Alpine | Small attack surface, works on Apple Silicon and on GKE |
| [ADR-0011](../adr/0011-trunk-based-git-workflow.md) | Git workflow | Trunk-based, short-lived branches, **squash merge**, **Conventional Commits**, protected `main` | Git flow | Simple history; commit types can drive changelogs later |

## 6. Design details

### 6.1 Toolchain pinning

`.mise.toml` pins exact versions of Python, Go, buf, golangci-lint and pre-commit. CI installs the same file with the mise GitHub Action. A new contributor runs:

```bash
mise install && make setup
```

`make setup` installs Python dependencies (`uv sync`), Go modules, buf plugins and pre-commit hooks.

### 6.2 Makefile targets

| Target | Does |
|---|---|
| `make setup` | Installs every dependency and git hooks |
| `make fmt` | Formats Go (gofumpt) and Python (ruff format) |
| `make lint` | golangci-lint, ruff check, buf lint |
| `make typecheck` | pyright |
| `make test` | `go test ./...` with the race detector and `pytest`, with coverage |
| `make check` | fmt check + lint + typecheck + test. The same as CI |
| `make proto` | buf generate |
| `make build` | Builds all images, tagged with the git commit |
| `make up` / `make down` | Starts or stops the local stack |
| `make logs s=<service>` | Follows one service's logs |
| `make smoke` | Calls every service's health endpoint |

Rule: CI only calls Make targets. If it works with `make check` on a laptop, it works in CI.

### 6.3 The walking skeleton

Two services prove the whole path from code to running container:

**`services/router` (Go)**
- `GET /healthz` (process is alive) and `GET /readyz` (dependencies are reachable)
- Structured JSON logs with `log/slog`
- Graceful shutdown on SIGTERM: stop accepting, drain, exit within a timeout
- Config from environment variables, validated at startup

**`services/runtime` (Python, FastAPI)**
- The same health endpoints; `readyz` checks Postgres
- Structured JSON logs (structlog)
- Graceful shutdown through the ASGI lifespan
- Config through pydantic-settings

The shared pieces (config loading, logging setup, health handlers) go into `libs/go` and `libs/python/sentinel-core` from the start, so every later service gets them for free.

**Liveness versus readiness.** Liveness says "restart me if this fails." Readiness says "don't send me traffic yet." Keeping them separate now avoids restart loops in Kubernetes later.

### 6.4 Local stack (Docker Compose)

`deploy/compose/compose.yaml` with profiles:

| Profile | Services | Milestone |
|---|---|---|
| `infra` | Postgres (pgvector image), Kafka (KRaft) | M0 |
| `app` | router, runtime | M0 |
| `obs` | OTel Collector, Prometheus, Grafana, Loki, Tempo | M1 |
| `demo` | The demo microservice shop | M1 |

Every container has a health check. App services use `depends_on: condition: service_healthy`, so `make up` returns only when the stack is ready. Ports, credentials and settings come from `.env` (copied from `.env.example`, which holds safe local defaults only).

### 6.5 CI (GitHub Actions)

One workflow, `ci.yml`, on every pull request and on pushes to `main`:

1. **changes:** a path filter decides which jobs run (Go, Python, proto, compose).
2. **go:** gofumpt check, golangci-lint, `go test -race` with coverage.
3. **python:** ruff, pyright, pytest with coverage.
4. **proto:** buf lint and `buf breaking` against `main`.
5. **secrets:** gitleaks over the diff.
6. **smoke:** builds the images, runs `make up`, runs `make smoke`, then tears down. This proves the skeleton actually starts.

Caches: uv cache, Go build and module cache, Docker layer cache.

Repository settings:
- `main` is protected. The CI jobs above are required checks.
- Squash merge only; the PR title must be a Conventional Commit (checked by a small action).
- Dependabot for GitHub Actions, Go modules, Python and Docker base images, grouped weekly.
- PR template with: what changed, why, how it was tested, which ADR or design doc it relates to.

### 6.6 Pre-commit hooks

ruff, gofumpt, golangci-lint (fast linters only), buf format, gitleaks, trailing whitespace, end-of-file, large-file check. Hooks are a convenience; CI is the gate. Someone can skip a hook locally, but not CI.

### 6.7 Secrets

- `.env` is git-ignored. `.env.example` contains only local, non-secret defaults.
- LLM API keys (Anthropic, OpenAI, Gemini) are read from environment variables and are never logged. The config types mark them as secret, so they print as `***`.
- gitleaks runs in pre-commit and in CI.
- From M11, secrets come from Google Secret Manager.

### 6.8 Testing conventions

- Unit tests next to the code: `*_test.go` in Go, `tests/` per Python package.
- Integration tests are marked (`//go:build integration`, `@pytest.mark.integration`) and use **Testcontainers** for real Postgres and Kafka, not mocks.
- Coverage is reported but not gated in M0. A threshold is added once real code exists.

## 7. Work breakdown

"Build together" split: Claude sets up tooling and configuration; you write the code that teaches the concepts, and Claude reviews it.

| # | Task | Who | Concept you practice |
|---|---|---|---|
| 1 | ADR template and ADRs 0001–0011 | Claude drafts, you review and edit | Writing decisions down |
| 2 | Layout, `.mise.toml`, `.gitignore`, `.editorconfig`, `.env.example` | Claude | Reproducible toolchains |
| 3 | uv workspace, ruff and pyright config, `go.work`, golangci config, buf config | Claude | Monorepo tooling |
| 4 | Makefile | **You**, Claude reviews | One entry point for humans and CI |
| 5 | `libs/go`: config, slog setup, health handlers | **You** | Typed config, structured logs |
| 6 | `services/router` hello service with graceful shutdown | **You** | Signals, context cancellation, draining |
| 7 | `libs/python/sentinel-core` and `services/runtime` hello service | **You** | pydantic-settings, ASGI lifespan |
| 8 | Dockerfiles for both services | **You**, Claude reviews | Multi-stage, distroless, non-root, multi-arch |
| 9 | Compose file with health checks and profiles | Claude | Dependency ordering, health checks |
| 10 | CI workflow, PR template, Dependabot, CODEOWNERS | Claude drafts, you review | Path-filtered CI, required checks |
| 11 | Pre-commit config and gitleaks | Claude | Shift-left checks |
| 12 | README: quick start and architecture placeholder | You | Docs as part of done |
| 13 | Branch protection settings on GitHub | **You** (needs repo admin) | Protected trunk |

## 8. Definition of done

- [ ] Fresh clone + `mise install && make setup && make up` gives a healthy stack on macOS (Apple Silicon)
- [ ] `make smoke` returns 200 from `/healthz` and `/readyz` on both services
- [ ] `make check` passes locally and in CI
- [ ] CI finishes in under 5 minutes and skips jobs for unchanged areas
- [ ] Stopping a service with `docker compose stop` shows a graceful shutdown in its logs
- [ ] Committing a fake API key is blocked by pre-commit and by CI
- [ ] `main` is protected, with required checks
- [ ] ADRs 0001–0011 merged
- [ ] M0 write-up: one page in `docs/design/M0-foundations.md` §10 on what you learned

## 9. Risks and open questions

| Item | Notes |
|---|---|
| Kafka memory on the laptop | KRaft single broker needs about 1 GB. If the stack gets heavy, switch dev to Redpanda (same Kafka API) and keep Kafka in CI |
| Python version | Decided: 3.14 (ADR-0003). Confirm that every library we plan to use supports it |
| Go version | Proposed: the current stable release, pinned in `.mise.toml` and `go.mod` |
| pyright strictness | Strict on new packages; relax per file only with a comment saying why |
| Monorepo CI growth | Path filters are enough for now. Revisit (Bazel, Pants, Nx) only if CI passes 10 minutes |

## 10. Learnings (fill in at the end of M0)

- _What surprised you?_
- _Which decision would you make differently?_
- _What would you say about this in an interview?_

## Further reading

- The Twelve-Factor App — config, logs, disposability
- MADR (Markdown Architectural Decision Records)
- Google SRE book, chapter on monitoring distributed systems (preparation for M1)
- Go: `log/slog` documentation; graceful shutdown with `http.Server.Shutdown` and `signal.NotifyContext`
- uv workspaces documentation; buf "breaking change detection" docs
