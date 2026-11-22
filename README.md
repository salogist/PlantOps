# PlantOps

> A practical production downtime and maintenance operations system that helps factories record equipment interruptions, coordinate maintenance work, and understand lost production time.

---

## Table of Contents
- [Product Overview](#product-overview)
- [Prerequisites](#prerequisites)
- [Quick Start](#quick-start)
- [Local Development Commands](#local-development-commands)
- [Architecture & Domain](#architecture--domain)
- [API Contract & Documentation](#api-contract--documentation)
- [Testing & Quality Assurance](#testing--quality-assurance)
- [Security & Tenant Isolation](#security--tenant-isolation)
- [License](#license)

---

## Product Overview
Small and medium-sized manufacturing plants frequently manage equipment breakdowns, work orders, shifts, and energy outages across paper logs, spreadsheets, and messaging groups. PlantOps provides:
- **Tenant & Facility Hierarchy**: Multi-tenant organizations with facility-scoped permissions and IANA time zones (e.g. `Asia/Tehran`).
- **Asset Registry**: Facility-unique asset codes, production line grouping, and soft retirement lifecycle.
- **Downtime Management**: Fast incident reporting with an invariant guarantee of **at most one open downtime event per asset** enforced via PostgreSQL partial unique index.
- **Maintenance Work Orders**: Explicit state transitions (`open` $\rightarrow$ `in_progress` $\rightarrow$ `completed`), duplicate prevention when linked to downtime, technician assignment, work notes, and preventive schedules.
- **Operational Calendar**: Facility shifts (supporting cross-midnight windows) and energy availability windows with advisory conflict warnings.
- **Operational Analytics**: MTTR, downtime duration, top failure categories, top downtime assets, decimal cost calculations, and CSV export.

---

## Prerequisites
- **Go**: 1.24+ (tested on Go 1.24/1.27)
- **PostgreSQL**: 15+
- **Docker & Docker Compose** (optional for containerized runtime)
- **SQLC** (v1.27+) & **Goose** (v3.22+) for code generation and schema migrations

---

## Quick Start

### 1. Clone & Configure Environment
```bash
cp .env.example .env # or configure environment variables
```

### 2. Start PostgreSQL with Docker Compose
```bash
docker compose up -d postgres
```

### 3. Run Database Migrations
```bash
make migrate-up
# or manually:
go run cmd/migrate/main.go up
```

### 4. Build and Start the API Server
```bash
make run
# or:
go run cmd/api/main.go
```
The API is now running at `http://localhost:8080`.

---

## Local Development Commands

| Command | Description |
|---|---|
| `make build` | Compiles `bin/api` and `bin/migrate` |
| `make test` | Runs all unit and integration tests |
| `make test-race` | Runs tests with the Go race detector enabled |
| `make vet` | Executes `go vet ./...` |
| `make generate` | Regenerates type-safe Go code from SQL queries via `sqlc` |
| `make migrate-up` | Applies pending database migrations |
| `make migrate-down` | Rolls back the latest database migration |
| `make migrate-status` | Displays migration version status |
| `make docker-build` | Builds production multi-stage Docker image |

---

## Architecture & Domain
- **Modular Monolith**: See [docs/architecture.md](docs/architecture.md) for package structure, service interactions, and dependency rules.
- **Domain Glossary**: See [docs/domain-glossary.md](docs/domain-glossary.md) for ubiquitous language and invariants.
- **KPI Dictionary**: See [docs/kpi-dictionary.md](docs/kpi-dictionary.md) for exact formulas and inclusion criteria for MTTR, duration, and cost metrics.
- **Architecture Decision Records**:
  - [ADR 0001: Modular Monolith](docs/adr/0001-modular-monolith.md)
  - [ADR 0002: Technology Stack](docs/adr/0002-technology-stack.md)
  - [ADR 0003: Session Authentication](docs/adr/0003-session-authentication.md)
  - [ADR 0004: Concurrency Guards for Downtime](docs/adr/0004-concurrency-guards-downtime.md)

---

## API Contract & Documentation
The complete OpenAPI 3.1 REST contract is available at [api/openapi.yaml](api/openapi.yaml).
- **Base Path**: `/api/v1`
- **Error Format**: RFC 9457 Problem Details (`application/problem+json`) with machine-readable error codes:
  - `BAD_REQUEST`, `VALIDATION_ERROR`, `UNAUTHORIZED`, `FORBIDDEN`, `NOT_FOUND`, `CONFLICT`, `RATE_LIMITED`, `INTERNAL_SERVER_ERROR`.

### Key Endpoints:
- `GET /health` - Liveness probe
- `GET /ready` - Readiness probe (verifies database connectivity)
- `GET /metrics` - Prometheus metrics export
- `POST /api/v1/auth/register` - Organization and owner onboarding
- `POST /api/v1/auth/login` - Session authentication
- `GET /api/v1/facilities/{facilityID}/assets` - Asset registry
- `POST /api/v1/facilities/{facilityID}/downtime-events` - Downtime reporting
- `POST /api/v1/facilities/{facilityID}/work-orders` - Maintenance work orders
- `GET /api/v1/facilities/{facilityID}/calendar` - Calendar & energy conflict detection
- `GET /api/v1/facilities/{facilityID}/analytics/downtime-summary` - MTTR & downtime metrics
- `GET /api/v1/facilities/{facilityID}/analytics/export` - Bounded CSV export

---

## Security & Tenant Isolation
- **Authentication**: Argon2id password hashing + 256-bit cryptographically secure opaque session tokens stored as SHA-256 server-side.
- **Tenant Scoping**: All mutations and queries are authorized through `AuthorizeFacilityAccess`, validating organization and facility ownership before execution.
- **Threat Model**: See [docs/security/threat-model.md](docs/security/threat-model.md).
- **Runbooks**:
  - [Deployment Runbook](docs/runbooks/deployment.md)
  - [Backup and Restore Runbook](docs/runbooks/backup-restore.md)
  - [Disaster Recovery Runbook](docs/runbooks/disaster-recovery.md)

---

## License
Proprietary & Confidential. All rights reserved.
