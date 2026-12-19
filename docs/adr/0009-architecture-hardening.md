# ADR-0009: Architecture Hardening & Deferred Complexity

- **Status:** Accepted
- **Date:** 2026-12-19
- **Phase:** 11 — Architecture Hardening

## Context
An architectural review of the PlantOps modular monolith identified concrete correctness, security, reliability, and contract-drift defects—alongside several primitives that were implemented ahead of actual production callers:

1. **Tenant & domain invariants:** Work order note endpoints (`AddNote`, `ListNotes`) bypassed `AuthorizeFacilityAccess` and facility ownership checks (IDOR). `AssignWorkOrder` did not verify active organization membership or terminal state, and `CompleteWorkOrder` bypassed the `in_progress -> completed` transition rule in both service and SQL.
2. **HTTP middleware correctness:** `responseWriterInterceptor` dropped `http.Flusher` (breaking SSE streaming with 500s) and emitted raw `r.URL.Path` on unmatched routes (unbounded Prometheus label cardinality). `CORS` paired `Access-Control-Allow-Credentials: true` with `*` and omitted `Idempotency-Key`/`traceparent`/`Idempotent-Replayed`. `Idempotency` cached 4xx errors, lacked a key-length cap, and allowed concurrent duplicate in-flight requests. Proxy headers were trusted unconditionally.
3. **Resource leaks & durability:** `MemoryCache` never evicted expired entries on write. `ratelimit.Limiter` leaked its cleanup goroutine and `cmd/api` constructed a discarded limiter when Redis was configured. `outbox_events` claimed as `processing` had no lease timeout, stranding rows on worker crash. Critical audit logs (`REPORT_DOWNTIME`, `RESOLVE_DOWNTIME`, `COMPLETE`) ran outside `RunInTx` with ignored errors.
4. **API/UI contract drift:** Frontend enums for `DowntimeCategory`, `WorkOrderPriority`, and `EnergyAvailabilityWindow.window_type` did not match backend validators, causing 400 errors in the UI. List handlers returned JSON `null` instead of `[]` when empty.
5. **Small structural duplication:** Schedule handlers lived inside `handlers/workorder.go`, and `handlers/auth.go` duplicated bearer/cookie token extraction from `middleware/auth.go`.

## Decision
1. **Fix invariants at the boundary and database layer:** Enforce `AuthorizeFacilityAccess` and work-order facility ownership in note handlers; check active org membership on assign; guard `CompleteWorkOrder` with `IsValidStatusTransition` and `WHERE status = 'in_progress'`.
2. **Harden middleware minimally:** Implement `Flush()` and `Unwrap()` on `responseWriterInterceptor`; label unmatched routes `"unmatched"`; stop pairing `*` with credentials and expose/allow idempotency and trace headers; gate `chi/middleware.RealIP` behind `TRUST_PROXY` (default `false`) and parse only `r.RemoteAddr` in `RateLimit`; bound idempotency keys to 255 bytes, cache only `2xx–3xx`, and reject concurrent in-flight duplicates with `409` (in-process map; see trade-offs).
3. **Close leaks and make outbox/audit reliable without schema migrations:** Sweep expired `MemoryCache` entries on write above 1,024 entries; add idempotent `Stop()` to `Limiter`/`RedisLimiter` and defer it in `cmd/api`; rename `slidingWindowScript` to `fixedWindowScript` and throttle Redis degradation warnings to once per 30s; reclaim stale `processing` outbox rows via a 5-minute `next_attempt_at` lease in `ClaimPendingOutboxEvents`; record critical audit entries inside `RunInTx` using `audit.NewRecorder(qtx)` and propagate errors.
4. **Align contracts and tidy small seams:** Match frontend enums to backend validators, initialize response slices with `make(..., 0, len(...))`, split schedule handlers into `handlers/schedule.go`, and export `middleware.ExtractToken`.

## Trade-offs & Deliberate Ceilings
- **In-process idempotency in-flight lock:** Protects a single replica with zero extra Redis round-trips; multi-replica simultaneous races still require Redis `SET NX` when deployed horizontally.
- **Lazy cache sweep:** Prevents unbounded growth from expired entries without background goroutines; active non-expired keys remain uncapped until an LRU or Redis eviction policy is needed.
- **Fixed-window Redis limiter:** Simple single-script atomic increment; bursts up to 2x limit can occur across window boundaries.
- **5-minute outbox lease:** Zero-migration crash recovery; handlers/webhooks must stay idempotent because slow processing exceeding 5 minutes can be re-claimed.

## Explicitly NOT Applied (YAGNI)
- **No microservices split:** Current domain coupling and scale fit a modular monolith; distributed transactions would add operational cost without benefit.
- **No Repository/DTO layer for CRUD domains (`facility`, `organization`, `asset`):** `sqlc` already provides typed persistence without extra mapping boilerplate.
- **No DI container:** Explicit constructor wiring in `internal/httpapi/router.go` remains small and readable.
- **No per-tenant `webhook_endpoints` table:** Single global webhook target remains sufficient until tenants need self-service subscriptions.

## Status of Unused Phase 6 Primitives
To avoid "paper security" or unused-feature claims, the following Phase 6 artifacts exist in the codebase but are **not wired into production request paths** yet:
- **PostgreSQL RLS & `DB.RunInOrgTx`:** The migration enables RLS policies that allow all rows when `app.current_org_id` is unset, and connections currently use the table-owner role (which bypasses RLS). Tenant isolation today is enforced solely by application middleware and scoped SQL `WHERE` clauses. Wire `RunInOrgTx` only alongside a dedicated non-superuser, non-owner DB role.
- **Cursor pagination (`httputil.EncodeCursor`/`DecodeCursor`, `ListDowntimeEventsCursor`, `ListAuditLogsCursor`):** Retained for future deep-page needs; endpoints currently use `limit`/`offset` until table sizes justify exposing `?cursor=` in OpenAPI and the UI.

## Consequences
- **Positive:** Closed cross-tenant IDORs and invalid state transitions; working SSE streaming; bounded Prometheus route cardinality; safer CORS/idempotency/proxy behavior; atomic audit/outbox writes; crash-recoverable outbox claiming; UI forms match backend validation.
- **Negative:** Multi-replica idempotency in-flight dedup and non-owner RLS enforcement remain explicit follow-ups once deployment topology requires them.
