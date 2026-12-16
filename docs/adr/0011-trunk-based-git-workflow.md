# ADR-0011: Trunk-based Git workflow

| | |
|---|---|
| **Status** | Accepted |
| **Date** | 2026-12-14 |
| **Amended** | 2026-12-16: direct commits to `main` while solo and not live |
| **Deciders** | Vignesh |

## Context

We need a branching and merging model that keeps the trunk usable, keeps history readable, and gives CI a clear role. Today there is one developer and nothing is deployed: no users, no production, no versioned releases (deferred to M11). The process should cost as little as the current risk justifies, and tighten when the risk grows.

## Decision drivers

- `main` should always build and pass `make check`.
- Small, frequent changes.
- Readable history, one logical change per commit.
- Commit messages that tools can parse later (changelogs).
- Process overhead proportional to risk: a solo, pre-production repo has no one to coordinate with and nothing live to break.

## Options considered

### Option A — Trunk-based development

- Good: simple; everyone works close to `main`, so merges stay small; works with or without PRs.
- Bad: unfinished features need to be hidden (feature flags or not wired up yet).

### Option B — Git flow (develop, release and hotfix branches)

- Good: explicit release stabilization.
- Bad: long-lived branches; heavy process for a small team with no release cadence yet.

## Decision

We choose **Option A**, in two phases.

### Phase 1 — now: solo and not live

- **Commit directly to `main`.** `main` is the default branch on GitHub. No feature branches or PRs are required.
- **`make check` passes before every commit.** This is the quality gate: the same targets CI runs ([ADR-0006](0006-make-as-task-runner.md)).
- **Commit messages are Conventional Commits** (`feat:`, `fix:`, `chore:`, `docs:`, …), one logical change per commit.
- **No force pushes to `main`.** History that has been pushed is never rewritten.
- **CI runs on every push to `main`** (design doc §6.5) as a second check. A red build on `main` is fixed before anything else is committed.
- Branch protection (M0 task 13) is **deferred to Phase 2**.

> Example: you fix a typo in a README. Phase 1: `make check`, commit `docs: fix typo in services README`, push. Phase 2: the same change needs a branch, a PR and a green CI run before it reaches `main`.

### Phase 2 — when a trigger below fires

- **`main` is protected**: no direct pushes or force pushes; the CI jobs in design doc §6.5 are required checks.
- Protection **applies to admins too** ("Do not allow bypassing the above settings"), so the repo owner can't skip CI either.
- Work happens on **short-lived branches** (ideally merged within a few days).
- **Squash merge only.** One PR = one commit on `main`.
- The **PR title must be a Conventional Commit**, checked by a CI action. It becomes the squash commit message.
- Every PR uses the PR template: what changed, why, how it was tested, which ADR or design doc it relates to.
- Approvals: **0 while solo** (CI is the gate, plus reading your own diff before merging); **1** once a second contributor joins, with CODEOWNERS review.

**Triggers for Phase 2** (whichever comes first):
- Anything is deployed where a broken `main` affects someone (at the latest M11, the GKE deployment).
- A second contributor joins.

## Consequences

**Good**
- Phase 1 has almost no overhead: edit, `make check`, commit, push.
- Linear, readable history on `main` in both phases.
- Commit types can drive changelogs and version bumps later (M11).

**Bad / what we give up**
- In Phase 1 nothing *enforces* `make check`: a skipped check can push a broken `main`. CI on `main` catches it, but only after the push.
- No PR record of why a change was made beyond the commit message, so commit messages must carry the "why".
- Moving to Phase 2 later means turning on protection and changing habits at the same time.

## Revisit when

- A Phase 2 trigger fires: switch to Phase 2 and update this ADR's status line.
- We start versioned releases (M11) and need release branches or tags with backports.

## Links

- [M0 design doc §6.5](../design/M0-foundations.md#65-ci-github-actions)
- [Conventional Commits](https://www.conventionalcommits.org/)
- [Trunk-based development](https://trunkbaseddevelopment.com/)
