# PlantOps Operational KPI Dictionary

This document details formulas, inclusion rules, time zone handling, and limitations for operational reporting.

## 1. Total Downtime Duration
- **Definition**: The accumulated operational downtime minutes in a facility over a queried date range.
- **Formula**:
  $$\text{Total Minutes} = \sum_{e \in \text{Resolved}} \frac{\text{ended\_at}_e - \text{started\_at}_e}{60} + \sum_{o \in \text{Open}} \frac{\text{current\_time} - \text{started\_at}_o}{60}$$
- **Inclusion Rules**: All downtime events where `status != 'cancelled'`. Open events are dynamically calculated up to current time and explicitly indicated as ongoing.
- **Limitations**: Does not assume automatic production schedule awareness. Reflects machine interruption duration, not lost units of product.

## 2. MTTR (Mean Time to Repair)
- **Definition**: The average time taken to resolve an equipment interruption.
- **Formula**:
  $$\text{MTTR} = \frac{\sum_{e \in \text{Resolved}} (\text{ended\_at}_e - \text{started\_at}_e)}{N_{\text{Resolved}}}$$
- **Inclusion Rules**: Calculated strictly over resolved downtime events where `ended_at` is present. Ongoing (open) and cancelled events are excluded to prevent skew.
- **Limitations**: Does not differentiate between technician wrench time and waiting/logistical delay time in MVP.

## 3. Work Order Completion Time
- **Definition**: Elapsed duration between when work order status changed to `in_progress` (`started_at`) and when it was completed (`completed_at`).
- **Formula**:
  $$\text{Avg Duration} = \frac{\sum_{w \in \text{Completed}} (\text{completed\_at}_w - \text{started\_at}_w)}{N_{\text{Completed}}}$$

## 4. Estimated Downtime Cost
- **Definition**: Financial estimate of downtime based on customer-configured hourly downtime rates.
- **Formula**:
  $$\text{Cost} = \sum (\text{Downtime Hours} \times \text{Hourly Rate})$$
- **Rules**:
  - Rates are persisted using PostgreSQL `NUMERIC(15,2)` decimal types.
  - Carries explicit `currency_code` (e.g. `IRR`).
  - Estimates are labeled as advisory estimates, never as official financial accounting figures.
