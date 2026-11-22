# ADR 0001: Adoption of Modular Monolith Architecture

## Status
Accepted

## Context
PlantOps serves small to medium-sized manufacturing plants requiring reliable tracking of equipment downtime, maintenance work orders, shifts, and energy availability windows. Initial scale requirements are bounded by pilot factories (dozens of facilities, hundreds of assets).

Distributed architectures (microservices, event sourcing, service mesh) introduce significant operational overhead, eventual consistency complexities, distributed transaction costs, and deployment friction.

## Decision
We adopt a **Modular Monolith** style within a single deployable Go application. Domain boundaries are organized cleanly in packages (`internal/organization`, `internal/facility`, `internal/asset`, `internal/downtime`, `internal/workorder`, `internal/scheduling`, `internal/analytics`). PostgreSQL acts as the single transactional source of truth.

## Consequences
- **Positive**: Simplified deployment, atomic multi-entity ACID transactions, zero network latency between modules, single testable code repository.
- **Negative**: Requires strict discipline to prevent cyclic package dependencies and cross-module tight coupling.
