# ADR-0010: Container image strategy

| | |
|---|---|
| **Status** | Accepted |
| **Date** | 2026-12-14 |
| **Deciders** | Vignesh |

## Context

Every service ships as a container image. Images must run on Apple Silicon laptops (arm64) and on GKE (typically amd64, possibly arm64 nodes later). They should be small, start fast and offer as little attack surface as possible.

## Decision drivers

- Small images with few packages (fewer CVEs).
- Never run as root.
- One image works on both amd64 and arm64.
- Reproducible builds that cache well.

## Options considered

### Option A — Multi-stage builds; distroless for Go, slim for Python; non-root; multi-arch

- Good: build tools stay out of the final image; distroless has no shell or package manager; Python slim avoids musl problems.
- Bad: no shell in distroless images makes debugging harder.

### Option B — Single-stage images

- Good: simplest Dockerfiles.
- Bad: compilers and build caches ship to production; much larger images.

### Option C — Alpine base images

- Good: small.
- Bad: musl libc breaks or slows many Python wheels; subtle DNS and locale differences.

## Decision

We choose **Option A**:
- **Go:** multi-stage build; static binary (`CGO_ENABLED=0`) copied onto `gcr.io/distroless/static` and run as the non-root user.
- **Python:** multi-stage build with uv in the builder stage; the runtime is `python:3.14-slim` with a dedicated non-root user and only the virtual environment copied in.
- **Multi-arch:** images are built for `linux/amd64` and `linux/arm64` with `docker buildx`.
- Images are tagged with the git commit (`make build`).

## Consequences

**Good**
- Small final images with little to attack.
- The same tag runs on a Mac and on GKE.

**Bad / what we give up**
- Debugging a distroless container needs `kubectl debug` or an ephemeral debug container, not `docker exec sh`.
- Multi-arch builds are slower in CI (emulation for the non-native arch).

## Revisit when

No planned trigger.

TODO(review): decide whether to pin base images by digest (more reproducible, Dependabot updates them) or by tag.

## Links

- [M0 design doc §5, §6.3, task 8 in §7](../design/M0-foundations.md#5-decisions)
- [Distroless images](https://github.com/GoogleContainerTools/distroless)
- [Docker multi-platform builds](https://docs.docker.com/build/building/multi-platform/)
