package outbox

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/plantops/plantops/db/generated"
)

// Emit persists a domain event inside the caller's Queries (which may be tx-bound via WithTx).
func Emit(
	ctx context.Context,
	q *generated.Queries,
	orgID, facilityID uuid.UUID,
	aggregateType string,
	aggregateID uuid.UUID,
	eventType string,
	payload any,
) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal outbox payload: %w", err)
	}

	_, err = q.CreateOutboxEvent(ctx, generated.CreateOutboxEventParams{
		OrganizationID: pgtype.UUID{Bytes: orgID, Valid: true},
		FacilityID:     pgtype.UUID{Bytes: facilityID, Valid: true},
		AggregateType:  aggregateType,
		AggregateID:    pgtype.UUID{Bytes: aggregateID, Valid: true},
		EventType:      eventType,
		Payload:        raw,
		MaxAttempts:    5,
	})
	if err != nil {
		return fmt.Errorf("insert outbox event: %w", err)
	}
	return nil
}
