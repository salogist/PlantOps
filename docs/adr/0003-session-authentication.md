# ADR 0003: Opaque Server-Side Session Authentication

## Status
Accepted

## Context
PlantOps targets browser-based desktop and tablet use within factories. Stateless JWT tokens suffer from revocation challenges (cannot easily revoke a compromised token or kick out a suspended user without blacklisting infrastructure) and increased token parsing overhead.

## Decision
We implement **opaque server-side sessions**:
1. Upon authentication, a cryptographically secure 256-bit random opaque token is generated.
2. The SHA-256 hash of the token is stored in PostgreSQL alongside `user_id`, `expires_at`, and `last_active_at`.
3. The token is sent to the client via `HttpOnly`, `SameSite=Lax`, and `Secure` cookie, as well as returned in the JSON login response for Bearer token API clients.
4. On logout, password reset, or account suspension, the session row is deleted immediately.

## Consequences
- **Positive**: Immediate revocation capability, high entropy, zero JWT signature vulnerability risk.
- **Negative**: Requires a database lookup per authenticated request (mitigated by index on `token_hash` and fast pgx connection pool).
