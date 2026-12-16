# ADR-0003: Python tooling: uv, ruff, pyright, pytest

| | |
|---|---|
| **Status** | Accepted |
| **Date** | 2026-12-14 |
| **Deciders** | Vignesh |

## Context

Several Python packages will live in the monorepo: the shared `libs/python/sentinel-core` and services such as `services/runtime`. We need a package manager that handles a multi-package workspace with one lockfile, plus a formatter, linter, type checker and test runner. They must be fast enough to run in pre-commit and CI on every change.

## Decision drivers

- Workspace support: local packages depend on each other without publishing.
- Reproducible installs from a lockfile.
- Speed in CI and pre-commit.
- Fewer tools to configure.
- Strong typing on new code.

## Options considered

### Package manager

- **uv** — Good: very fast; native workspaces; one lockfile; manages Python versions too. Bad: newer, smaller ecosystem of plugins.
- **Poetry** — Good: mature, widely known. Bad: slower; workspace (monorepo) support is weak.

### Lint and format

- **ruff** (lint and format) — Good: one tool, very fast, replaces black, isort, flake8 and many plugins. Bad: a few niche plugins have no equivalent.
- **black + flake8 + isort** — Good: long track record. Bad: three tools, three configs, slower.

### Type checking

- **pyright** — Good: fast; strict mode is thorough; good editor integration. Bad: Node-based install (wrapped by the `pyright` PyPI package).
- **mypy** — Good: the reference checker. Bad: slower; strict mode is less complete on inference.

### Tests

- **pytest** — the standard; no serious alternative considered.

## Decision

We choose:
- **uv** workspace, rooted at `pyproject.toml`, with one `uv.lock`.
- **ruff** for linting and formatting.
- **pyright** in **strict** mode for all new packages.
- **pytest** with coverage; integration tests marked `@pytest.mark.integration` and run against real dependencies with Testcontainers.

Python version: **3.14** (pinned in `.mise.toml`, see [ADR-0007](0007-pin-tool-versions-with-mise.md)). We chose 3.14 over 3.13 because 3.13 left bug-fix support in October 2026 and now gets security fixes only; 3.14 gets bug fixes until October 2027 and security fixes until October 2030.

Strictness rule: a file may relax a pyright rule only with an inline comment saying why.

## Consequences

**Good**
- `uv sync` gives an identical environment everywhere in seconds.
- One linter/formatter config in `pyproject.toml`.
- Type errors are caught before tests run.

**Bad / what we give up**
- Strict pyright adds friction with untyped third-party libraries (stubs or targeted ignores needed).
- The team must learn uv's workspace model.

## Revisit when

- A library we need does not support Python 3.14.
- Strict mode produces so many justified exceptions that it stops adding value.

TODO(review): confirm Python 3.14 support for the libraries planned for M2–M3 (FastAPI, structlog, pydantic-settings, Kafka client, Anthropic/OpenAI/Gemini SDKs).

## Links

- [M0 design doc §5, §6.8, §9](../design/M0-foundations.md#5-decisions)
- [uv workspaces](https://docs.astral.sh/uv/concepts/projects/workspaces/)
- [ruff](https://docs.astral.sh/ruff/) · [pyright](https://microsoft.github.io/pyright/)
