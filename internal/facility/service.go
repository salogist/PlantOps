package facility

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

type CreateFacilityParams struct {
	Name     string `json:"name"`
	Code     string `json:"code"`
	TimeZone string `json:"time_zone"`
}

func (s *Service) CreateFacility(ctx context.Context, orgID uuid.UUID, p CreateFacilityParams, actorID uuid.UUID) (*generated.Facility, error) {
	name := strings.TrimSpace(p.Name)
	if name == "" {
		return nil, fmt.Errorf("facility name is required")
	}
	code := strings.TrimSpace(p.Code)
	if code == "" {
		return nil, fmt.Errorf("facility code is required")
	}
	tz := strings.TrimSpace(p.TimeZone)
	if tz == "" {
		tz = "Asia/Tehran"
	}
	if _, err := time.LoadLocation(tz); err != nil {
		return nil, fmt.Errorf("invalid IANA time zone: %w", err)
	}

	fac, err := s.queries.CreateFacility(ctx, generated.CreateFacilityParams{
		OrganizationID: pgtype.UUID{Bytes: orgID, Valid: true},
		Name:           name,
		Code:           code,
		TimeZone:       tz,
		Status:         "active",
	})
	if err != nil {
		return nil, fmt.Errorf("creating facility: %w", err)
	}

	facID := uuid.UUID(fac.ID.Bytes)
	_ = s.audit.Record(ctx, orgID, &facID, &actorID, "CREATE", "facility", facID, map[string]string{
		"name": name,
		"code": code,
	})

	return &fac, nil
}

func (s *Service) GetFacility(ctx context.Context, orgID, facilityID uuid.UUID) (*generated.Facility, error) {
	fac, err := s.queries.GetFacilityByID(ctx, generated.GetFacilityByIDParams{
		ID:             pgtype.UUID{Bytes: facilityID, Valid: true},
		OrganizationID: pgtype.UUID{Bytes: orgID, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("getting facility: %w", err)
	}
	return &fac, nil
}

func (s *Service) ListFacilities(ctx context.Context, orgID uuid.UUID) ([]generated.Facility, error) {
	return s.queries.ListFacilitiesByOrg(ctx, pgtype.UUID{Bytes: orgID, Valid: true})
}

func (s *Service) UpdateFacility(ctx context.Context, orgID, facilityID uuid.UUID, name, code, timeZone, status string, actorID uuid.UUID) (*generated.Facility, error) {
	name = strings.TrimSpace(name)
	code = strings.TrimSpace(code)
	if name == "" || code == "" {
		return nil, fmt.Errorf("facility name and code cannot be empty")
	}
	if _, err := time.LoadLocation(timeZone); err != nil {
		return nil, fmt.Errorf("invalid IANA time zone: %w", err)
	}
	if status != "active" && status != "inactive" && status != "archived" {
		return nil, fmt.Errorf("invalid facility status")
	}

	fac, err := s.queries.UpdateFacility(ctx, generated.UpdateFacilityParams{
		ID:             pgtype.UUID{Bytes: facilityID, Valid: true},
		OrganizationID: pgtype.UUID{Bytes: orgID, Valid: true},
		Name:           name,
		Code:           code,
		TimeZone:       timeZone,
		Status:         status,
	})
	if err != nil {
		return nil, fmt.Errorf("updating facility: %w", err)
	}

	_ = s.audit.Record(ctx, orgID, &facilityID, &actorID, "UPDATE", "facility", facilityID, map[string]string{
		"name":   name,
		"code":   code,
		"status": status,
	})

	return &fac, nil
}

func (s *Service) CreateProductionLine(ctx context.Context, orgID, facilityID uuid.UUID, name, code string, actorID uuid.UUID) (*generated.ProductionLine, error) {
	name = strings.TrimSpace(name)
	code = strings.TrimSpace(code)
	if name == "" || code == "" {
		return nil, fmt.Errorf("production line name and code cannot be empty")
	}

	line, err := s.queries.CreateProductionLine(ctx, generated.CreateProductionLineParams{
		OrganizationID: pgtype.UUID{Bytes: orgID, Valid: true},
		FacilityID:     pgtype.UUID{Bytes: facilityID, Valid: true},
		Name:           name,
		Code:           code,
		Status:         "active",
	})
	if err != nil {
		return nil, fmt.Errorf("creating production line: %w", err)
	}

	lineID := uuid.UUID(line.ID.Bytes)
	_ = s.audit.Record(ctx, orgID, &facilityID, &actorID, "CREATE", "production_line", lineID, map[string]string{
		"name": name,
		"code": code,
	})

	return &line, nil
}

func (s *Service) ListProductionLines(ctx context.Context, facilityID uuid.UUID) ([]generated.ProductionLine, error) {
	return s.queries.ListProductionLinesByFacility(ctx, pgtype.UUID{Bytes: facilityID, Valid: true})
}
