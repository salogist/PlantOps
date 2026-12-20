# PlantOps — Production-Readiness, Scalability & SRE Roadmap

This document is the single source of truth for evolving **PlantOps** from a functional modular monolith into a horizontally scalable, observable, SRE-hardened production system.

> **Visibility Rule:** Every Phase maps to a dedicated Git branch, Architecture Decision Record (`docs/adr/`), and pull request. Checkboxes (`- [ ]` $\to$ `- [x]`) must be updated in the same PR that completes the deliverable.

---

## Git & Branching Strategy

To keep progress auditable and production-safe:

1. **Protected `main` branch**: Always deployable; no direct commits. All work lands via Pull Requests.
2. **Branch Naming Convention**:
   - `feature/<phase>-<topic>`: Application features & platform upgrades (e.g., `feature/03-observability-otel`).
   - `sre/<topic>`: SLOs, alerting rules, load tests, chaos drills, and runbooks.
   - `docs/<topic>`: ADRs, architecture updates, and roadmap revisions.
   - `fix/<topic>`: Bug fixes and postmortem action items.
3. **Commit & Release Discipline**:
   - Strictly follow **Conventional Commits** (`feat:`, `fix:`, `docs:`, `perf:`, `chore:`, `test:`).
   - Tag completed phases with Semantic Versioning (`v1.0.0`, `v1.1.0`, ...).
   - Every architectural change requires an **ADR** in `docs/adr/` *before* implementation.

---

## Completed Foundation

### Phase 1: Core Platform & Modular Monolith (`v1.0.0`)
- [x] Go modular monolith (`net/http` + `chi/v5`), PostgreSQL (`pgxpool`), `sqlc`, `goose` migrations
- [x] Multi-tenant data model (`organization_id`, `facility_id`) with strict tenant boundary middleware
- [x] Argon2id password hashing, opaque SHA-256 server-side sessions, RBAC permissions matrix
- [x] Core invariant: at most one open downtime event per asset (DB partial unique index)
- [x] Work order state machine, cross-midnight shifts, energy windows, MTTR & decimal cost analytics
- [x] RFC 9457 Problem Details, embedded OpenAPI 3.1 + Scalar (`/docs`) + Swagger UI (`/swagger`)
- [x] Docker multi-stage build, `docker-compose.yml`, GitHub Actions CI, ADRs 0001–0004, baseline runbooks

### Phase 2: Operator & Manager Web Frontend (`feature/02-frontend-web-app`)
- [x] React + TypeScript + Vite + Tailwind CSS v4 SPA in `web/`
- [x] Multi-facility switcher, thumb-friendly Downtime Quick-Log, Work Order execution, Asset Registry, Shifts/Energy Calendar, and CSV Analytics export

---

## Upcoming Engineering & SRE Phases

### Phase 3: Full-Stack Observability & SRE Foundations (`feature/03-observability-sre`)
**Goal:** Make every request, query, and failure mode measurable, traceable, and alertable.

- [x] **ADR-0005**: OpenTelemetry instrumentation & observability stack selection
- [x] **Distributed Tracing (OpenTelemetry)**:
  - Instrument HTTP middleware with W3C `traceparent` propagation & route-template spans
  - Correlate `trace_id` and `span_id` inside structured `log/slog` JSON logs
- [x] **Metrics & Dashboards**:
  - Expose RED metrics (Rate, Errors, Duration histograms) and DB pool saturation (`pgxpool` acquired/idle/total/max conns)
  - Add `observability` profile to `docker-compose.yml` (Prometheus + Grafana + Tempo) with pre-provisioned JSON dashboards
- [x] **SLIs, SLOs & Error Budgets (`docs/sre/slos.md`)**:
  - Define Availability SLO (`99.9%` on operator downtime reporting) and Latency SLO (`p95 < 150ms`, `p99 < 400ms`)
  - Write multi-window, multi-burn-rate Prometheus alert rules (`deploy/prometheus/alerts.yml`)

### Phase 4: Horizontal Scalability & Statelessness (`feature/04-horizontal-scaling`)
**Goal:** Run multiple stateless `api` replicas behind a load balancer without shared-memory bottlenecks.

- [x] **ADR-0006**: Distributed rate limiting, caching, and API idempotency strategy
- [x] **Redis-Backed Distributed Rate Limiter**:
  - Replace single-node in-memory token bucket with atomic Redis Lua script (`INCR` + `PEXPIRE`)
  - Implement graceful fallback if Redis is temporarily unreachable (fail-open to local limiter with warning log)
- [x] **Read-Through Caching (`internal/platform/cache`)**:
  - Provide Redis-backed cache with in-memory fallback, explicit TTL, and graceful degradation
- [x] **Idempotency Keys**:
  - Support `Idempotency-Key` header on `POST /downtime-events` and `POST /work-orders` so flaky factory-floor Wi-Fi retries never duplicate actions
- [x] **Multi-Replica Load Balancing**:
  - Add Caddy reverse proxy (`deploy/caddy/Caddyfile`) in `docker-compose.yml` (`scaling` profile) for stateless `api` replicas

### Phase 5: Asynchronous Processing & Event-Driven Resilience (`feature/05-async-outbox`)
**Goal:** Decouple critical-path factory writes from slow external notifications and background jobs.

- [x] **ADR-0007**: Transactional Outbox pattern & background worker architecture
- [x] **Transactional Outbox (`outbox_events` table)**:
  - Persist domain events (`downtime.reported`, `downtime.resolved`, `work_order.completed`) in the same DB transaction as state changes
- [x] **Background Worker (`cmd/worker`)**:
  - Relay outbox events using `FOR UPDATE SKIP LOCKED` with exponential backoff + jitter, idempotent headers, and Dead-Letter Queue (`dead_letter`) handling
  - Dispatch critical downtime alerts via Webhook HTTP sink without blocking API handlers
- [x] **Circuit Breakers & Timeouts**:
  - Protect external HTTP calls with bounded 5s timeouts and a thread-safe Circuit Breaker (`internal/platform/resilience/circuit_breaker.go`)

### Phase 6: Database Scalability & Defense-in-Depth (`feature/06-database-scaling`)
**Goal:** Keep query latency flat as tenant data grows to millions of rows.

- [x] **ADR-0008**: PostgreSQL read/write splitting, partitioning, and Row-Level Security
- [x] **Read/Write Connection Splitting**:
  - Route heavy `/analytics/*` and CSV export queries to `ReadPoolOrPrimary()` (`DATABASE_READ_URL` with automatic primary fallback)
- [ ] **Cursor-Based (Keyset) Pagination (Deferred Wiring)**:
  - Keyset cursor encoding (`internal/httputil/cursor.go`), composite cursor indexes, and `sqlc` cursor queries exist for `downtime_events` and `audit_logs`, but HTTP endpoints still use `limit`/`offset` (see ADR-0009)
- [x] **Table Partitioning**:
  - Document online monthly range-partitioning & archival runbook (`docs/runbooks/db-partitioning.md`)
- [ ] **PostgreSQL Row-Level Security (RLS) (Deferred Wiring)**:
  - Migration enables RLS policies and `DB.RunInOrgTx` exists, but production paths still use the owner role without setting `app.current_org_id`; tenant isolation is enforced in app middleware and SQL `WHERE` clauses (see ADR-0009)

### Phase 7: Load Testing, Chaos Drills & Kubernetes Readiness (`sre/07-load-chaos-k8s`)
**Goal:** Verify reliability under stress and automate production deployment guardrails.

- [x] **k6 Load & Soak Tests (`tests/load/`)**:
  - Simulate concurrent factory-floor downtime reporting + analytics traffic; assert SLO compliance (`http_req_failed < 0.1%`, `p95 < 150ms`)
- [x] **Chaos Engineering & Game Days (`docs/sre/game-days.md`)**:
  - Drill 1: Redis outage (verify graceful degradation of rate limiter & cache)
  - Drill 2: Database connection saturation & query timeout handling
  - Drill 3: Slow/failing webhook downstream (verify DLQ & non-blocking API)
  - Write blameless postmortem template (`docs/sre/postmortem-template.md`)
- [x] **Kubernetes Deployment Manifests (`deploy/k8s/`)**:
  - Deployments (`api`, `worker`) with `livenessProbe` (`/health`), `readinessProbe` (`/ready`), `PodDisruptionBudget`, `HorizontalPodAutoscaler`, and non-root read-only security context

### Phase 8: Realistic Demo Seeding & Admin / SRE UI (`feature/08-seed-and-admin-ui`)
**Goal:** Provide instant realistic factory data and full visibility into RBAC, audit trails, and outbox/DLQ state from the web UI.

- [x] **Database Seed CLI (`cmd/seed/main.go`, `make seed`)**:
  - Idempotently seed multi-facility industrial organization, production lines, assets, shifts, energy windows, historical downtimes, and active work orders
- [x] **Outbox Inspection Endpoint**:
  - Add `GET /api/v1/organizations/{orgID}/outbox-events` for admins/owners
- [x] **Admin, Audit & Outbox UI (`web/src/pages/AdminPage.tsx`)**:
  - Team & RBAC member management, immutable Audit Trail table, and Outbox / Dead-Letter Queue monitor

### Phase 9: Smart Factory Floor — Live SSE & Asset QR Codes (`feature/09-live-floor-qr`)
**Goal:** Deliver real-time floor visibility via Server-Sent Events and instant mobile downtime reporting via machine QR stickers.

- [x] **Live SSE Event Broker (`internal/platform/events/broker.go`)**:
  - Facility-scoped pub/sub broadcasting `downtime.reported`, `downtime.resolved`, and `downtime.cancelled` over `GET /api/v1/facilities/{facilityID}/events/stream`
- [x] **Asset QR Code Endpoint**:
  - `GET /api/v1/facilities/{facilityID}/assets/{assetID}/qr` returning printable 256x256 PNG QR codes deep-linking to machine downtime reporting
- [x] **Frontend Live Feed & QR Sticker Modal**:
  - Auto-refreshing `Live Feed` indicator on `DashboardPage`, printable QR Sticker Modal in `AssetsPage`, and URL deep-link pre-selection in `DowntimePage`

### Phase 10: Production CI/CD, Security Scanning & Release Automation (`ci/10-security-and-release`)
**Goal:** Enforce end-to-end build, vulnerability, and container security gates on every PR and automate tagged releases.

- [x] **Multi-Job CI Pipeline (`.github/workflows/ci.yml`)**:
  - Add `frontend` job (`npm ci` + `tsc --noEmit` + `vite build`) and build `api`, `migrate`, `worker`, `seed` binaries
- [x] **Supply-Chain & Vulnerability Scanning**:
  - Add `govulncheck ./...` and Trivy container image scanning (`CRITICAL,HIGH` gate) in CI
- [x] **Automated GHCR Release Pipeline (`.github/workflows/release.yml`)**:
  - Publish tagged container images to `ghcr.io` and generate GitHub Releases on `v*.*.*` tags; document in `docs/security/supply-chain.md`

### Phase 11: Architecture Hardening (`fix/11-architecture-hardening`)
**Goal:** Close real security, reliability, resource-leak, and API/UI contract defects without introducing speculative abstractions.

- [x] **ADR-0009**: Architecture hardening trade-offs, deferred complexity, and honest status of Phase 6 primitives
- [x] **Tenant & Domain Invariants**:
  - Close IDORs on work order notes (`AddNote`, `ListNotes`), validate org membership on `AssignWorkOrder`, and enforce `in_progress -> completed` in service and SQL
- [x] **Middleware Hardening**:
  - Preserve `http.Flusher`/`Unwrap()` for SSE, bound unmatched route metrics labels, harden CORS/idempotency, and gate `RealIP` behind `TRUST_PROXY`
- [x] **Resource Leaks, Outbox & Audit Atomicity**:
  - Add `MemoryCache` lazy expired-key sweep, `Limiter.Stop()`, throttled Redis fallback warnings, 5-minute outbox lease recovery, and transactional audit recording
- [x] **Contract Alignment & Small Refactors**:
  - Align frontend enums with backend validators, return `[]` instead of `null` for empty lists, split `handlers/schedule.go`, and export `middleware.ExtractToken`
