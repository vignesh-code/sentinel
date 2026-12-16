# ADR-0001: Record architecture decisions

| | |
|---|---|
| **Status** | Accepted |
| **Date** | 2026-12-14 |
| **Deciders** | Vignesh |

## Context

Sentinel will grow to about ten services in two languages over 13 milestones. Many early choices (tooling, repo shape, contracts) shape everything after them. If the reasons behind them live only in someone's head or a chat thread, later contributors (including us in six months) cannot tell whether a choice still holds or was an accident.

## Decision drivers

- Decisions should be easy to find from the code.
- Changing a decision should go through review, like code.
- Low effort: writing one should take minutes, not hours.

## Options considered

### Option A — ADRs as Markdown in the repo (MADR format)

- Good: versioned with the code; reviewed in PRs; works offline; searchable with grep.
- Bad: less discoverable for people who never open the repo.

### Option B — Wiki or Notion pages

- Good: rich editing, easy for non-engineers.
- Bad: drifts away from the code; no review step; access and history are separate from git.

### Option C — No formal record (PR descriptions only)

- Good: zero overhead.
- Bad: reasons are scattered across hundreds of PRs and lost after squash merges.

## Decision

We choose **Option A**: MADR-style ADRs in `docs/adr/`, one file per decision, numbered `NNNN-kebab-title.md`, starting from [`template.md`](template.md). The process is in [`README.md`](README.md).

## Consequences

**Good**
- Every significant decision has a short, reviewable record next to the code.
- New contributors can read `docs/adr/` to learn why the repo looks the way it does.

**Bad / what we give up**
- A little extra work per decision.
- Records need discipline: an ADR must be superseded, not silently ignored, when a decision changes.

## Revisit when

No planned trigger.

## Links

- [M0 design doc §5](../design/M0-foundations.md#5-decisions)
- [MADR](https://adr.github.io/madr/)
- Michael Nygard, "Documenting Architecture Decisions" (2011)
