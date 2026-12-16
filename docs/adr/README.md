# Architecture Decision Records

An **ADR** is a one-page note that records one important decision: the problem, the options we looked at, what we chose and why, what it costs us, and when to look at it again. We use the [MADR](https://adr.github.io/madr/) style.

ADRs live here, next to the code, so they are reviewed in pull requests like any other change.

## How to add one

1. Copy [`template.md`](template.md) to `NNNN-short-kebab-title.md`, using the next free number.
2. Fill it in. Keep it to about one page.
3. Set **Status** to `Proposed` and open a PR.
4. When the PR is approved, change the status to `Accepted` and merge.

## Status lifecycle

```
Proposed ──► Accepted ──► Deprecated
                    └───► Superseded by ADR-XXXX
```

- Never delete or rewrite the meaning of an accepted ADR. To change a decision, write a new ADR and mark the old one `Superseded by ADR-XXXX`.
- Small fixes (typos, broken links) are fine at any time.

## Index

| # | Title | Status |
|---|---|---|
| [0001](0001-record-architecture-decisions.md) | Record architecture decisions | Accepted |
| [0002](0002-monorepo.md) | Use a monorepo | Accepted |
| [0003](0003-python-tooling-uv-ruff-pyright.md) | Python tooling: uv, ruff, pyright, pytest | Accepted |
| [0004](0004-go-tooling-workspace-golangci-gofumpt.md) | Go tooling: go.work, golangci-lint, gofumpt | Accepted |
| [0005](0005-api-contracts-protobuf-buf.md) | API contracts with Protobuf and buf | Accepted |
| [0006](0006-make-as-task-runner.md) | Make as the single task runner | Accepted |
| [0007](0007-pin-tool-versions-with-mise.md) | Pin tool versions with mise | Accepted |
| [0008](0008-twelve-factor-typed-config.md) | Twelve-factor, typed configuration | Accepted |
| [0009](0009-local-kafka-kraft.md) | Local Kafka in KRaft mode | Accepted |
| [0010](0010-container-image-strategy.md) | Container image strategy | Accepted |
| [0011](0011-trunk-based-git-workflow.md) | Trunk-based Git workflow | Accepted |
