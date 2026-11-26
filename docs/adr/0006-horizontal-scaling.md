# ADR-0006: Distributed Rate Limiting, Caching & API Idempotency

- **Status:** Accepted
- **Date:** 2026-11-24
- **Phase:** 4 — Horizontal Scalability & Statelessness

## Context
PlantOps currently stores rate-limiting buckets in process memory (`sync.Mutex`). When scaling the `api` service to multiple stateless replicas behind a load balancer:
1. Per-node in-memory rate limits diverge across replicas (`N * limit` effective quota).
2. Factory-floor tablets on unstable Wi-Fi frequently retry `POST /downtime-events` and `POST /work-orders` after network timeouts; without idempotency keys, a successful first request followed by a client retry returns `409 Conflict` or creates duplicate work orders.
3. Repeated reads of facility metadata and active asset registries hit PostgreSQL on every request.

## Decision
1. **Optional Redis Integration (`REDIS_URL`):**
   - Introduce `github.com/redis/go-redis/v9` configured via `REDIS_URL` (optional).
   - When `REDIS_URL` is empty or Redis is unreachable, all subsystems **gracefully degrade** to local in-memory implementations with structured warning logs (zero hard startup dependency on Redis for dev/tests).
2. **Distributed Rate Limiter (Atomic Lua Script):**
   - Implement a Redis sliding-window / fixed-window counter via `redis.NewScript` (`INCR` + `PEXPIRE`) behind a shared `ratelimit.RateLimiter` interface.
   - On Redis error, fall back to the local in-memory token bucket (`fail-open` with fallback protection).
3. **API Idempotency (`Idempotency-Key` Middleware):**
   - Intercept `POST` mutations on `/downtime-events` and `/work-orders` when `Idempotency-Key` header is present.
   - Scope keys by `(organization_id/user_id, method, path, idempotency_key)` to prevent cross-tenant replay.
   - Cache response status + headers + body for 24 hours; replay exact response on retry without re-executing business logic.
4. **Read-Through Cache (`internal/platform/cache`):**
   - Provide a generic `Cache` abstraction (Redis-backed with in-memory fallback) for hot read paths with explicit TTL and invalidation on writes.
5. **Multi-Replica Load Balancing:**
   - Configure Caddy reverse proxy (`deploy/caddy/Caddyfile`) in `docker-compose.yml` (`scaling` profile) distributing traffic across 2+ stateless `api` replicas.

## Consequences
- **Positive:** Safe horizontal scaling, resilient retries on factory-floor networks, reduced PostgreSQL read load, and zero single-point-of-failure if Redis restarts.
- **Negative:** Slight added complexity for cache invalidation on asset mutations; requires keeping `Idempotency-Key` payloads bounded (`<= MaxRequestBodyBytes`).
