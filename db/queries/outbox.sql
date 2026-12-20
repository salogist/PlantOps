-- name: CreateOutboxEvent :one
INSERT INTO outbox_events (
    organization_id,
    facility_id,
    aggregate_type,
    aggregate_id,
    event_type,
    payload,
    max_attempts
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
)
RETURNING *;

-- name: ClaimPendingOutboxEvents :many
WITH cte AS (
    SELECT id
    FROM outbox_events
    WHERE (status = 'pending' AND next_attempt_at <= now())
       OR (status = 'processing' AND next_attempt_at <= now())
    ORDER BY next_attempt_at ASC, created_at ASC
    LIMIT $1
    FOR UPDATE SKIP LOCKED
)
UPDATE outbox_events e
SET status = 'processing',
    next_attempt_at = now() + interval '5 minutes'
FROM cte
WHERE e.id = cte.id
RETURNING e.*;

-- name: MarkOutboxEventCompleted :exec
UPDATE outbox_events
SET status = 'completed',
    processed_at = now(),
    last_error = ''
WHERE id = $1;

-- name: MarkOutboxEventRetry :exec
UPDATE outbox_events
SET status = CASE WHEN attempts + 1 >= max_attempts THEN 'dead_letter' ELSE 'pending' END,
    attempts = attempts + 1,
    next_attempt_at = $2,
    last_error = $3,
    processed_at = CASE WHEN attempts + 1 >= max_attempts THEN now() ELSE NULL END
WHERE id = $1;

-- name: ListOutboxEventsByOrg :many
SELECT *
FROM outbox_events
WHERE organization_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;
