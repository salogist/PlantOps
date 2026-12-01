# Runbook: PostgreSQL Table Partitioning & Archival

## Purpose
Keep `audit_logs` and `downtime_events` query latency flat as PlantOps scales beyond 10M+ rows per table.

## Monthly Range Partitioning Strategy (`audit_logs`)
1. Create partitioned shadow table:
   ```sql
   CREATE TABLE audit_logs_partitioned (
       LIKE audit_logs INCLUDING DEFAULTS INCLUDING CONSTRAINTS
   ) PARTITION BY RANGE (created_at);
   ```
2. Pre-create monthly partitions (e.g. `audit_logs_2026_11`, `audit_logs_2026_12`) and a default partition (`audit_logs_default`).
3. Backfill historical rows in bounded batches (10,000 rows/tx) during low-traffic maintenance windows, then atomically swap tables inside a short `LOCK TABLE` transaction.
4. Drop or detach partitions older than the tenant retention window (e.g., 365 days) to cold object storage (`pg_dump` / Parquet export) with zero `VACUUM` bloat.
