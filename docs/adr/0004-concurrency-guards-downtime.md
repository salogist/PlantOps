# ADR 0004: Concurrency Guards for Downtime Events

## Status
Accepted

## Context
In factory environments, multiple operators or supervisors may notice a machine stoppage simultaneously and submit downtime reports at the exact same moment. Creating duplicate open downtime events for the same equipment creates corrupt downtime histories, skewed MTBF metrics, and operational confusion.

Application-level pre-checks alone (`SELECT ... WHERE status = 'open'`) are vulnerable to race conditions under concurrent requests.

## Decision
We enforce the single-open-downtime-per-asset invariant at the database level using a PostgreSQL partial unique index:
```sql
CREATE UNIQUE INDEX idx_downtime_one_open_per_asset 
    ON downtime_events (facility_id, asset_id) 
    WHERE status = 'open' AND asset_id IS NOT NULL;
```

When a concurrent request triggers a uniqueness violation (`SQLSTATE 23505`), the application catches the error and maps it to a deterministic HTTP 409 Conflict Problem Details response.

## Consequences
- **Positive**: Absolute mathematical guarantee against duplicate open downtime records regardless of concurrency or network retries.
- **Negative**: Closing/resolving an event must update the `status` column to remove it from the partial index predicate.
