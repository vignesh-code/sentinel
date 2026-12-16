# libs

Shared code, never deployed on its own.

- `go/`: shared Go packages (config, logging, health).
- `python/sentinel-core/`: shared Python package (config, logging, health).
- `python/sentinel-proto/` (from M2): generated Protobuf code for Python, never edited by hand ([ADR-0005](../docs/adr/0005-api-contracts-protobuf-buf.md)). Go's generated code goes to `go/gen/`.

Rule: `libs/*` never imports `services/*` ([ADR-0002](../docs/adr/0002-monorepo.md)).
