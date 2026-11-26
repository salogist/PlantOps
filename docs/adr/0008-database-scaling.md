# ADR-0008: PostgreSQL Read/Write Splitting, Cursor Pagination, Partitioning & RLS

- **Status:** Accepted
- **Date:** 2026-11-27
- **Phase:** 6 — Database Scalability & Defense-in-Depth

## Context
As tenant data in `downtime_events`, `work_orders`, and `audit_logs` grows to millions of rows:
1. Heavy analytical aggregations (`/analytics/*`, CSV exports) compete with low-latency operator writes on the primary PostgreSQL instance.
2. `OFFSET`-based pagination degrades linearly ($O(N)$) on deep pages.
3. Tenant isolation currently relies exclusively on application-layer middleware and `WHERE organization_id = $1` clauses.

## Decision
1. **Read/Write Connection Splitting (`DATABASE_READ_URL`):**
   - Extend `database.DB` with an optional `ReadPool` configured via `DATABASE_READ_URL`.
   - When unset or unreachable, `ReadPoolOrPrimary()` falls back to the primary pool.
   - Route `analytics` service queries to `ReadPoolOrPrimary()`.
2. **Keyset (Cursor) Pagination:**
   - Add composite `(created_at DESC, id DESC)` / `(started_at DESC, id DESC)` indexes and `sqlc` keyset queries for `downtime_events` and `audit_logs`.
   - Support `?cursor=<base64>` alongside existing `?limit=&offset=` for backward compatibility.
3. **PostgreSQL Row-Level Security (RLS) Defense-in-Depth:**
   - Enable RLS policies on `assets`, `downtime_events`, `work_orders`, and `audit_logs` bound to `current_setting('app.current_org_id', true)`.
   - Provide `DB.RunInOrgTx(ctx, orgID, fn)` setting `SET LOCAL app.current_org_id` inside transactions so PostgreSQL enforces tenant boundaries as a second safety net.
4. **Table Partitioning & Archival:**
   - Document online range-partitioning migration & retention procedure in `docs/runbooks/db-partitioning.md` for high-volume `audit_logs` and historical `downtime_events`.

## Consequences
- **Positive:** Analytical workloads isolated from OLTP writes; $O(1)$ deep-page pagination; engine-level multi-tenant defense-in-depth.
- **Negative:** Requires managing read-replica lag expectations on analytics dashboards (typically <1s).
