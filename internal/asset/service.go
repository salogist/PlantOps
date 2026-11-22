package asset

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

type CreateAssetParams struct {
	ProductionLineID  *uuid.UUID `json:"production_line_id"`
	AssetCode         string     `json:"asset_code"`
	Name              string     `json:"name"`
	AssetType         string     `json:"asset_type"`
	Manufacturer      string     `json:"manufacturer"`
	Model             string     `json:"model"`
	SerialNumber      string     `json:"serial_number"`
	CommissioningDate *time.Time `json:"commissioning_date"`
}

func (s *Service) CreateAsset(ctx context.Context, orgID, facilityID uuid.UUID, p CreateAssetParams, actorID uuid.UUID) (*generated.Asset, error) {
	code := strings.TrimSpace(p.AssetCode)
	name := strings.TrimSpace(p.Name)
	if code == "" || name == "" {
		return nil, fmt.Errorf("asset code and name are required")
	}

	assetType := strings.TrimSpace(p.AssetType)
	if assetType == "" {
		assetType = "general"
	}

	var lineUUID pgtype.UUID
	if p.ProductionLineID != nil {
		// Verify production line belongs to same facility
		line, err := s.queries.GetProductionLineByID(ctx, generated.GetProductionLineByIDParams{
			ID:         pgtype.UUID{Bytes: *p.ProductionLineID, Valid: true},
			FacilityID: pgtype.UUID{Bytes: facilityID, Valid: true},
		})
		if err != nil {
			return nil, fmt.Errorf("production line not found in this facility: %w", err)
		}
		lineUUID = line.ID
	}

	var commDate pgtype.Date
	if p.CommissioningDate != nil {
		commDate = pgtype.Date{Time: *p.CommissioningDate, Valid: true}
	}

	asset, err := s.queries.CreateAsset(ctx, generated.CreateAssetParams{
		OrganizationID:    pgtype.UUID{Bytes: orgID, Valid: true},
		FacilityID:        pgtype.UUID{Bytes: facilityID, Valid: true},
		ProductionLineID:  lineUUID,
		AssetCode:         code,
		Name:              name,
		AssetType:         assetType,
		Manufacturer:      strings.TrimSpace(p.Manufacturer),
		Model:             strings.TrimSpace(p.Model),
		SerialNumber:      strings.TrimSpace(p.SerialNumber),
		CommissioningDate: commDate,
		Status:            "active",
	})
	if err != nil {
		return nil, fmt.Errorf("creating asset: %w", err)
	}

	assetID := uuid.UUID(asset.ID.Bytes)
	_ = s.audit.Record(ctx, orgID, &facilityID, &actorID, "CREATE", "asset", assetID, map[string]string{
		"code": code,
		"name": name,
	})

	return &asset, nil
}

func (s *Service) GetAsset(ctx context.Context, facilityID, assetID uuid.UUID) (*generated.GetAssetByIDRow, error) {
	asset, err := s.queries.GetAssetByID(ctx, generated.GetAssetByIDParams{
		ID:         pgtype.UUID{Bytes: assetID, Valid: true},
		FacilityID: pgtype.UUID{Bytes: facilityID, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("asset not found: %w", err)
	}
	return &asset, nil
}

type ListAssetsFilter struct {
	ProductionLineID *uuid.UUID
	Status           *string
	AssetType        *string
	Search           *string
	Limit            int
	Offset           int
}

func (s *Service) ListAssets(ctx context.Context, facilityID uuid.UUID, f ListAssetsFilter) ([]generated.ListAssetsRow, int64, error) {
	var lineUUID pgtype.UUID
	if f.ProductionLineID != nil {
		lineUUID = pgtype.UUID{Bytes: *f.ProductionLineID, Valid: true}
	}

	var statusVal string
	if f.Status != nil {
		statusVal = *f.Status
	}

	var typeVal string
	if f.AssetType != nil {
		typeVal = *f.AssetType
	}

	var searchVal string
	if f.Search != nil {
		searchVal = *f.Search
	}

	items, err := s.queries.ListAssets(ctx, generated.ListAssetsParams{
		FacilityID: pgtype.UUID{Bytes: facilityID, Valid: true},
		Column2:    lineUUID,
		Column3:    statusVal,
		Column4:    typeVal,
		Column5:    searchVal,
		Limit:      int32(f.Limit),
		Offset:     int32(f.Offset),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("listing assets: %w", err)
	}

	count, err := s.queries.CountAssets(ctx, generated.CountAssetsParams{
		FacilityID: pgtype.UUID{Bytes: facilityID, Valid: true},
		Column2:    lineUUID,
		Column3:    statusVal,
		Column4:    typeVal,
		Column5:    searchVal,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("counting assets: %w", err)
	}

	return items, count, nil
}

func (s *Service) RetireAsset(ctx context.Context, orgID, facilityID, assetID uuid.UUID, actorID uuid.UUID) (*generated.Asset, error) {
	asset, err := s.queries.RetireAsset(ctx, generated.RetireAssetParams{
		ID:         pgtype.UUID{Bytes: assetID, Valid: true},
		FacilityID: pgtype.UUID{Bytes: facilityID, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("retiring asset: %w", err)
	}

	_ = s.audit.Record(ctx, orgID, &facilityID, &actorID, "RETIRE", "asset", assetID, map[string]string{
		"status": "retired",
	})

	return &asset, nil
}
