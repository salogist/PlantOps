# PlantOps Chaos Engineering & Game Day Runbook

> **Rule:** Never run chaos experiments in production without a defined blast radius, an active rollback trigger, and an observer watching Golden Signals in Grafana (`http://localhost:3001`).

---

## Drill 1: Redis Outage (Graceful Degradation)
- **Hypothesis:** If Redis becomes unreachable while `api` is under load, `RedisLimiter` and `RedisCache` fall back to local memory within `150ms` per call, returning zero `5xx` errors on operator downtime reporting.
- **Fault Injection:**
  ```bash
  docker compose --profile scaling up -d
  docker stop plantops-redis
  ```
- **Verification:**
  1. Run `k6 run tests/load/downtime_slo.js` against `http://localhost:8088`.
  2. Confirm `slog` emits `"redis rate limiter degraded, falling back to local limiter"` warnings.
  3. Confirm `http_req_failed` stays `0%`.
- **Recovery:** `docker start plantops-redis` and verify automatic reconnection with zero API restart.

---

## Drill 2: Database Connection Pool Saturation
- **Hypothesis:** When `pgxpool` acquired connections exceed 85% of `DATABASE_MAX_CONNS`, Prometheus fires `PlantOpsDBPoolSaturation` within 3 minutes and bounded request timeouts prevent goroutine leaks.
- **Fault Injection:**
  1. Start `api` with `DATABASE_MAX_CONNS=5` and run `k6` with 50 VUs.
  2. Optionally inject artificial query delay (`pg_sleep(2)` in a separate test session holding locks).
- **Verification:**
  1. Check `/metrics` (`plantops_db_pool_acquired_conns`) and Prometheus Alerts (`/alerts`).
  2. Verify `/ready` fails cleanly (`503`) if DB pings time out, removing the pod from load-balancer rotation.
- **Abort Condition:** If `p99` exceeds `2s` for >5 minutes during a live drill, restore `DATABASE_MAX_CONNS=25`.

---

## Drill 3: Slow / Failing Downstream Webhook (Circuit Breaker + DLQ)
- **Hypothesis:** When the external webhook endpoint returns `503` or hangs (`>5s`), `worker` trips its `CircuitBreaker` to `open` after 5 failures, schedules exponential backoff retries + DLQ (`dead_letter`), and API `downtime.reported` `p95` remains `<150ms`.
- **Fault Injection:**
  1. Point `WEBHOOK_URL=http://localhost:9999/dead-endpoint` on `plantops-worker`.
  2. Report 6 downtime events via API.
- **Verification:**
  1. Confirm API returns `201 Created` immediately (`<50ms`).
  2. Confirm `worker` logs `"outbox delivery failed, scheduled retry or DLQ"` and trips circuit breaker.
  3. Confirm events transition to `dead_letter` in `outbox_events` after `max_attempts=5`.
