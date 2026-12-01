# PlantOps k6 Load & SLO Verification Suite

## Running Locally
Ensure the API and PostgreSQL are running (`make run` or `docker compose up -d`), then execute:

```bash
k6 run tests/load/downtime_slo.js
```

Or using Docker (no local k6 install required):
```bash
docker run --rm -i --network=host grafana/k6 run - < tests/load/downtime_slo.js
```

## SLO Thresholds Asserted
- `http_req_failed`: `< 0.1%` (99.9% availability SLO)
- `downtime_report`: `p95 < 150ms`, `p99 < 400ms`
- `analytics_summary`: `p95 < 300ms`
