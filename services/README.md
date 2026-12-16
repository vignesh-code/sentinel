# services

Deployable units: one folder per service, one container image per folder.

| Service | Language | Role | Milestone |
|---|---|---|---|
| `router/` | Go | LLM gateway and model router. Hello service in M0 | M2 |
| `runtime/` | Python | Agent runtime. Hello service in M0 | M3 |

Rules ([ADR-0002](../docs/adr/0002-monorepo.md)):
- A service may import `libs/*`, never another service's code.
- Services talk over gRPC, REST or Kafka, through contracts in [`proto/`](../proto).
- Each service owns its `Dockerfile`, tests and README.
