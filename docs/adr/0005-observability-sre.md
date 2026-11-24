# ADR-0005: OpenTelemetry Instrumentation & SRE Observability Stack

- **Status:** Accepted
- **Date:** 2026-11-24
- **Phase:** 3 — Full-Stack Observability & SRE Foundations

## Context
PlantOps currently exposes basic Prometheus counters and structured JSON logs (`log/slog`) with `request_id`. As we prepare for horizontal scaling, asynchronous workers, and multi-tenant production operations, we need:
1. End-to-end distributed tracing across HTTP handlers, domain services, and PostgreSQL queries.
2. Correlation of `trace_id` and `span_id` inside structured logs so engineers can jump from a failing log line directly to a trace.
3. Standardized RED (Rate, Errors, Duration) and USE (Utilization, Saturation, Errors) metrics to evaluate SLIs/SLOs and trigger multi-window burn-rate alerts.

## Decision
1. **Tracing Standard:** Adopt **OpenTelemetry (OTel)** SDK (`go.opentelemetry.io/otel`) with W3C `TraceContext` propagation and OTLP HTTP/gRPC export (`OTEL_EXPORTER_OTLP_ENDPOINT`), defaulting to a no-op/non-blocking exporter when no collector endpoint is configured so local dev and tests incur zero overhead.
2. **Database & HTTP Instrumentation:**
   - Instrument incoming HTTP requests via dedicated Chi tracing middleware (`otel` span per route template) and inject `trace_id` + `span_id` into `slog` request logs.
   - Expose `pgxpool` connection pool saturation metrics (acquired, idle, total, max conns) to Prometheus.
3. **Observability Stack (Docker Compose `observability` profile):**
   - **Prometheus** for metrics scraping (`/metrics`) and multi-burn-rate alert evaluation (`deploy/prometheus/alerts.yml`).
   - **Grafana Tempo** (or OTLP-compatible backend) for trace ingestion.
   - **Grafana** with pre-provisioned datasources and an SRE Golden Signals dashboard (`deploy/grafana/dashboards/plantops-sre.json`).

## Consequences
- **Positive:** Vendor-neutral instrumentation; zero code changes needed when moving from local Tempo to managed Datadog/Honeycomb/Cloud Trace; fast root-cause isolation via trace-log correlation.
- **Negative:** Slight binary size and memory increase (~5–10 MB); requires keeping Prometheus metric cardinality bounded (always label by route pattern, never raw UUIDs).
