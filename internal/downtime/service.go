package downtime

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/plantops/plantops/db/generated"
	"github.com/plantops/plantops/internal/platform/audit"
	"github.com/plantops/plantops/internal/platform/database"
	"github.com/plantops/plantops/internal/platform/outbox"
)

var (
	ErrDuplicateOpenDowntime = errors.New("this asset already has an active open downtime event")
	ErrInvalidCategory       = errors.New("invalid downtime category")
	ErrInvalidTimeRange      = errors.New("downtime ended_at must be greater than or equal to started_at")
	ErrEventNotOpen          = errors.New("downtime event is not in open status")
	ErrEventNotFound         = errors.New("downtime event not found")
)

var ValidCategories = map[string]bool{
	"mechanical":        true,
	"electrical":        true,
	"power_outage":      true,
	"material_shortage": true,
	"process_issue":     true,
	"operator_reported": true,
	"other":             true,
}

type Service struct {
	db      *database.DB
	queries *generated.Queries
	audit   *audit.Recorder
}

func NewService(db *database.DB, q *generated.Queries, a *audit.Recorder) *Service {
	return &Service{db: db, queries: q, audit: a}
}

type ReportDowntimeParams struct {
	AssetID          *uuid.UUID `json:"asset_id"`
	ProductionLineID *uuid.UUID `json:"production_line_id"`
	Category         string     `json:"category"`
	Description      string     `json:"description"`
	StartedAt        time.Time  `json:"started_at"`
}

func (s *Service) ReportDowntime(ctx context.Context, orgID, facilityID uuid.UUID, p ReportDowntimeParams, reporterID uuid.UUID) (*generated.DowntimeEvent, error) {
	category := strings.ToLower(strings.TrimSpace(p.Category))
	if !ValidCategories[category] {
		return nil, ErrInvalidCategory
	}

	if p.AssetID == nil && p.ProductionLineID == nil {
		return nil, fmt.Errorf("either asset_id or production_line_id must be provided")
	}

	startedAt := p.StartedAt
	if startedAt.IsZero() {
		startedAt = time.Now()
	}

	var assetUUID pgtype.UUID
	if p.AssetID != nil {
		assetUUID = pgtype.UUID{Bytes: *p.AssetID, Valid: true}
		// Application-level pre-check
		openEvent, err := s.queries.GetOpenDowntimeForAsset(ctx, generated.GetOpenDowntimeForAssetParams{
			FacilityID: pgtype.UUID{Bytes: facilityID, Valid: true},
			AssetID:    assetUUID,
		})
		if err == nil && openEvent.ID.Valid {
			return nil, ErrDuplicateOpenDowntime
		}
	}

	var lineUUID pgtype.UUID
	if p.ProductionLineID != nil {
		lineUUID = pgtype.UUID{Bytes: *p.ProductionLineID, Valid: true}
	}

	var event generated.DowntimeEvent
	err := s.db.RunInTx(ctx, func(tx pgx.Tx) error {
		qtx := s.queries.WithTx(tx)
		created, err := qtx.CreateDowntimeEvent(ctx, generated.CreateDowntimeEventParams{
			OrganizationID:   pgtype.UUID{Bytes: orgID, Valid: true},
			FacilityID:       pgtype.UUID{Bytes: facilityID, Valid: true},
			AssetID:          assetUUID,
			ProductionLineID: lineUUID,
			Category:         category,
			Description:      strings.TrimSpace(p.Description),
			StartedAt:        pgtype.Timestamptz{Time: startedAt, Valid: true},
			EndedAt:          pgtype.Timestamptz{Valid: false},
			Status:           "open",
			ReportedByUserID: pgtype.UUID{Bytes: reporterID, Valid: true},
		})
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
				return ErrDuplicateOpenDowntime
			}
			return fmt.Errorf("creating downtime event: %w", err)
		}
		event = created

		eventID := uuid.UUID(event.ID.Bytes)
		if err := outbox.Emit(ctx, qtx, orgID, facilityID, "downtime_event", eventID, "downtime.reported", map[string]any{
			"event_id":    eventID.String(),
			"facility_id": facilityID.String(),
			"asset_id":    p.AssetID,
			"category":    category,
			"description": strings.TrimSpace(p.Description),
			"started_at":  startedAt.UTC().Format(time.RFC3339),
			"reported_by": reporterID.String(),
		}); err != nil {
			return err
		}

		return audit.NewRecorder(qtx).Record(ctx, orgID, &facilityID, &reporterID, "REPORT_DOWNTIME", "downtime_event", eventID, map[string]any{
			"category":   category,
			"started_at": startedAt,
		})
	})
	if err != nil {
		return nil, err
	}

	return &event, nil
}

func (s *Service) GetDowntimeEvent(ctx context.Context, facilityID, eventID uuid.UUID) (*generated.GetDowntimeEventByIDRow, error) {
	event, err := s.queries.GetDowntimeEventByID(ctx, generated.GetDowntimeEventByIDParams{
		ID:         pgtype.UUID{Bytes: eventID, Valid: true},
		FacilityID: pgtype.UUID{Bytes: facilityID, Valid: true},
	})
	if err != nil {
		return nil, ErrEventNotFound
	}
	return &event, nil
}

type ListDowntimeFilter struct {
	AssetID          *uuid.UUID
	ProductionLineID *uuid.UUID
	Status           *string
	Category         *string
	From             *time.Time
	To               *time.Time
	Limit            int
	Offset           int
}

func (s *Service) ListDowntimeEvents(ctx context.Context, facilityID uuid.UUID, f ListDowntimeFilter) ([]generated.ListDowntimeEventsRow, int64, error) {
	var assetUUID pgtype.UUID
	if f.AssetID != nil {
		assetUUID = pgtype.UUID{Bytes: *f.AssetID, Valid: true}
	}
	var lineUUID pgtype.UUID
	if f.ProductionLineID != nil {
		lineUUID = pgtype.UUID{Bytes: *f.ProductionLineID, Valid: true}
	}
	var statusVal string
	if f.Status != nil {
		statusVal = *f.Status
	}
	var catVal string
	if f.Category != nil {
		catVal = *f.Category
	}
	var fromVal pgtype.Timestamptz
	if f.From != nil {
		fromVal = pgtype.Timestamptz{Time: *f.From, Valid: true}
	}
	var toVal pgtype.Timestamptz
	if f.To != nil {
		toVal = pgtype.Timestamptz{Time: *f.To, Valid: true}
	}

	items, err := s.queries.ListDowntimeEvents(ctx, generated.ListDowntimeEventsParams{
		FacilityID: pgtype.UUID{Bytes: facilityID, Valid: true},
		Column2:    assetUUID,
		Column3:    lineUUID,
		Column4:    statusVal,
		Column5:    catVal,
		Column6:    fromVal,
		Column7:    toVal,
		Limit:      int32(f.Limit),
		Offset:     int32(f.Offset),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("listing downtime events: %w", err)
	}

	count, err := s.queries.CountDowntimeEvents(ctx, generated.CountDowntimeEventsParams{
		FacilityID: pgtype.UUID{Bytes: facilityID, Valid: true},
		Column2:    assetUUID,
		Column3:    lineUUID,
		Column4:    statusVal,
		Column5:    catVal,
		Column6:    fromVal,
		Column7:    toVal,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("counting downtime events: %w", err)
	}

	return items, count, nil
}

func (s *Service) ResolveDowntime(ctx context.Context, orgID, facilityID, eventID uuid.UUID, endedAt time.Time, resolverID uuid.UUID) (*generated.DowntimeEvent, error) {
	event, err := s.queries.GetDowntimeEventByID(ctx, generated.GetDowntimeEventByIDParams{
		ID:         pgtype.UUID{Bytes: eventID, Valid: true},
		FacilityID: pgtype.UUID{Bytes: facilityID, Valid: true},
	})
	if err != nil {
		return nil, ErrEventNotFound
	}
	if event.Status != "open" {
		return nil, ErrEventNotOpen
	}

	if endedAt.IsZero() {
		endedAt = time.Now()
	}

	if endedAt.Before(event.StartedAt.Time) {
		return nil, ErrInvalidTimeRange
	}

	var resolved generated.DowntimeEvent
	err = s.db.RunInTx(ctx, func(tx pgx.Tx) error {
		qtx := s.queries.WithTx(tx)
		res, err := qtx.ResolveDowntimeEvent(ctx, generated.ResolveDowntimeEventParams{
			ID:               pgtype.UUID{Bytes: eventID, Valid: true},
			FacilityID:       pgtype.UUID{Bytes: facilityID, Valid: true},
			EndedAt:          pgtype.Timestamptz{Time: endedAt, Valid: true},
			ResolvedByUserID: pgtype.UUID{Bytes: resolverID, Valid: true},
		})
		if err != nil {
			return fmt.Errorf("resolving downtime event: %w", err)
		}
		resolved = res

		if err := outbox.Emit(ctx, qtx, orgID, facilityID, "downtime_event", eventID, "downtime.resolved", map[string]any{
			"event_id":         eventID.String(),
			"facility_id":      facilityID.String(),
			"ended_at":         endedAt.UTC().Format(time.RFC3339),
			"duration_minutes": endedAt.Sub(event.StartedAt.Time).Minutes(),
			"resolved_by":      resolverID.String(),
		}); err != nil {
			return err
		}

		return audit.NewRecorder(qtx).Record(ctx, orgID, &facilityID, &resolverID, "RESOLVE_DOWNTIME", "downtime_event", eventID, map[string]any{
			"ended_at":         endedAt,
			"duration_minutes": endedAt.Sub(event.StartedAt.Time).Minutes(),
		})
	})
	if err != nil {
		return nil, err
	}

	return &resolved, nil
}

func (s *Service) CancelDowntime(ctx context.Context, orgID, facilityID, eventID uuid.UUID, actorID uuid.UUID) (*generated.DowntimeEvent, error) {
	cancelled, err := s.queries.CancelDowntimeEvent(ctx, generated.CancelDowntimeEventParams{
		ID:         pgtype.UUID{Bytes: eventID, Valid: true},
		FacilityID: pgtype.UUID{Bytes: facilityID, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("cancelling downtime event: %w", err)
	}

	_ = s.audit.Record(ctx, orgID, &facilityID, &actorID, "CANCEL_DOWNTIME", "downtime_event", eventID, map[string]string{
		"status": "cancelled",
	})

	return &cancelled, nil
}
