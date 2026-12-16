# proto

Protobuf contracts, the source of truth for every service-to-service API ([ADR-0005](../docs/adr/0005-api-contracts-protobuf-buf.md)).

- Contracts live in `sentinel/v1/`. A breaking change means a new package version (`sentinel/v2`), not an edit to `v1`.
- `make proto` regenerates code into a `gen/` folder inside each consuming package. Never edit generated code by hand.
