# ADR-0007: Transactional Outbox Pattern & Asynchronous Notification Worker

- **Status:** Accepted
- **Date:** 2026-11-26
- **Phase:** 5 — Asynchronous Processing & Event-Driven Resilience

## Context
When critical factory-floor events occur (e.g., `downtime.reported`, `downtime.resolved`, `work_order.completed`), PlantOps needs to dispatch notifications to external systems (Slack/Teams webhooks, PagerDuty, or ERP/MES integrations).
Executing outbound HTTP calls inline inside API handlers would:
1. Increase latency on operator downtime reporting (violating our `p95 < 150ms` SLO).
2. Create dual-write inconsistency if the database commit succeeds but the webhook fails (or vice versa).

## Decision
1. **Transactional Outbox (`outbox_events` table):**
   - Domain services (`downtime`, `workorder`) write domain events to `outbox_events` inside the **same PostgreSQL transaction** (`db.RunInTx` + `queries.WithTx(tx)`) as the business state mutation.
2. **Dedicated Worker Binary (`cmd/worker`):**
   - A standalone `worker` service polls `outbox_events` using PostgreSQL `FOR UPDATE SKIP LOCKED`, allowing multiple worker replicas to run concurrently without double-processing.
   - Failed deliveries retry with **exponential backoff + jitter** up to `max_attempts`, after which they transition to `dead_letter` (DLQ) for inspection/replay.
3. **Circuit Breaker & Bounded Timeouts:**
   - Outbound webhook deliveries are protected by a thread-safe **Circuit Breaker** (`internal/platform/resilience/circuit_breaker.go`) with closed $\to$ open $\to$ half-open state transitions and a strict HTTP client timeout (`5s`).

## Consequences
- **Positive:** At-least-once event delivery guaranteed atomically with DB writes; zero impact on API p95 latency during downstream outages; horizontal scaling of workers via `SKIP LOCKED`.
- **Negative:** Downstream consumers must be idempotent (each event carries a unique `id` as `X-PlantOps-Event-ID`).
