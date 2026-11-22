package analytics

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/plantops/plantops/db/generated"
)

type Service struct {
	queries *generated.Queries
}

func NewService(q *generated.Queries) *Service {
	return &Service{queries: q}
}

type DowntimeSummaryResponse struct {
	FacilityID           uuid.UUID `json:"facility_id"`
	TotalEvents          int64     `json:"total_events"`
	OpenEvents           int64     `json:"open_events"`
	ResolvedEvents       int64     `json:"resolved_events"`
	TotalDowntimeMinutes float64   `json:"total_downtime_minutes"`
	MTTRMinutes          float64   `json:"mttr_minutes"`
	EstimatedTotalCost   float64   `json:"estimated_total_cost"`
	CurrencyCode         string    `json:"currency_code"`
}

func (s *Service) GetDowntimeSummary(ctx context.Context, facilityID uuid.UUID, from, to *time.Time) (*DowntimeSummaryResponse, error) {
	facUUID := pgtype.UUID{Bytes: facilityID, Valid: true}
	var fromVal pgtype.Timestamptz
	if from != nil {
		fromVal = pgtype.Timestamptz{Time: *from, Valid: true}
	}
	var toVal pgtype.Timestamptz
	if to != nil {
		toVal = pgtype.Timestamptz{Time: *to, Valid: true}
	}

	summary, err := s.queries.GetDowntimeSummary(ctx, generated.GetDowntimeSummaryParams{
		FacilityID: facUUID,
		Column2:    fromVal,
		Column3:    toVal,
	})
	if err != nil {
		return nil, fmt.Errorf("getting downtime summary: %w", err)
	}

	// Fetch default cost rate if configured
	currency := "IRR"
	var estimatedCost float64
	defaultRate, err := s.queries.GetFacilityDefaultCostRate(ctx, facUUID)
	if err == nil && defaultRate.ID.Valid {
		currency = defaultRate.CurrencyCode
		rate, _ := defaultRate.HourlyDowntimeCost.Float64Value()
		if rate.Valid {
			downtimeHours := summary.TotalDowntimeMinutes / 60.0
			estimatedCost = downtimeHours * rate.Float64
		}
	}

	return &DowntimeSummaryResponse{
		FacilityID:           facilityID,
		TotalEvents:          summary.TotalEvents,
		OpenEvents:           summary.OpenEvents,
		ResolvedEvents:       summary.ResolvedEvents,
		TotalDowntimeMinutes: summary.TotalDowntimeMinutes,
		MTTRMinutes:          summary.MttrMinutes,
		EstimatedTotalCost:   estimatedCost,
		CurrencyCode:         currency,
	}, nil
}

func (s *Service) GetDowntimeByCategory(ctx context.Context, facilityID uuid.UUID, from, to *time.Time) ([]generated.GetDowntimeByCategoryRow, error) {
	facUUID := pgtype.UUID{Bytes: facilityID, Valid: true}
	var fromVal pgtype.Timestamptz
	if from != nil {
		fromVal = pgtype.Timestamptz{Time: *from, Valid: true}
	}
	var toVal pgtype.Timestamptz
	if to != nil {
		toVal = pgtype.Timestamptz{Time: *to, Valid: true}
	}

	return s.queries.GetDowntimeByCategory(ctx, generated.GetDowntimeByCategoryParams{
		FacilityID: facUUID,
		Column2:    fromVal,
		Column3:    toVal,
	})
}

func (s *Service) GetTopDowntimeAssets(ctx context.Context, facilityID uuid.UUID, limit int, from, to *time.Time) ([]generated.GetTopDowntimeAssetsRow, error) {
	if limit <= 0 || limit > 100 {
		limit = 10
	}
	facUUID := pgtype.UUID{Bytes: facilityID, Valid: true}
	var fromVal pgtype.Timestamptz
	if from != nil {
		fromVal = pgtype.Timestamptz{Time: *from, Valid: true}
	}
	var toVal pgtype.Timestamptz
	if to != nil {
		toVal = pgtype.Timestamptz{Time: *to, Valid: true}
	}

	return s.queries.GetTopDowntimeAssets(ctx, generated.GetTopDowntimeAssetsParams{
		FacilityID: facUUID,
		Column2:    fromVal,
		Column3:    toVal,
		Limit:      int32(limit),
	})
}

func (s *Service) GetWorkOrderMetrics(ctx context.Context, facilityID uuid.UUID, from, to *time.Time) (*generated.GetWorkOrderMetricsRow, error) {
	facUUID := pgtype.UUID{Bytes: facilityID, Valid: true}
	var fromVal pgtype.Timestamptz
	if from != nil {
		fromVal = pgtype.Timestamptz{Time: *from, Valid: true}
	}
	var toVal pgtype.Timestamptz
	if to != nil {
		toVal = pgtype.Timestamptz{Time: *to, Valid: true}
	}

	metrics, err := s.queries.GetWorkOrderMetrics(ctx, generated.GetWorkOrderMetricsParams{
		FacilityID: facUUID,
		Column2:    fromVal,
		Column3:    toVal,
	})
	if err != nil {
		return nil, fmt.Errorf("getting work order metrics: %w", err)
	}

	return &metrics, nil
}

func (s *Service) ExportDowntimeCSV(ctx context.Context, facilityID uuid.UUID, from, to *time.Time, w io.Writer) error {
	facUUID := pgtype.UUID{Bytes: facilityID, Valid: true}
	var fromVal pgtype.Timestamptz
	if from != nil {
		fromVal = pgtype.Timestamptz{Time: *from, Valid: true}
	}
	var toVal pgtype.Timestamptz
	if to != nil {
		toVal = pgtype.Timestamptz{Time: *to, Valid: true}
	}

	// Fetch up to 1000 items for export
	events, err := s.queries.ListDowntimeEvents(ctx, generated.ListDowntimeEventsParams{
		FacilityID: facUUID,
		Column6:    fromVal,
		Column7:    toVal,
		Limit:      1000,
		Offset:     0,
	})
	if err != nil {
		return fmt.Errorf("fetching downtime for export: %w", err)
	}

	writer := csv.NewWriter(w)
	defer writer.Flush()

	// Write CSV Header
	header := []string{
		"Event ID", "Asset Code", "Asset Name", "Production Line",
		"Category", "Status", "Started At (UTC)", "Ended At (UTC)",
		"Duration (Minutes)", "Description", "Reported By",
	}
	if err := writer.Write(header); err != nil {
		return err
	}

	for _, e := range events {
		var durationStr string
		var endedAtStr string
		if e.Status == "resolved" && e.EndedAt.Valid {
			durationMin := e.EndedAt.Time.Sub(e.StartedAt.Time).Minutes()
			durationStr = fmt.Sprintf("%.1f", durationMin)
			endedAtStr = e.EndedAt.Time.UTC().Format(time.RFC3339)
		} else if e.Status == "open" {
			durationMin := time.Since(e.StartedAt.Time).Minutes()
			durationStr = fmt.Sprintf("%.1f (ongoing)", durationMin)
			endedAtStr = "OPEN"
		} else {
			durationStr = "N/A"
			endedAtStr = "CANCELLED"
		}

		assetCode := ""
		if e.AssetCode.Valid {
			assetCode = e.AssetCode.String
		}
		assetName := ""
		if e.AssetName.Valid {
			assetName = e.AssetName.String
		}
		lineName := ""
		if e.ProductionLineName.Valid {
			lineName = e.ProductionLineName.String
		}
		reportedBy := ""
		if e.ReportedByName.Valid {
			reportedBy = e.ReportedByName.String
		}

		record := []string{
			uuid.UUID(e.ID.Bytes).String(),
			assetCode,
			assetName,
			lineName,
			e.Category,
			e.Status,
			e.StartedAt.Time.UTC().Format(time.RFC3339),
			endedAtStr,
			durationStr,
			e.Description,
			reportedBy,
		}

		if err := writer.Write(record); err != nil {
			return err
		}
	}

	return nil
}
