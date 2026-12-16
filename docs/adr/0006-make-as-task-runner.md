# ADR-0006: Make as the single task runner

| | |
|---|---|
| **Status** | Accepted |
| **Date** | 2026-12-14 |
| **Deciders** | Vignesh |

## Context

The repo mixes Go, Python, Protobuf and Docker, each with its own commands. Without one entry point, people run checks differently from CI, and "works on my machine" bugs follow. We need one command surface used by both humans and CI.

## Decision drivers

- Already installed on macOS, Linux and CI runners.
- The same commands locally and in CI.
- Simple enough that anyone can read and extend it.

## Options considered

### Option A — GNU Make

- Good: available everywhere; well known; no install step.
- Bad: awkward syntax (tabs, `.PHONY`, shell quirks); macOS ships an old version (3.81).

### Option B — Task (Taskfile) or just

- Good: nicer syntax; better cross-platform behavior.
- Bad: another tool to install and pin; less familiar.

### Option C — Nx (or another build system)

- Good: dependency-aware caching across projects.
- Bad: heavy for the current size; JavaScript-centric.

## Decision

We choose **Option A**: a root `Makefile` is the only entry point. Targets are listed in design doc §6.2 (`setup`, `fmt`, `lint`, `typecheck`, `test`, `check`, `proto`, `build`, `up`, `down`, `logs`, `smoke`).

Rules:
- **CI only calls Make targets.** If `make check` passes on a laptop, it passes in CI.
- The Makefile must work with the GNU Make 3.81 that ships with macOS (no 4.x-only features).
- `make help` lists the targets with one-line descriptions.

## Consequences

**Good**
- One thing to learn: `make <target>`.
- CI workflows stay thin.

**Bad / what we give up**
- Make syntax is easy to get subtly wrong.
- No built-in caching across projects (path filters in CI fill that gap for now).

## Revisit when

The Makefile becomes hard to read (for example, many per-service targets), or we adopt a build system under [ADR-0002](0002-monorepo.md)'s revisit trigger.

## Links

- [M0 design doc §6.2](../design/M0-foundations.md#62-makefile-targets)
