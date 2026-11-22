# Deployment Runbook

## Overview
PlantOps is deployed as a single stateless container running a compiled Go binary connected to PostgreSQL 15+.

## Prerequisites
- Docker & Docker Compose or container runtime
- PostgreSQL 15 database instance
- Validated environment variables

## Deployment Steps
1. **Prepare Environment Variables**:
   Ensure `DATABASE_URL`, `ENV=production`, `PORT=8080`, and `SESSION_COOKIE_SECURE=true` are configured in your secret manager.

2. **Execute Database Migrations**:
   Run migrations as a distinct release step before launching the updated application container:
   ```bash
   ./bin/migrate up
   ```

3. **Deploy Application Container**:
   ```bash
   docker build -t plantops:latest .
   docker run -d --name plantops-api -p 8080:8080 --env-file /etc/plantops.env plantops:latest
   ```

4. **Verify Health & Readiness**:
   ```bash
   curl -f http://localhost:8080/health
   curl -f http://localhost:8080/ready
   ```

## Rollback Procedure
1. If the new application version fails readiness checks, revert container image to the previous stable release tag.
2. If migrations need rollback and are backward-compatible:
   ```bash
   ./bin/migrate down
   ```
