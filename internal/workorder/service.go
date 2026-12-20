package workorder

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
	ErrInvalidStatusTransition    = errors.New("invalid work order status transition")
	ErrCompletionSummaryRequired  = errors.New("resolution summary and completed_at are required to complete a work order")
	ErrDuplicateDowntimeWorkOrder = errors.New("an active work order is already linked to this downtime event")
	ErrWorkOrderNotFound          = errors.New("work order not found")
	ErrInvalidPriority            = errors.New("invalid priority (low, normal, high, critical)")
)

type Service struct {
	db      *database.DB
	queries *generated.Queries
	audit   *audit.Recorder
}

func NewService(db *database.DB, q *generated.Queries, a *audit.Recorder) *Service {
	return &Service{db: db, queries: q, audit: a}
}

type CreateWorkOrderParams struct {
	AssetID          *uuid.UUID `json:"asset_id"`
	DowntimeEventID  *uuid.UUID `json:"downtime_event_id"`
	Title            string     `json:"title"`
	Description      string     `json:"description"`
	Priority         string     `json:"priority"`
	AssignedToUserID *uuid.UUID `json:"assigned_to_user_id"`
	DueAt            *time.Time `json:"due_at"`
}

func (s *Service) CreateWorkOrder(ctx context.Context, orgID, facilityID uuid.UUID, p CreateWorkOrderParams, creatorID uuid.UUID) (*generated.WorkOrder, error) {
	title := strings.TrimSpace(p.Title)
	if title == "" {
		return nil, fmt.Errorf("work order title is required")
	}

	priority := strings.ToLower(strings.TrimSpace(p.Priority))
	if priority == "" {
		priority = "normal"
	}
	if priority != "low" && priority != "normal" && priority != "high" && priority != "critical" {
		return nil, ErrInvalidPriority
	}

	var assetUUID pgtype.UUID
	if p.AssetID != nil {
		assetUUID = pgtype.UUID{Bytes: *p.AssetID, Valid: true}
	}

	var dtUUID pgtype.UUID
	if p.DowntimeEventID != nil {
		dtUUID = pgtype.UUID{Bytes: *p.DowntimeEventID, Valid: true}
		// Application-level pre-check for existing active work order
		existing, err := s.queries.GetWorkOrderByDowntimeID(ctx, dtUUID)
		if err == nil && existing.ID.Valid {
			return nil, ErrDuplicateDowntimeWorkOrder
		}
	}

	var assignedUUID pgtype.UUID
	if p.AssignedToUserID != nil {
		assignedUUID = pgtype.UUID{Bytes: *p.AssignedToUserID, Valid: true}
	}

	var dueAtVal pgtype.Timestamptz
	if p.DueAt != nil {
		dueAtVal = pgtype.Timestamptz{Time: *p.DueAt, Valid: true}
	}

	wo, err := s.queries.CreateWorkOrder(ctx, generated.CreateWorkOrderParams{
		OrganizationID:    pgtype.UUID{Bytes: orgID, Valid: true},
		FacilityID:        pgtype.UUID{Bytes: facilityID, Valid: true},
		AssetID:           assetUUID,
		DowntimeEventID:   dtUUID,
		Title:             title,
		Description:       strings.TrimSpace(p.Description),
		Priority:          priority,
		Status:            "open",
		AssignedToUserID:  assignedUUID,
		DueAt:             dueAtVal,
		StartedAt:         pgtype.Timestamptz{Valid: false},
		CompletedAt:       pgtype.Timestamptz{Valid: false},
		ResolutionSummary: "",
		CreatedByUserID:   pgtype.UUID{Bytes: creatorID, Valid: true},
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrDuplicateDowntimeWorkOrder
		}
		return nil, fmt.Errorf("creating work order: %w", err)
	}

	woID := uuid.UUID(wo.ID.Bytes)
	_ = s.audit.Record(ctx, orgID, &facilityID, &creatorID, "CREATE", "work_order", woID, map[string]string{
		"title":    title,
		"priority": priority,
	})

	return &wo, nil
}

func (s *Service) GetWorkOrder(ctx context.Context, facilityID, workOrderID uuid.UUID) (*generated.GetWorkOrderByIDRow, error) {
	wo, err := s.queries.GetWorkOrderByID(ctx, generated.GetWorkOrderByIDParams{
		ID:         pgtype.UUID{Bytes: workOrderID, Valid: true},
		FacilityID: pgtype.UUID{Bytes: facilityID, Valid: true},
	})
	if err != nil {
		return nil, ErrWorkOrderNotFound
	}
	return &wo, nil
}

type ListWorkOrdersFilter struct {
	AssetID    *uuid.UUID
	Status     *string
	Priority   *string
	AssignedTo *uuid.UUID
	Limit      int
	Offset     int
}

func (s *Service) ListWorkOrders(ctx context.Context, facilityID uuid.UUID, f ListWorkOrdersFilter) ([]generated.ListWorkOrdersRow, int64, error) {
	var assetUUID pgtype.UUID
	if f.AssetID != nil {
		assetUUID = pgtype.UUID{Bytes: *f.AssetID, Valid: true}
	}
	var assignedUUID pgtype.UUID
	if f.AssignedTo != nil {
		assignedUUID = pgtype.UUID{Bytes: *f.AssignedTo, Valid: true}
	}
	var statusVal string
	if f.Status != nil {
		statusVal = *f.Status
	}
	var priorityVal string
	if f.Priority != nil {
		priorityVal = *f.Priority
	}

	items, err := s.queries.ListWorkOrders(ctx, generated.ListWorkOrdersParams{
		FacilityID: pgtype.UUID{Bytes: facilityID, Valid: true},
		Column2:    assetUUID,
		Column3:    statusVal,
		Column4:    priorityVal,
		Column5:    assignedUUID,
		Limit:      int32(f.Limit),
		Offset:     int32(f.Offset),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("listing work orders: %w", err)
	}

	count, err := s.queries.CountWorkOrders(ctx, generated.CountWorkOrdersParams{
		FacilityID: pgtype.UUID{Bytes: facilityID, Valid: true},
		Column2:    assetUUID,
		Column3:    statusVal,
		Column4:    priorityVal,
		Column5:    assignedUUID,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("counting work orders: %w", err)
	}

	return items, count, nil
}

func (s *Service) UpdateStatus(ctx context.Context, orgID, facilityID, workOrderID uuid.UUID, targetStatus string, actorID uuid.UUID) (*generated.WorkOrder, error) {
	wo, err := s.queries.GetWorkOrderByID(ctx, generated.GetWorkOrderByIDParams{
		ID:         pgtype.UUID{Bytes: workOrderID, Valid: true},
		FacilityID: pgtype.UUID{Bytes: facilityID, Valid: true},
	})
	if err != nil {
		return nil, ErrWorkOrderNotFound
	}

	if !IsValidStatusTransition(wo.Status, targetStatus) {
		return nil, fmt.Errorf("%w: cannot transition from %s to %s", ErrInvalidStatusTransition, wo.Status, targetStatus)
	}

	updated, err := s.queries.UpdateWorkOrderStatus(ctx, generated.UpdateWorkOrderStatusParams{
		ID:         pgtype.UUID{Bytes: workOrderID, Valid: true},
		FacilityID: pgtype.UUID{Bytes: facilityID, Valid: true},
		Status:     targetStatus,
	})
	if err != nil {
		return nil, fmt.Errorf("updating work order status: %w", err)
	}

	_ = s.audit.Record(ctx, orgID, &facilityID, &actorID, "UPDATE_STATUS", "work_order", workOrderID, map[string]string{
		"from": wo.Status,
		"to":   targetStatus,
	})

	return &updated, nil
}

func (s *Service) AssignWorkOrder(ctx context.Context, orgID, facilityID, workOrderID uuid.UUID, technicianID uuid.UUID, actorID uuid.UUID) (*generated.WorkOrder, error) {
	wo, err := s.queries.GetWorkOrderByID(ctx, generated.GetWorkOrderByIDParams{
		ID:         pgtype.UUID{Bytes: workOrderID, Valid: true},
		FacilityID: pgtype.UUID{Bytes: facilityID, Valid: true},
	})
	if err != nil {
		return nil, ErrWorkOrderNotFound
	}
	if wo.Status == "completed" || wo.Status == "cancelled" {
		return nil, fmt.Errorf("%w: cannot assign work order with status %s", ErrInvalidStatusTransition, wo.Status)
	}

	member, err := s.queries.GetMembershipByUserAndOrg(ctx, generated.GetMembershipByUserAndOrgParams{
		OrganizationID: pgtype.UUID{Bytes: orgID, Valid: true},
		UserID:         pgtype.UUID{Bytes: technicianID, Valid: true},
	})
	if err != nil || member.Status != "active" {
		return nil, fmt.Errorf("technician is not an active member of this organization")
	}

	updated, err := s.queries.AssignWorkOrder(ctx, generated.AssignWorkOrderParams{
		ID:               pgtype.UUID{Bytes: workOrderID, Valid: true},
		FacilityID:       pgtype.UUID{Bytes: facilityID, Valid: true},
		AssignedToUserID: pgtype.UUID{Bytes: technicianID, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("assigning work order: %w", err)
	}

	_ = s.audit.Record(ctx, orgID, &facilityID, &actorID, "ASSIGN", "work_order", workOrderID, map[string]string{
		"assigned_to": technicianID.String(),
	})

	return &updated, nil
}

func (s *Service) CompleteWorkOrder(ctx context.Context, orgID, facilityID, workOrderID uuid.UUID, resolutionSummary string, completedAt time.Time, actorID uuid.UUID) (*generated.WorkOrder, error) {
	summary := strings.TrimSpace(resolutionSummary)
	if summary == "" {
		return nil, ErrCompletionSummaryRequired
	}

	if completedAt.IsZero() {
		completedAt = time.Now()
	}

	wo, err := s.queries.GetWorkOrderByID(ctx, generated.GetWorkOrderByIDParams{
		ID:         pgtype.UUID{Bytes: workOrderID, Valid: true},
		FacilityID: pgtype.UUID{Bytes: facilityID, Valid: true},
	})
	if err != nil {
		return nil, ErrWorkOrderNotFound
	}

	if !IsValidStatusTransition(wo.Status, "completed") {
		return nil, fmt.Errorf("%w: cannot complete work order with status %s", ErrInvalidStatusTransition, wo.Status)
	}

	var updated generated.WorkOrder
	err = s.db.RunInTx(ctx, func(tx pgx.Tx) error {
		qtx := s.queries.WithTx(tx)
		res, err := qtx.CompleteWorkOrder(ctx, generated.CompleteWorkOrderParams{
			ID:                pgtype.UUID{Bytes: workOrderID, Valid: true},
			FacilityID:        pgtype.UUID{Bytes: facilityID, Valid: true},
			CompletedAt:       pgtype.Timestamptz{Time: completedAt, Valid: true},
			ResolutionSummary: summary,
		})
		if err != nil {
			return fmt.Errorf("completing work order: %w", err)
		}
		updated = res

		if err := outbox.Emit(ctx, qtx, orgID, facilityID, "work_order", workOrderID, "work_order.completed", map[string]any{
			"work_order_id":      workOrderID.String(),
			"facility_id":        facilityID.String(),
			"completed_at":       completedAt.UTC().Format(time.RFC3339),
			"resolution_summary": summary,
			"completed_by":       actorID.String(),
		}); err != nil {
			return err
		}

		return audit.NewRecorder(qtx).Record(ctx, orgID, &facilityID, &actorID, "COMPLETE", "work_order", workOrderID, map[string]any{
			"completed_at": completedAt,
			"summary":      summary,
		})
	})
	if err != nil {
		return nil, err
	}

	return &updated, nil
}

func (s *Service) AddNote(ctx context.Context, orgID, workOrderID uuid.UUID, authorID uuid.UUID, noteText string) (*generated.WorkOrderNote, error) {
	noteText = strings.TrimSpace(noteText)
	if noteText == "" {
		return nil, fmt.Errorf("note text cannot be empty")
	}

	note, err := s.queries.CreateWorkOrderNote(ctx, generated.CreateWorkOrderNoteParams{
		OrganizationID: pgtype.UUID{Bytes: orgID, Valid: true},
		WorkOrderID:    pgtype.UUID{Bytes: workOrderID, Valid: true},
		AuthorUserID:   pgtype.UUID{Bytes: authorID, Valid: true},
		Note:           noteText,
	})
	if err != nil {
		return nil, fmt.Errorf("adding work order note: %w", err)
	}

	return &note, nil
}

func (s *Service) ListNotes(ctx context.Context, workOrderID uuid.UUID) ([]generated.ListWorkOrderNotesRow, error) {
	return s.queries.ListWorkOrderNotes(ctx, pgtype.UUID{Bytes: workOrderID, Valid: true})
}

// Preventive Maintenance Schedules

type CreateScheduleParams struct {
	AssetID       uuid.UUID `json:"asset_id"`
	Title         string    `json:"title"`
	Description   string    `json:"description"`
	IntervalType  string    `json:"interval_type"`
	IntervalValue int       `json:"interval_value"`
	NextDueAt     time.Time `json:"next_due_at"`
}

func (s *Service) CreateSchedule(ctx context.Context, orgID, facilityID uuid.UUID, p CreateScheduleParams, actorID uuid.UUID) (*generated.MaintenanceSchedule, error) {
	title := strings.TrimSpace(p.Title)
	if title == "" {
		return nil, fmt.Errorf("schedule title is required")
	}
	if p.IntervalValue <= 0 {
		return nil, fmt.Errorf("interval value must be positive")
	}
	if p.IntervalType != "daily" && p.IntervalType != "weekly" && p.IntervalType != "monthly" && p.IntervalType != "custom_days" {
		return nil, fmt.Errorf("invalid interval type (daily, weekly, monthly, custom_days)")
	}
	if p.NextDueAt.IsZero() {
		return nil, fmt.Errorf("next due at timestamp is required")
	}

	sched, err := s.queries.CreateMaintenanceSchedule(ctx, generated.CreateMaintenanceScheduleParams{
		OrganizationID: pgtype.UUID{Bytes: orgID, Valid: true},
		FacilityID:     pgtype.UUID{Bytes: facilityID, Valid: true},
		AssetID:        pgtype.UUID{Bytes: p.AssetID, Valid: true},
		Title:          title,
		Description:    strings.TrimSpace(p.Description),
		IntervalType:   p.IntervalType,
		IntervalValue:  int32(p.IntervalValue),
		NextDueAt:      pgtype.Timestamptz{Time: p.NextDueAt, Valid: true},
		Status:         "active",
	})
	if err != nil {
		return nil, fmt.Errorf("creating schedule: %w", err)
	}

	schedID := uuid.UUID(sched.ID.Bytes)
	_ = s.audit.Record(ctx, orgID, &facilityID, &actorID, "CREATE", "maintenance_schedule", schedID, map[string]any{
		"title":    title,
		"interval": p.IntervalType,
		"next_due": p.NextDueAt,
	})

	return &sched, nil
}

func (s *Service) ListSchedules(ctx context.Context, facilityID uuid.UUID, assetID *uuid.UUID, status *string, limit, offset int) ([]generated.ListMaintenanceSchedulesRow, error) {
	var assetUUID pgtype.UUID
	if assetID != nil {
		assetUUID = pgtype.UUID{Bytes: *assetID, Valid: true}
	}
	var statusVal string
	if status != nil {
		statusVal = *status
	}

	return s.queries.ListMaintenanceSchedules(ctx, generated.ListMaintenanceSchedulesParams{
		FacilityID: pgtype.UUID{Bytes: facilityID, Valid: true},
		Column2:    assetUUID,
		Column3:    statusVal,
		Limit:      int32(limit),
		Offset:     int32(offset),
	})
}

func CalculateNextDue(currentDue time.Time, intervalType string, intervalValue int) time.Time {
	switch intervalType {
	case "daily":
		return currentDue.AddDate(0, 0, intervalValue)
	case "weekly":
		return currentDue.AddDate(0, 0, intervalValue*7)
	case "monthly":
		return currentDue.AddDate(0, intervalValue, 0)
	case "custom_days":
		return currentDue.AddDate(0, 0, intervalValue)
	default:
		return currentDue.AddDate(0, 0, intervalValue)
	}
}

func IsValidStatusTransition(current, target string) bool {
	switch current {
	case "open":
		return target == "in_progress" || target == "on_hold" || target == "cancelled"
	case "in_progress":
		return target == "on_hold" || target == "completed" || target == "cancelled"
	case "on_hold":
		return target == "in_progress" || target == "cancelled"
	case "completed", "cancelled":
		return false // terminal states
	default:
		return false
	}
}
