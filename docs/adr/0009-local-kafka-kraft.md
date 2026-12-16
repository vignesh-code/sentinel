# ADR-0009: Local Kafka in KRaft mode

| | |
|---|---|
| **Status** | Accepted |
| **Date** | 2026-12-14 |
| **Deciders** | Vignesh |

## Context

Sentinel uses Kafka to move alerts and events between services. The local stack (`make up`) needs a Kafka-compatible broker that starts quickly, behaves like production, and fits on a laptop alongside Postgres, the services and (from M1) the observability stack.

## Decision drivers

- Behave like production Kafka, so local bugs match real bugs.
- Simple to run: one container, no extra coordinator.
- Reasonable memory on a laptop.

## Options considered

### Option A — Apache Kafka in KRaft mode, single broker

- Good: the real thing; no ZooKeeper since KRaft; official images.
- Bad: JVM-based, about 1 GB of memory; slower start-up.

### Option B — Redpanda

- Good: Kafka API compatible; single binary; low memory; fast start-up.
- Bad: not identical to Kafka in edge cases (configs, admin APIs, some client behaviors).

## Decision

We choose **Option A**: one Apache Kafka broker in KRaft mode in the Compose `infra` profile, with a health check so app services start only after Kafka is ready.

## Consequences

**Good**
- What works locally works against real Kafka.
- No ZooKeeper container to manage.

**Bad / what we give up**
- About 1 GB of laptop memory, more once the M1 observability stack is added.
- Slower `make up` than with Redpanda.

## Revisit when

The full local stack becomes too heavy for a typical laptop (for example, `make up` misses its 2-minute target or causes swapping). Then switch **local dev** to Redpanda (same Kafka API) and **keep real Kafka in CI**.

## Links

- [M0 design doc §6.4, §9](../design/M0-foundations.md#64-local-stack-docker-compose)
- [Kafka KRaft](https://kafka.apache.org/documentation/#kraft)
