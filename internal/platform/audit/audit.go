package audit

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/plantops/plantops/db/generated"
)

type Recorder struct {
	queries generated.Querier
}

func NewRecorder(q generated.Querier) *Recorder {
	return &Recorder{queries: q}
}

func (r *Recorder) Record(
	ctx context.Context,
	orgID uuid.UUID,
	facilityID *uuid.UUID,
	actorUserID *uuid.UUID,
	action, entityType string,
	entityID uuid.UUID,
	metadata any,
) error {
	var metaBytes []byte
	if metadata != nil {
		var err error
		metaBytes, err = json.Marshal(metadata)
		if err != nil {
			metaBytes = []byte("{}")
		}
	} else {
		metaBytes = []byte("{}")
	}

	var facUUID pgtype.UUID
	if facilityID != nil {
		facUUID = pgtype.UUID{Bytes: *facilityID, Valid: true}
	}

	var actorUUID pgtype.UUID
	if actorUserID != nil {
		actorUUID = pgtype.UUID{Bytes: *actorUserID, Valid: true}
	}

	_, err := r.queries.CreateAuditLog(ctx, generated.CreateAuditLogParams{
		OrganizationID: pgtype.UUID{Bytes: orgID, Valid: true},
		FacilityID:     facUUID,
		ActorUserID:    actorUUID,
		Action:         action,
		EntityType:     entityType,
		EntityID:       pgtype.UUID{Bytes: entityID, Valid: true},
		Metadata:       metaBytes,
	})
	if err != nil {
		return fmt.Errorf("recording audit log: %w", err)
	}

	return nil
}
