# ADR-0002: Use a monorepo

| | |
|---|---|
| **Status** | Accepted |
| **Date** | 2026-12-14 |
| **Deciders** | Vignesh |

## Context

Sentinel will have about ten services (Go and Python, later a TypeScript UI), shared libraries, Protobuf contracts, Compose files and infrastructure code. We need to decide whether these live in one repository or many. The team is small, and contracts between services will change often in early milestones.

## Decision drivers

- A change to a contract and to both sides of it should land together.
- One CI setup to maintain, not ten.
- Shared libraries (config, logging, health) should be easy to change and use.
- Clear boundaries between services must still be enforced.

## Options considered

### Option A — Monorepo

- Good: atomic cross-service changes; one CI; shared tooling and versions; easy refactors.
- Bad: CI must avoid running everything on every change; boundaries are by convention, not by repo walls.

### Option B — One repository per service

- Good: strong isolation; independent release cadence; small CI per repo.
- Bad: contract changes need coordinated PRs across repos; shared libraries need publishing and version bumps; duplicated CI and tooling.

## Decision

We choose **Option A**: one repository with `services/`, `libs/`, `proto/`, `deploy/` and `docs/` at the top level (layout in design doc §4).

Boundary rules:
- `services/*` may import `libs/*`; `libs/*` never imports `services/*`.
- Services never import each other's code. They talk over gRPC, REST or Kafka, through contracts in `proto/`.
- Each service owns its `Dockerfile`, tests and README.

## Consequences

**Good**
- One PR can change a `.proto` file, the server and the client, and CI checks all of it.
- One place for tooling, versions and CI.

**Bad / what we give up**
- CI needs path filters so a Python-only change does not run Go jobs (see design doc §6.5).
- Import rules are enforced by review and linting, not by repository access.

## Revisit when

CI time on a typical PR passes **10 minutes** even with path filters. Then consider a build system with dependency-aware caching (Bazel, Pants or Nx).

## Links

- [M0 design doc §4 (layout) and §9 (risks)](../design/M0-foundations.md#4-repository-layout)
- [ADR-0004](0004-go-tooling-workspace-golangci-gofumpt.md) and [ADR-0003](0003-python-tooling-uv-ruff-pyright.md): workspaces inside the monorepo
