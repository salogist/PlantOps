# ADR 0002: Technology Stack Selection

## Status
Accepted

## Context
PlantOps requires a high-performance, robust, and maintainable backend with minimal external operational dependencies.

## Decision
We select:
- **Language**: Go 1.24+ (standard library patterns, strong type safety, static binaries).
- **HTTP Routing**: `github.com/go-chi/chi/v5` (idiomatic net/http compatibility, lightweight, composable middleware).
- **Database Driver**: `github.com/jackc/pgx/v5` with connection pooling (`pgxpool`).
- **Query Layer**: `sqlc` (compiles type-safe Go code directly from explicit SQL queries).
- **Migrations**: `goose` (version-controlled SQL migrations).
- **Logging**: Standard library `log/slog` structured JSON logs.
- **Errors**: RFC 9457 Problem Details format (`application/problem+json`).

## Consequences
- **Positive**: High throughput, low memory footprint, zero reflection-heavy ORM magic, explicit SQL query review in PRs.
- **Negative**: Generated SQLC files must be kept in sync with schema migrations.
