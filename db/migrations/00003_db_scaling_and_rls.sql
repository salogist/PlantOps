-- +goose Up
-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS idx_downtime_facility_cursor
    ON downtime_events (facility_id, started_at DESC, id DESC);

CREATE INDEX IF NOT EXISTS idx_audit_org_cursor
    ON audit_logs (organization_id, occurred_at DESC, id DESC);

-- Row-Level Security (RLS) defense-in-depth for multi-tenant tables.
-- When app.current_org_id is set via RunInOrgTx, PostgreSQL strictly restricts rows to that org.
ALTER TABLE assets ENABLE ROW LEVEL SECURITY;
CREATE POLICY assets_org_isolation ON assets
    USING (
        NULLIF(current_setting('app.current_org_id', true), '') IS NULL
        OR organization_id = NULLIF(current_setting('app.current_org_id', true), '')::uuid
    );

ALTER TABLE downtime_events ENABLE ROW LEVEL SECURITY;
CREATE POLICY downtime_org_isolation ON downtime_events
    USING (
        NULLIF(current_setting('app.current_org_id', true), '') IS NULL
        OR organization_id = NULLIF(current_setting('app.current_org_id', true), '')::uuid
    );

ALTER TABLE work_orders ENABLE ROW LEVEL SECURITY;
CREATE POLICY work_orders_org_isolation ON work_orders
    USING (
        NULLIF(current_setting('app.current_org_id', true), '') IS NULL
        OR organization_id = NULLIF(current_setting('app.current_org_id', true), '')::uuid
    );

ALTER TABLE audit_logs ENABLE ROW LEVEL SECURITY;
CREATE POLICY audit_logs_org_isolation ON audit_logs
    USING (
        NULLIF(current_setting('app.current_org_id', true), '') IS NULL
        OR organization_id = NULLIF(current_setting('app.current_org_id', true), '')::uuid
    );
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP POLICY IF EXISTS audit_logs_org_isolation ON audit_logs;
ALTER TABLE audit_logs DISABLE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS work_orders_org_isolation ON work_orders;
ALTER TABLE work_orders DISABLE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS downtime_org_isolation ON downtime_events;
ALTER TABLE downtime_events DISABLE ROW LEVEL SECURITY;

DROP POLICY IF EXISTS assets_org_isolation ON assets;
ALTER TABLE assets DISABLE ROW LEVEL SECURITY;

DROP INDEX IF EXISTS idx_audit_org_cursor;
DROP INDEX IF EXISTS idx_downtime_facility_cursor;
-- +goose StatementEnd
