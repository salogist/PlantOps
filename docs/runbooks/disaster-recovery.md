# Disaster Recovery and Incident Response Runbook

## Incident Triage Checklist
1. **Identify Severity**:
   - P1 (Critical): Plant operators cannot report downtime or view operational status.
   - P2 (Major): Specific non-critical feature impaired (e.g. CSV exports slow).
   - P3 (Minor): Minor UI display anomaly or non-blocking report delay.

2. **Check Infrastructure Health**:
   - Verify liveness: `GET /health`
   - Verify database connectivity: `GET /ready`
   - Inspect structured JSON logs for error codes:
     ```bash
     docker logs plantops-api | grep '"level":"ERROR"'
     ```

3. **Check Connection Pool Saturation**:
   Query `/metrics` to view active connections and request latency percentiles.

4. **Database Failover**:
   If the primary PostgreSQL node becomes unresponsive, promote the hot standby replica and update `DATABASE_URL` in the environment configuration, then restart the API process.
