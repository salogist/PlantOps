# Blameless Postmortem Template

**Incident Title:** `<Short descriptive title>`  
**Date:** `YYYY-MM-DD`  
**Severity:** `SEV-1 / SEV-2 / SEV-3`  
**Incident Commander:** `<Name>`  
**Status:** `Draft | Reviewed | Closed`

---

## 1. Executive Summary
- **Impact:** `<What user journeys were degraded? Duration? Percentage of requests affected?>`
- **Error Budget Consumed:** `<e.g. 12% of 30-day Availability Error Budget>`
- **Root Cause:** `<1-2 sentence technical summary>`

---

## 2. Timeline (UTC)
| Time (UTC) | Event / Action |
| :--- | :--- |
| `HH:MM` | Alert `PlantOpsHighErrorRateFastBurn` fired in Prometheus |
| `HH:MM` | On-call acknowledged and inspected Tempo traces (`trace_id=...`) |
| `HH:MM` | Mitigation applied (`<e.g. rolled back deploy / scaled pool>`) |
| `HH:MM` | SLO recovery confirmed |

---

## 3. Root Cause Analysis (5 Whys)
1. Why did the symptom occur?
2. Why did the underlying component fail?
3. Why wasn't it caught earlier?
4. ...

---

## 4. What Went Well / What Needs Improvement
- **Went Well:** ...
- **Needs Improvement:** ...

---

## 5. Action Items (Tracked in GitHub Issues)
| Action | Owner | Type | Priority | Status |
| :--- | :--- | :--- | :--- | :--- |
| `<e.g. Add regression test / tune alert>` | `@owner` | `Prevent / Detect / Mitigate` | `P0 / P1` | `Open` |
