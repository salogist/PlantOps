# PlantOps Domain Glossary

This document pins down domain vocabulary and ubiquitous language for PlantOps.

| Term | Definition | Key Invariants |
|---|---|---|
| **Organization** | The top-level tenant boundary representing a customer company. | All resources are owned directly or transitively by an organization. |
| **Facility** | A physical manufacturing plant or workshop within an organization. | Has an IANA time zone (e.g. `Asia/Tehran`). Contains production lines and assets. |
| **Production Line** | A logical production area or line grouping inside a facility. | Scoped strictly to one facility. |
| **Asset** | A maintainable machine, tool, or physical equipment unit. | Must have an `asset_code` unique within its facility. Belongs to exactly one facility. Soft-retired rather than deleted. |
| **Downtime Event** | A recorded operational interruption where an asset or line is stopped. | An asset may have **at most one open downtime event** at a time. Started time must be $\le$ ended time. Open events have no ended time. |
| **Work Order** | A controlled maintenance task generated manually, from downtime, or via preventive schedule. | Status transitions strictly follow allowed matrix (`open` $\rightarrow$ `in_progress` $\rightarrow$ `completed`). Completing requires non-empty resolution summary and timestamp. |
| **Maintenance Schedule** | A recurring preventive maintenance rule for an asset (e.g. every 30 days). | Calculates `next_due_at` deterministically with time zone awareness. |
| **Facility Shift** | A recurring operating shift defined by local times (e.g. Morning 08:00–16:00, Night 22:00–06:00). | Supports cross-midnight shifts. |
| **Energy Availability Window** | A planned or observed window of electrical power status (e.g. `planned_outage`, `limited_supply`). | Manually entered or externally provided. Used by calendar to generate advisory conflict warnings for scheduled work. |
| **Audit Log** | An append-only audit trail recording actor, organization, facility, action, entity, and timestamp. | Cannot be mutated or destroyed through API. |
