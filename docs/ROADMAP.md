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

- [ ] **ADR-0005**: OpenTelemetry instrumentation & observability stack selection
- [ ] **Distributed Tracing (OpenTelemetry)**:
  - Instrument HTTP router (`otelchi`), `pgxpool` SQL queries, and outgoing calls with W3C `traceparent` propagation
  - Correlate `trace_id` and `span_id` inside structured `log/slog` JSON logs
- [ ] **Metrics & Dashboards**:
  - Expose RED metrics (Rate, Errors, Duration histograms) and DB pool saturation (`pgxpool` acquired/idle/wait counts)
  - Add business metrics (`plantops_downtime_open_gauge`, `plantops_work_orders_completed_total`)
  - Add `observability` profile to `docker-compose.yml` (Prometheus + Grafana + Tempo/Jaeger) with pre-provisioned JSON dashboards
- [ ] **SLIs, SLOs & Error Budgets (`docs/sre/slos.md`)**:
  - Define Availability SLO (`99.9%` on operator downtime reporting) and Latency SLO (`p95 < 150ms`, `p99 < 400ms`)
  - Write multi-window, multi-burn-rate Prometheus alert rules (`deploy/prometheus/alerts.yml`)

### Phase 4: Horizontal Scalability & Statelessness (`feature/04-horizontal-scaling`)
**Goal:** Run multiple stateless `api` replicas behind a load balancer without shared-memory bottlenecks.

- [ ] **ADR-0006**: Distributed rate limiting, caching, and API idempotency strategy
- [ ] **Redis-Backed Distributed Rate Limiter**:
  - Replace single-node in-memory token bucket with atomic Redis Lua script (`EVALSHA`)
  - Implement graceful fallback if Redis is temporarily unreachable (fail-open with warning metric)
- [ ] **Read-Through Caching**:
  - Cache hot read paths (session lookup, facility metadata, active asset list) in Redis with explicit TTL and write-through invalidation
- [ ] **Idempotency Keys**:
  - Support `Idempotency-Key` header on `POST /downtime-events` and `POST /work-orders` so flaky factory-floor Wi-Fi retries never duplicate actions
- [ ] **Multi-Replica Load Balancing**:
  - Add Caddy/Nginx reverse proxy in `docker-compose.yml` scaling `api` to 2+ instances

### Phase 5: Asynchronous Processing & Event-Driven Resilience (`feature/05-async-outbox`)
**Goal:** Decouple critical-path factory writes from slow external notifications and background jobs.

- [ ] **ADR-0007**: Transactional Outbox pattern & background worker architecture
- [ ] **Transactional Outbox (`outbox_events` table)**:
  - Persist domain events (`downtime.reported`, `work_order.assigned`, `work_order.completed`) in the same DB transaction as state changes
- [ ] **Background Worker (`cmd/worker`)**:
  - Relay outbox events with exponential backoff + jitter, idempotent consumers, and Dead-Letter Queue (DLQ) inspection
  - Dispatch critical downtime alerts via Webhook / Slack / Email without blocking HTTP handlers
- [ ] **Circuit Breakers & Timeouts**:
  - Protect external HTTP/SMTP calls with bounded timeouts and circuit breakers

### Phase 6: Database Scalability & Defense-in-Depth (`feature/06-database-scaling`)
**Goal:** Keep query latency flat as tenant data grows to millions of rows.

- [ ] **ADR-0008**: PostgreSQL read/write splitting, partitioning, and Row-Level Security
- [ ] **Read/Write Connection Splitting**:
  - Route heavy `/analytics/*` and CSV export queries to a PostgreSQL Read Replica pool
- [ ] **Cursor-Based (Keyset) Pagination**:
  - Upgrade `downtime_events` and `audit_logs` from `OFFSET` to cursor pagination (`(created_at, id)`)
- [ ] **Table Partitioning**:
  - Range-partition `audit_logs` and historical `downtime_events` by month with retention policy
- [ ] **PostgreSQL Row-Level Security (RLS)**:
  - Enforce `organization_id` isolation at the database engine layer as defense-in-depth

### Phase 7: Load Testing, Chaos Drills & Kubernetes Readiness (`sre/07-load-chaos-k8s`)
**Goal:** Verify reliability under stress and automate production deployment guardrails.

- [ ] **k6 Load & Soak Tests (`tests/load/`)**:
  - Simulate 500 concurrent factory tablets + analytics dashboards; assert SLO compliance in CI
- [ ] **Chaos Engineering & Game Days (`docs/sre/game-days.md`)**:
  - Drill 1: Redis outage (verify graceful degradation of rate limiter & cache)
  - Drill 2: Database connection saturation & query timeout handling
  - Drill 3: Slow/failing webhook downstream (verify DLQ & non-blocking API)
  - Write blameless postmortem template (`docs/sre/postmortem-template.md`)
- [ ] **Kubernetes Deployment Manifests (`deploy/k8s/`)**:
  - Deployment with `livenessProbe` (`/health`), `readinessProbe` (`/ready`), `PodDisruptionBudget`, `HorizontalPodAutoscaler`, and non-root security context
