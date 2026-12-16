# ADR-0005: API contracts with Protobuf and buf

| | |
|---|---|
| **Status** | Accepted |
| **Date** | 2026-12-14 |
| **Deciders** | Vignesh |

## Context

Services are written in Go and Python and must not import each other's code ([ADR-0002](0002-monorepo.md)). They need a shared, language-neutral definition of their APIs and events, with generated clients and servers, and protection against accidental breaking changes.

## Decision drivers

- One source of truth for every service-to-service API.
- Generated, typed code for both Go and Python.
- Breaking changes blocked automatically in CI.
- Works for gRPC and for Kafka message payloads.

## Options considered

### Option A — Protobuf, managed with buf

- Good: compact, typed, fast; gRPC built in; buf adds lint, formatting, breaking-change detection and simple codegen config.
- Bad: binary on the wire (harder to read by eye); REST/JSON needs an extra layer if required.

### Option B — Hand-written OpenAPI

- Good: natural for REST; human-readable JSON.
- Bad: specs drift from code; codegen quality varies by language; breaking-change checks are weaker.

### Option C — Protobuf with raw `protoc` scripts

- Good: no extra tool.
- Bad: fragile shell scripts for plugins and paths; no lint or breaking-change checks.

## Decision

We choose **Option A**. Contracts live in `proto/sentinel/v1/`. `buf.yaml` configures lint and breaking rules; `buf.gen.yaml` configures Go and Python generation.

Rules:
- Generated code is never edited by hand. Go output goes to `libs/go/gen/`.
- Python output goes to its own small package, `libs/python/sentinel-proto/src/`, not a `gen/` folder inside `sentinel-core`. Reason: generated Python imports itself absolutely (`from sentinel.v1 import alert_pb2`), which only works if `sentinel` is a top-level package. `.pyi` type stubs are generated too, so pyright understands the code.
- `make proto` regenerates; CI runs `buf lint` and `buf breaking` against `main`.
- A breaking change requires a new package version (e.g. `sentinel.v2`), not an edit to `v1`.

## Consequences

**Good**
- Go and Python always agree on message shapes.
- A field rename or removal fails CI before it reaches review.

**Bad / what we give up**
- Contributors must learn Protobuf and buf.
- Any external REST API (e.g. for the UI in M8) needs a gateway or separate handling.

## Revisit when

No planned trigger.

TODO(review): decide whether generated code is committed to git or generated in CI and at build time.

## Links

- [M0 design doc §4, §5, §6.5](../design/M0-foundations.md#5-decisions)
- [buf docs: breaking change detection](https://buf.build/docs/breaking/)
