# ADR-0008: Twelve-factor, typed configuration

| | |
|---|---|
| **Status** | Accepted |
| **Date** | 2026-12-14 |
| **Deciders** | Vignesh |

## Context

Every service needs configuration: ports, database URLs, Kafka brokers, LLM API keys. The same container image must run on a laptop (Compose), in CI and later in Kubernetes. Bad config should be caught the moment a service starts, not when a rarely used code path runs at 3 a.m. Secrets such as API keys must never appear in logs.

## Decision drivers

- One image, many environments.
- Fail fast on missing or invalid config.
- Typed access in code (no raw string lookups scattered around).
- Secrets never logged.

## Options considered

### Option A — Environment variables, parsed into a typed object at startup

- Good: the twelve-factor standard; works with Compose, Kubernetes and secret managers; one validated object in code.
- Bad: env vars are flat strings; nested config needs naming conventions.

### Option B — Config files per environment (YAML/TOML)

- Good: structured, easy to read.
- Bad: files must be baked into images or mounted; environment-specific files drift; secrets end up in files.

## Decision

We choose **Option A**.

- **Python:** `pydantic-settings` models, loaded once at startup.
- **Go:** a typed config struct, filled from env vars and validated at startup.
- Invalid or missing required config → the process logs a clear error and exits non-zero.
- Secret fields use a secret type (`SecretStr` in Python, a custom type in Go) that prints as `***`.
- Shared loading and validation helpers live in `libs/go` and `libs/python/sentinel-core`.
- Local defaults go in `.env.example` (safe, non-secret values only). `.env` is git-ignored.
- From M11, secrets come from Google Secret Manager, still delivered as env vars.

### Naming convention

- **A service reads only `SENTINEL_<KEY>` variables**, for example `SENTINEL_HTTP_PORT`, `SENTINEL_LOG_LEVEL`, `SENTINEL_DATABASE_URL`, `SENTINEL_KAFKA_BROKERS`, `SENTINEL_ANTHROPIC_API_KEY`. There is no service name in the key: each container has its own environment, so the same key means the same thing in every service, and the shared config helpers can use one prefix (`env_prefix="SENTINEL_"` in pydantic-settings).
- **`.env` is read by Docker Compose, not by services.** Compose maps its values into each container's `SENTINEL_*` variables. Its names are:
  - the third-party image's own names for infrastructure (`POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`);
  - `<SERVICE>_HOST_PORT` for ports published on the laptop (`ROUTER_HOST_PORT`, `POSTGRES_HOST_PORT`);
  - the provider's usual name for API keys (`ANTHROPIC_API_KEY`), so keys already exported in a shell are picked up.

## Consequences

**Good**
- Misconfiguration fails at boot, visibly.
- No accidental secret leaks through logging config objects.

**Bad / what we give up**
- Two naming layers (`.env` for Compose, `SENTINEL_*` inside containers) must be mapped by hand in the Compose file.
- Complex nested config is clumsier than in a file.

## Revisit when

No planned trigger.

## Links

- [M0 design doc §6.3, §6.7](../design/M0-foundations.md#67-secrets)
- [The Twelve-Factor App: Config](https://12factor.net/config)
- [pydantic-settings](https://docs.pydantic.dev/latest/concepts/pydantic_settings/)
