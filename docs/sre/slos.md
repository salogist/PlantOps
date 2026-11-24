# PlantOps Service Level Objectives (SLOs) & Error Budget Policy

## 1. Critical User Journeys

PlantOps serves two primary reliability tiers:

1. **Tier 0 — Plant Floor Operator Path (Safety & Production Critical)**
   - Reporting and resolving machine downtime (`POST /api/v1/facilities/*/downtime-events`, `POST .../resolve`).
   - Authentication (`POST /api/v1/auth/login`, `GET /api/v1/auth/me`).
2. **Tier 1 — Maintenance & Analytics Path**
   - Work order lifecycle updates, asset registry, shift calendar, and analytical aggregations.

---

## 2. SLIs & SLOs (30-Day Rolling Window)

| Service / Journey | SLI Definition | 30-Day SLO Target | Monthly Error Budget |
| :--- | :--- | :--- | :--- |
| **Operator Downtime API Availability** | Proportion of non-4xx HTTP requests to `/api/v1/facilities/*/downtime-events*` returning `< 500` | **99.9%** | **43.2 minutes** (0.1% failed requests) |
| **Operator Downtime API Latency** | Proportion of `POST /api/v1/facilities/*/downtime-events` completing in `< 150ms` (server-side) | **95.0%** (`p95 < 150ms`) | 5.0% slow requests |
| **General API Availability** | Proportion of valid `/api/v1/*` requests returning `< 500` | **99.5%** | **3.6 hours** |
| **Readiness & DB Connectivity** | `/ready` returning `200 OK` | **99.95%** | **21.6 minutes** |

---

## 3. Error Budget Policy

- **Healthy Budget (> 25% remaining):** Normal feature velocity and scheduled maintenance deployments proceed.
- **Warning Burn (Multi-window burn rate > 6x):** Trigger Slack/Pager alert (`Page` if 1h burn > 14.4x and 5m burn > 14.4x). Freeze risky schema migrations until root cause is mitigated.
- **Exhausted Budget (0% remaining):** Feature freezes are enforced. Engineering capacity shifts 100% to reliability, query optimization, and chaos testing until budget recovers.

---

## 4. Alerting Rules

Implemented in `deploy/prometheus/alerts.yml`:
- `PlantOpsHighErrorRateFastBurn`: Triggers when 5m and 1h error rates exceed 14.4x burn rate (consumes 2% of 30d budget in 1h).
- `PlantOpsHighErrorRateSlowBurn`: Triggers when 30m and 6h error rates exceed 6x burn rate.
- `PlantOpsHighLatencyP95`: Triggers when `p95` HTTP request duration exceeds `250ms` for 5 minutes.
- `PlantOpsDBPoolSaturation`: Triggers when `pgxpool` utilization (`acquired / max`) exceeds `85%` for 3 minutes.
