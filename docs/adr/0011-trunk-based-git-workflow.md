# ADR-0011: Trunk-based Git workflow

| | |
|---|---|
| **Status** | Accepted |
| **Date** | 2026-12-14 |
| **Deciders** | Vignesh |

## Context

We need a branching and merging model that keeps the trunk always releasable, keeps history readable, and lets CI act as the gate. The team is small and there is no versioned release process yet (deferred to M11).

## Decision drivers

- `main` is always green and deployable.
- Small, frequent changes; short review cycles.
- Readable history, one commit per change.
- Commit messages that tools can parse later (changelogs).

## Options considered

### Option A — Trunk-based development

- Good: simple; short-lived branches avoid painful merges; works naturally with CI gates.
- Bad: unfinished features need to be hidden (feature flags or not wired up yet).

### Option B — Git flow (develop, release and hotfix branches)

- Good: explicit release stabilization.
- Bad: long-lived branches; heavy process for a small team with no release cadence yet.

## Decision

We choose **Option A**:
- **`main`** is the trunk and is **protected**: no direct pushes; the CI jobs in design doc §6.5 are required checks.
- Work happens on **short-lived branches** (ideally merged within a few days).
- **Squash merge only.** One PR = one commit on `main`.
- The **PR title must be a Conventional Commit** (`feat:`, `fix:`, `chore:`, `docs:`, …), checked by a CI action. It becomes the squash commit message.
- Every PR uses the PR template: what changed, why, how it was tested, which ADR or design doc it relates to.

## Consequences

**Good**
- Linear, readable history on `main`.
- Commit types can drive changelogs and version bumps later (M11).

**Bad / what we give up**
- Individual commits on a branch are lost after squashing; the PR keeps them.
- Large features must be split into small PRs.

## Revisit when

We start versioned releases (M11) and need release branches or tags with backports.

TODO(review): the repo's current default branch is `master`; rename it to `main` (locally and on GitHub) before branch protection is set up (M0 task 13).
TODO(review): decide on the number of required approvals (a solo project may need 0 with CI as the only gate).

## Links

- [M0 design doc §6.5](../design/M0-foundations.md#65-ci-github-actions)
- [Conventional Commits](https://www.conventionalcommits.org/)
- [Trunk-based development](https://trunkbaseddevelopment.com/)
