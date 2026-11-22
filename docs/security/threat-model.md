# PlantOps Security & Threat Model

This document outlines security trust boundaries, tenant isolation controls, authentication mechanisms, and OWASP API Top 10 threat mitigations.

## 1. Trust Boundaries
1. **Public Edge**: Client requests passing through ingress/reverse proxy over HTTPS.
2. **HTTP Application Layer**: Net/http + Chi router with RequestID, Logger, Recoverer, BodyLimit, RateLimiter, and CORS allowlisting.
3. **Application & Domain Layer**: Business logic, role-based authorization matrix, session validation.
4. **Database Storage Layer**: PostgreSQL connection pool (`pgxpool`) enforcing schemas, composite foreign keys, and uniqueness constraints.

## 2. Authentication & Session Management
- **Passwords**: Hashed with **Argon2id** (64MB memory, 3 iterations, 4 parallelism threads, 16-byte random salt). Plaintext passwords are never stored or logged.
- **Session Tokens**: 256-bit cryptographically random opaque tokens generated via `crypto/rand`.
- **Server-Side Verification**: Only SHA-256 hashes of session tokens are stored in the database.
- **Cookies**: Emitted with `HttpOnly`, `SameSite=Lax`, and `Secure` (in production).
- **Session Invalidation**: Immediate session removal on logout, credential change, or account deactivation.

## 3. Multi-Tenant Isolation
- **Tenant Scoping**: All tenant-owned records have `organization_id`; all facility-scoped records have `facility_id`.
- **Broken Object-Level Authorization (BOLA)**: Lookups never trust client-provided IDs. `AuthorizeFacilityAccess` verifies that the target facility belongs to the authenticated user's organization and facility scope before executing any read or write.
- **Automated Regression Tests**: `tests/integration_test.go` verifies cross-tenant access denial for every resource family.

## 4. Input Validation & Concurrency Controls
- **SQL Injection**: Prevented using parameterized queries generated via SQLC and executed via pgx. String concatenation in SQL is prohibited.
- **Resource Exhaustion**: Request body size limit (1MB default), bounded pagination (max 100 items), and query timeouts.
- **Concurrent Duplicate Downtime**: Guarded at the database level using a PostgreSQL partial unique index:
  `CREATE UNIQUE INDEX idx_downtime_one_open_per_asset ON downtime_events (facility_id, asset_id) WHERE status = 'open' AND asset_id IS NOT NULL;`
