package scheduling

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/plantops/plantops/db/generated"
	"github.com/plantops/plantops/internal/platform/audit"
)

type Service struct {
	queries *generated.Queries
	audit   *audit.Recorder
}

func NewService(q *generated.Queries, a *audit.Recorder) *Service {
	return &Service{queries: q, audit: a}
}

// Shifts

type CreateShiftParams struct {
	Name         string `json:"name"`
	StartsAtTime string `json:"starts_at_local"` // e.g. "08:00" or "22:00"
	EndsAtTime   string `json:"ends_at_local"`   // e.g. "16:30" or "06:00" (cross midnight)
	TimeZone     string `json:"time_zone"`
}

func (s *Service) CreateShift(ctx context.Context, orgID, facilityID uuid.UUID, p CreateShiftParams, actorID uuid.UUID) (*generated.FacilityShift, error) {
	name := strings.TrimSpace(p.Name)
	if name == "" {
		return nil, fmt.Errorf("shift name is required")
	}

	startTime, err := time.Parse("15:04", strings.TrimSpace(p.StartsAtTime))
	if err != nil {
		return nil, fmt.Errorf("invalid starts_at_local format (expected HH:MM): %w", err)
	}

	endTime, err := time.Parse("15:04", strings.TrimSpace(p.EndsAtTime))
	if err != nil {
		return nil, fmt.Errorf("invalid ends_at_local format (expected HH:MM): %w", err)
	}

	tz := strings.TrimSpace(p.TimeZone)
	if tz == "" {
		tz = "Asia/Tehran"
	}
	if _, err := time.LoadLocation(tz); err != nil {
		return nil, fmt.Errorf("invalid IANA time zone: %w", err)
	}

	// Use pgtype.Time (microsecond offset from midnight)
	startMicro := int64(startTime.Hour()*3600+startTime.Minute()*60) * 1000000
	endMicro := int64(endTime.Hour()*3600+endTime.Minute()*60) * 1000000

	shift, err := s.queries.CreateFacilityShift(ctx, generated.CreateFacilityShiftParams{
		OrganizationID: pgtype.UUID{Bytes: orgID, Valid: true},
		FacilityID:     pgtype.UUID{Bytes: facilityID, Valid: true},
		Name:           name,
		StartsAtLocal:  pgtype.Time{Microseconds: startMicro, Valid: true},
		EndsAtLocal:    pgtype.Time{Microseconds: endMicro, Valid: true},
		TimeZone:       tz,
		Status:         "active",
	})
	if err != nil {
		return nil, fmt.Errorf("creating shift: %w", err)
	}

	shiftID := uuid.UUID(shift.ID.Bytes)
	_ = s.audit.Record(ctx, orgID, &facilityID, &actorID, "CREATE", "shift", shiftID, map[string]string{
		"name":   name,
		"starts": p.StartsAtTime,
		"ends":   p.EndsAtTime,
	})

	return &shift, nil
}

func (s *Service) ListShifts(ctx context.Context, facilityID uuid.UUID) ([]generated.FacilityShift, error) {
	return s.queries.ListFacilityShifts(ctx, pgtype.UUID{Bytes: facilityID, Valid: true})
}

// Energy Availability Windows

type CreateEnergyWindowParams struct {
	WindowType  string    `json:"window_type"` // planned_outage, unplanned_outage, limited_supply, normal_availability
	StartsAt    time.Time `json:"starts_at"`
	EndsAt      time.Time `json:"ends_at"`
	Description string    `json:"description"`
	Source      string    `json:"source"`
}

func (s *Service) CreateEnergyWindow(ctx context.Context, orgID, facilityID uuid.UUID, p CreateEnergyWindowParams, creatorID uuid.UUID) (*generated.EnergyAvailabilityWindow, error) {
	wType := strings.ToLower(strings.TrimSpace(p.WindowType))
	if wType != "planned_outage" && wType != "unplanned_outage" && wType != "limited_supply" && wType != "normal_availability" {
		return nil, fmt.Errorf("invalid energy window type")
	}

	if p.StartsAt.IsZero() || p.EndsAt.IsZero() {
		return nil, fmt.Errorf("starts_at and ends_at are required")
	}
	if !p.EndsAt.After(p.StartsAt) {
		return nil, fmt.Errorf("ends_at must be strictly after starts_at")
	}

	src := strings.TrimSpace(p.Source)
	if src == "" {
		src = "manual"
	}

	ew, err := s.queries.CreateEnergyAvailabilityWindow(ctx, generated.CreateEnergyAvailabilityWindowParams{
		OrganizationID:  pgtype.UUID{Bytes: orgID, Valid: true},
		FacilityID:      pgtype.UUID{Bytes: facilityID, Valid: true},
		WindowType:      wType,
		StartsAt:        pgtype.Timestamptz{Time: p.StartsAt, Valid: true},
		EndsAt:          pgtype.Timestamptz{Time: p.EndsAt, Valid: true},
		Description:     strings.TrimSpace(p.Description),
		Source:          src,
		CreatedByUserID: pgtype.UUID{Bytes: creatorID, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("creating energy availability window: %w", err)
	}

	ewID := uuid.UUID(ew.ID.Bytes)
	_ = s.audit.Record(ctx, orgID, &facilityID, &creatorID, "CREATE", "energy_window", ewID, map[string]any{
		"window_type": wType,
		"starts_at":   p.StartsAt,
		"ends_at":     p.EndsAt,
	})

	return &ew, nil
}

func (s *Service) ListEnergyWindows(ctx context.Context, facilityID uuid.UUID, windowType *string, from, to *time.Time, limit, offset int) ([]generated.ListEnergyAvailabilityWindowsRow, error) {
	var wtVal string
	if windowType != nil {
		wtVal = *windowType
	}
	var fromVal pgtype.Timestamptz
	if from != nil {
		fromVal = pgtype.Timestamptz{Time: *from, Valid: true}
	}
	var toVal pgtype.Timestamptz
	if to != nil {
		toVal = pgtype.Timestamptz{Time: *to, Valid: true}
	}

	return s.queries.ListEnergyAvailabilityWindows(ctx, generated.ListEnergyAvailabilityWindowsParams{
		FacilityID: pgtype.UUID{Bytes: facilityID, Valid: true},
		Column2:    wtVal,
		Column3:    fromVal,
		Column4:    toVal,
		Limit:      int32(limit),
		Offset:     int32(offset),
	})
}

func (s *Service) DeleteEnergyWindow(ctx context.Context, orgID, facilityID, windowID uuid.UUID, actorID uuid.UUID) error {
	err := s.queries.DeleteEnergyAvailabilityWindow(ctx, generated.DeleteEnergyAvailabilityWindowParams{
		ID:         pgtype.UUID{Bytes: windowID, Valid: true},
		FacilityID: pgtype.UUID{Bytes: facilityID, Valid: true},
	})
	if err != nil {
		return fmt.Errorf("deleting energy window: %w", err)
	}

	_ = s.audit.Record(ctx, orgID, &facilityID, &actorID, "DELETE", "energy_window", windowID, nil)
	return nil
}

// Calendar & Conflict Warning System

type ConflictWarning struct {
	Type       string    `json:"type"` // e.g. "ENERGY_OUTAGE_CONFLICT"
	Message    string    `json:"message"`
	WindowID   uuid.UUID `json:"window_id"`
	WindowType string    `json:"window_type"`
	StartsAt   time.Time `json:"starts_at"`
	EndsAt     time.Time `json:"ends_at"`
}

type CalendarResponse struct {
	FacilityID     uuid.UUID                                    `json:"facility_id"`
	TimeZone       string                                       `json:"time_zone"`
	From           time.Time                                    `json:"from"`
	To             time.Time                                    `json:"to"`
	DowntimeEvents []generated.ListDowntimeEventsRow            `json:"downtime_events"`
	WorkOrders     []generated.ListWorkOrdersRow                `json:"work_orders"`
	Schedules      []generated.ListMaintenanceSchedulesRow      `json:"schedules"`
	EnergyWindows  []generated.ListEnergyAvailabilityWindowsRow `json:"energy_windows"`
	Shifts         []generated.FacilityShift                    `json:"shifts"`
	Warnings       []ConflictWarning                            `json:"warnings"`
}

func (s *Service) GetCalendar(ctx context.Context, facilityID uuid.UUID, from, to time.Time) (*CalendarResponse, error) {
	if from.IsZero() || to.IsZero() {
		from = time.Now().AddDate(0, 0, -7)
		to = time.Now().AddDate(0, 0, 7)
	}
	if to.Before(from) {
		return nil, fmt.Errorf("to time must be after from time")
	}
	if to.Sub(from) > 90*24*time.Hour {
		return nil, fmt.Errorf("calendar query range cannot exceed 90 days")
	}

	facUUID := pgtype.UUID{Bytes: facilityID, Valid: true}
	fromVal := pgtype.Timestamptz{Time: from, Valid: true}
	toVal := pgtype.Timestamptz{Time: to, Valid: true}

	// 1. Fetch downtime events
	downtimes, err := s.queries.ListDowntimeEvents(ctx, generated.ListDowntimeEventsParams{
		FacilityID: facUUID,
		Column6:    fromVal,
		Column7:    toVal,
		Limit:      200,
		Offset:     0,
	})
	if err != nil {
		return nil, fmt.Errorf("fetching calendar downtime events: %w", err)
	}

	// 2. Fetch work orders
	workOrders, err := s.queries.ListWorkOrders(ctx, generated.ListWorkOrdersParams{
		FacilityID: facUUID,
		Limit:      200,
		Offset:     0,
	})
	if err != nil {
		return nil, fmt.Errorf("fetching calendar work orders: %w", err)
	}

	// 3. Fetch maintenance schedules
	schedules, err := s.queries.ListMaintenanceSchedules(ctx, generated.ListMaintenanceSchedulesParams{
		FacilityID: facUUID,
		Limit:      200,
		Offset:     0,
	})
	if err != nil {
		return nil, fmt.Errorf("fetching calendar schedules: %w", err)
	}

	// 4. Fetch energy windows
	energyWindows, err := s.queries.ListEnergyAvailabilityWindows(ctx, generated.ListEnergyAvailabilityWindowsParams{
		FacilityID: facUUID,
		Column3:    fromVal,
		Column4:    toVal,
		Limit:      200,
		Offset:     0,
	})
	if err != nil {
		return nil, fmt.Errorf("fetching calendar energy windows: %w", err)
	}

	// 5. Fetch shifts
	shifts, err := s.queries.ListFacilityShifts(ctx, facUUID)
	if err != nil {
		return nil, fmt.Errorf("fetching calendar shifts: %w", err)
	}

	// Compute conflict warnings
	// If a work order due_at or maintenance schedule next_due_at falls within a planned_outage or limited_supply window!
	var warnings []ConflictWarning
	for _, ew := range energyWindows {
		if ew.WindowType == "planned_outage" || ew.WindowType == "unplanned_outage" || ew.WindowType == "limited_supply" {
			ewStart := ew.StartsAt.Time
			ewEnd := ew.EndsAt.Time
			ewID := uuid.UUID(ew.ID.Bytes)

			for _, wo := range workOrders {
				if wo.DueAt.Valid && !wo.DueAt.Time.Before(ewStart) && !wo.DueAt.Time.After(ewEnd) {
					warnings = append(warnings, ConflictWarning{
						Type:       "WORK_ORDER_ENERGY_CONFLICT",
						Message:    fmt.Sprintf("Work order '%s' is due during energy window '%s' (%s)", wo.Title, ew.Description, ew.WindowType),
						WindowID:   ewID,
						WindowType: ew.WindowType,
						StartsAt:   ewStart,
						EndsAt:     ewEnd,
					})
				}
			}

			for _, sched := range schedules {
				if sched.NextDueAt.Valid && !sched.NextDueAt.Time.Before(ewStart) && !sched.NextDueAt.Time.After(ewEnd) {
					warnings = append(warnings, ConflictWarning{
						Type:       "MAINTENANCE_SCHEDULE_ENERGY_CONFLICT",
						Message:    fmt.Sprintf("Preventive schedule '%s' is due during energy window '%s' (%s)", sched.Title, ew.Description, ew.WindowType),
						WindowID:   ewID,
						WindowType: ew.WindowType,
						StartsAt:   ewStart,
						EndsAt:     ewEnd,
					})
				}
			}
		}
	}

	return &CalendarResponse{
		FacilityID:     facilityID,
		TimeZone:       "Asia/Tehran",
		From:           from,
		To:             to,
		DowntimeEvents: downtimes,
		WorkOrders:     workOrders,
		Schedules:      schedules,
		EnergyWindows:  energyWindows,
		Shifts:         shifts,
		Warnings:       warnings,
	}, nil
}
