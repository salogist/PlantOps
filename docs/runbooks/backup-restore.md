# Backup and Restore Runbook

## Database Backup Strategy
PostgreSQL backups should be executed daily via automated `pg_dump` jobs with retention configured for 30 days.

### Automated Backup Command
```bash
pg_dump -Fc --no-acl --no-owner -h <DB_HOST> -U <DB_USER> <DB_NAME> > backup_plantops_$(date +%Y%m%d_%H%M%S).dump
```

## Restore Drill Procedure
To verify backup integrity in a clean staging environment:

1. Create a clean test database:
   ```bash
   createdb plantops_restore_test
   ```

2. Restore database from dump:
   ```bash
   pg_restore -d plantops_restore_test backup_plantops_<TIMESTAMP>.dump
   ```

3. Run Goose status verification:
   ```bash
   DATABASE_URL="postgres://localhost:5432/plantops_restore_test?sslmode=disable" ./bin/migrate status
   ```

4. Verify business record integrity:
   ```bash
   psql -d plantops_restore_test -c "SELECT COUNT(*) FROM organizations; SELECT COUNT(*) FROM downtime_events;"
   ```
