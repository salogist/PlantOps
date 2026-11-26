-- +goose Up
-- +goose StatementBegin
CREATE TABLE outbox_events (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    facility_id     uuid NOT NULL REFERENCES facilities(id) ON DELETE CASCADE,
    aggregate_type  varchar(64) NOT NULL,
    aggregate_id    uuid NOT NULL,
    event_type      varchar(100) NOT NULL,
    payload         jsonb NOT NULL,
    status          varchar(24) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'processing', 'completed', 'dead_letter')),
    attempts        integer NOT NULL DEFAULT 0,
    max_attempts    integer NOT NULL DEFAULT 5,
    next_attempt_at timestamptz NOT NULL DEFAULT now(),
    last_error      text NOT NULL DEFAULT '',
    created_at      timestamptz NOT NULL DEFAULT now(),
    processed_at    timestamptz
);

CREATE INDEX idx_outbox_pending_poll
    ON outbox_events (next_attempt_at, created_at)
    WHERE status = 'pending';

CREATE INDEX idx_outbox_org_status
    ON outbox_events (organization_id, status, created_at DESC);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS outbox_events;
-- +goose StatementEnd
