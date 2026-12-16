# ADR-0007: Pin tool versions with mise

| | |
|---|---|
| **Status** | Accepted |
| **Date** | 2026-12-14 |
| **Deciders** | Vignesh |

## Context

The repo needs specific versions of Python, Go, buf, golangci-lint and pre-commit. If each person installs them by hand, versions drift, and lint or format results differ between laptops and CI. A fresh clone on a new machine should get exactly the same versions.

## Decision drivers

- One file lists every tool version.
- The same file is used locally and in CI.
- Fast, and works on macOS (Apple Silicon) and Linux.

## Options considered

### Option A — mise (`.mise.toml`)

- Good: one file; fast (Rust); supports asdf plugins plus native backends; official GitHub Action.
- Bad: newer than asdf; each contributor installs mise once.

### Option B — asdf (`.tool-versions`)

- Good: mature, well known.
- Bad: slower (shell shims); weaker tooling for non-language tools.

### Option C — Manual installs, documented in the README

- Good: nothing new to install.
- Bad: versions drift; no enforcement.

## Decision

We choose **Option A**. `.mise.toml` pins exact versions of Python, Go, buf, golangci-lint and pre-commit. CI installs them with the mise GitHub Action from the same file.

New contributor setup:

```bash
mise install && make setup
```

Language versions in `go.mod` and `pyproject.toml` must match `.mise.toml`.

## Consequences

**Good**
- "Which version do I need?" has one answer: `.mise.toml`.
- Upgrading a tool is a one-line PR that CI validates.

**Bad / what we give up**
- Contributors must install mise first.
- Versions are pinned in two places for languages (mise and `go.mod`/`pyproject.toml`); they must be kept in step.

## Revisit when

No planned trigger.

## Links

- [M0 design doc §6.1](../design/M0-foundations.md#61-toolchain-pinning)
- [mise](https://mise.jdx.dev/)
