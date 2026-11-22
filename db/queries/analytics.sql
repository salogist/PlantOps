-- name: GetDowntimeSummary :one
SELECT 
    COUNT(*)::bigint as total_events,
    COUNT(CASE WHEN status = 'open' THEN 1 END)::bigint as open_events,
    COUNT(CASE WHEN status = 'resolved' THEN 1 END)::bigint as resolved_events,
    COALESCE(SUM(
        CASE 
            WHEN status = 'resolved' AND ended_at IS NOT NULL THEN 
                EXTRACT(EPOCH FROM (ended_at - started_at)) / 60.0
            WHEN status = 'open' THEN 
                EXTRACT(EPOCH FROM (NOW() - started_at)) / 60.0
            ELSE 0.0 
        END
    ), 0.0)::float8 as total_downtime_minutes,
    COALESCE(AVG(
        CASE 
            WHEN status = 'resolved' AND ended_at IS NOT NULL THEN 
                EXTRACT(EPOCH FROM (ended_at - started_at)) / 60.0
            ELSE NULL 
        END
    ), 0.0)::float8 as mttr_minutes
FROM downtime_events
WHERE facility_id = $1
  AND status != 'cancelled'
  AND ($2::timestamptz IS NULL OR started_at >= $2)
  AND ($3::timestamptz IS NULL OR started_at <= $3);

-- name: GetDowntimeByCategory :many
SELECT 
    category,
    COUNT(*)::bigint as event_count,
    COALESCE(SUM(
        CASE 
            WHEN status = 'resolved' AND ended_at IS NOT NULL THEN 
                EXTRACT(EPOCH FROM (ended_at - started_at)) / 60.0
            WHEN status = 'open' THEN 
                EXTRACT(EPOCH FROM (NOW() - started_at)) / 60.0
            ELSE 0.0 
        END
    ), 0.0)::float8 as total_minutes
FROM downtime_events
WHERE facility_id = $1
  AND status != 'cancelled'
  AND ($2::timestamptz IS NULL OR started_at >= $2)
  AND ($3::timestamptz IS NULL OR started_at <= $3)
GROUP BY category
ORDER BY total_minutes DESC;

-- name: GetTopDowntimeAssets :many
SELECT 
    d.asset_id,
    COALESCE(a.name, 'Unknown')::varchar as asset_name,
    COALESCE(a.asset_code, '')::varchar as asset_code,
    COUNT(*)::bigint as event_count,
    COALESCE(SUM(
        CASE 
            WHEN d.status = 'resolved' AND d.ended_at IS NOT NULL THEN 
                EXTRACT(EPOCH FROM (d.ended_at - d.started_at)) / 60.0
            WHEN d.status = 'open' THEN 
                EXTRACT(EPOCH FROM (NOW() - d.started_at)) / 60.0
            ELSE 0.0 
        END
    ), 0.0)::float8 as total_minutes
FROM downtime_events d
LEFT JOIN assets a ON d.asset_id = a.id
WHERE d.facility_id = $1
  AND d.status != 'cancelled'
  AND d.asset_id IS NOT NULL
  AND ($2::timestamptz IS NULL OR d.started_at >= $2)
  AND ($3::timestamptz IS NULL OR d.started_at <= $3)
GROUP BY d.asset_id, a.name, a.asset_code
ORDER BY total_minutes DESC
LIMIT $4;

-- name: GetWorkOrderMetrics :one
SELECT 
    COUNT(*)::bigint as total_work_orders,
    COUNT(CASE WHEN status = 'open' THEN 1 END)::bigint as open_count,
    COUNT(CASE WHEN status = 'in_progress' THEN 1 END)::bigint as in_progress_count,
    COUNT(CASE WHEN status = 'on_hold' THEN 1 END)::bigint as on_hold_count,
    COUNT(CASE WHEN status = 'completed' THEN 1 END)::bigint as completed_count,
    COUNT(CASE WHEN status = 'cancelled' THEN 1 END)::bigint as cancelled_count,
    COUNT(CASE WHEN due_at IS NOT NULL AND due_at < NOW() AND status NOT IN ('completed', 'cancelled') THEN 1 END)::bigint as overdue_count,
    COALESCE(AVG(
        CASE 
            WHEN status = 'completed' AND completed_at IS NOT NULL AND started_at IS NOT NULL THEN
                EXTRACT(EPOCH FROM (completed_at - started_at)) / 60.0
            ELSE NULL
        END
    ), 0.0)::float8 as avg_completion_minutes
FROM work_orders
WHERE facility_id = $1
  AND ($2::timestamptz IS NULL OR created_at >= $2)
  AND ($3::timestamptz IS NULL OR created_at <= $3);
