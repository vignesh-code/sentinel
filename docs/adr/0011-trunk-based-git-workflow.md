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
- **`main`** is the trunk and the repository's default branch on GitHub. It is **protected**: no direct pushes or force pushes; the CI jobs in design doc §6.5 are required checks.
- **Solo project: 0 required approvals.** There is no second reviewer, so **CI is the gate**. A PR merges when every required check is green. Self-review still happens: read your own diff in the PR before merging.
- Protection **applies to admins too** ("Do not allow bypassing the above settings"). Otherwise the repo owner, the only contributor, could skip CI and the protection would protect nothing.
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
- With no human reviewer, design mistakes that CI can't detect are caught only by self-review.
- Even a one-line fix needs a branch and a PR, since direct pushes to `main` are blocked.

## Revisit when

- A second contributor joins: require **1 approval** and enable CODEOWNERS review.
- We start versioned releases (M11) and need release branches or tags with backports.

## Links

- [M0 design doc §6.5](../design/M0-foundations.md#65-ci-github-actions)
- [Conventional Commits](https://www.conventionalcommits.org/)
- [Trunk-based development](https://trunkbaseddevelopment.com/)
