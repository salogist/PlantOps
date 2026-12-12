package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/plantops/plantops/db/generated"
	"github.com/plantops/plantops/internal/asset"
	"github.com/plantops/plantops/internal/auth"
	"github.com/plantops/plantops/internal/config"
	"github.com/plantops/plantops/internal/downtime"
	"github.com/plantops/plantops/internal/facility"
	"github.com/plantops/plantops/internal/platform/audit"
	"github.com/plantops/plantops/internal/platform/database"
	"github.com/plantops/plantops/internal/platform/observability"
	"github.com/plantops/plantops/internal/scheduling"
	"github.com/plantops/plantops/internal/workorder"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", slog.String("error", err.Error()))
		os.Exit(1)
	}

	logger := observability.NewLogger("info", false)
	slog.SetDefault(logger)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	db, err := database.Connect(ctx, cfg)
	if err != nil {
		logger.Error("failed to connect to database", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer db.Close()

	queries := generated.New(db.Pool)
	auditRec := audit.NewRecorder(queries)

	ownerEmail := "owner@plantops.local"
	if existing, err := queries.GetUserByEmail(ctx, ownerEmail); err == nil && existing.ID.Valid {
		logger.Info("demo seed already present, skipping", slog.String("email", ownerEmail))
		return
	}

	authSvc := auth.NewService(db, queries, auditRec, cfg)
	facSvc := facility.NewService(queries, auditRec)
	astSvc := asset.NewService(queries, auditRec)
	dtSvc := downtime.NewService(db, queries, auditRec)
	woSvc := workorder.NewService(db, queries, auditRec)
	schedSvc := scheduling.NewService(queries, auditRec)

	// 1. Register Owner + Org + Plant 1
	reg, err := authSvc.Register(ctx, auth.RegisterParams{
		Email:            ownerEmail,
		Password:         "PlantOps123!",
		FullName:         "Salar Kouchaki (Plant Director)",
		OrganizationName: "Alborz Industrial Group",
		FacilityName:     "Karaj Manufacturing Plant",
		FacilityCode:     "KRJ-01",
		FacilityTimeZone: "Asia/Tehran",
	}, "127.0.0.1", "plantops-seed/1.0")
	if err != nil {
		logger.Error("failed to seed owner", slog.String("error", err.Error()))
		os.Exit(1)
	}

	orgID := uuid.UUID(reg.Organization.ID.Bytes)
	fac1ID := uuid.UUID(reg.Facility.ID.Bytes)
	ownerID := uuid.UUID(reg.User.ID.Bytes)

	// 2. Second Facility
	fac2, err := facSvc.CreateFacility(ctx, orgID, facility.CreateFacilityParams{
		Name:     "Isfahan Assembly Plant",
		Code:     "ISF-02",
		TimeZone: "Asia/Tehran",
	}, ownerID)
	if err != nil {
		logger.Warn("failed to create second facility", slog.String("error", err.Error()))
	} else {
		fac2ID := uuid.UUID(fac2.ID.Bytes)
		_, _ = facSvc.CreateProductionLine(ctx, orgID, fac2ID, "Final Assembly Line", "LINE-ASM", ownerID)
	}

	// 3. Production Lines in Plant 1
	lineStamp, _ := facSvc.CreateProductionLine(ctx, orgID, fac1ID, "Stamping & Press Line", "LINE-STAMP", ownerID)
	lineCNC, _ := facSvc.CreateProductionLine(ctx, orgID, fac1ID, "CNC Machining Cell", "LINE-CNC", ownerID)
	linePack, _ := facSvc.CreateProductionLine(ctx, orgID, fac1ID, "Automated Packaging", "LINE-PACK", ownerID)

	stampID := uuid.UUID(lineStamp.ID.Bytes)
	cncID := uuid.UUID(lineCNC.ID.Bytes)
	packID := uuid.UUID(linePack.ID.Bytes)

	// 4. Assets
	assetsToSeed := []asset.CreateAssetParams{
		{ProductionLineID: &stampID, AssetCode: "PRESS-500T", Name: "Schuler Hydraulic Press 500T", AssetType: "press", Manufacturer: "Schuler", Model: "HP-500", SerialNumber: "SCH-2024-01"},
		{ProductionLineID: &cncID, AssetCode: "CNC-HAAS-01", Name: "Haas VF-4 Vertical Mill", AssetType: "cnc", Manufacturer: "Haas", Model: "VF-4", SerialNumber: "HS-88412"},
		{ProductionLineID: &cncID, AssetCode: "CNC-DMG-02", Name: "DMG Mori 5-Axis Center", AssetType: "cnc", Manufacturer: "DMG Mori", Model: "DMU-50", SerialNumber: "DMG-99201"},
		{ProductionLineID: &packID, AssetCode: "PACK-ROB-01", Name: "ABB Palletizing Robot", AssetType: "robot", Manufacturer: "ABB", Model: "IRB-460", SerialNumber: "ABB-7710"},
		{ProductionLineID: &stampID, AssetCode: "COMP-AIR-01", Name: "Atlas Copco Screw Compressor", AssetType: "utility", Manufacturer: "Atlas Copco", Model: "GA-75", SerialNumber: "AC-3310"},
	}

	var createdAssets []*generated.Asset
	for _, ap := range assetsToSeed {
		a, err := astSvc.CreateAsset(ctx, orgID, fac1ID, ap, ownerID)
		if err != nil {
			logger.Warn("failed to seed asset", slog.String("code", ap.AssetCode), slog.String("error", err.Error()))
			continue
		}
		createdAssets = append(createdAssets, a)
	}

	// 5. Shifts & Energy Windows
	_, _ = schedSvc.CreateShift(ctx, orgID, fac1ID, scheduling.CreateShiftParams{
		Name:         "Morning Shift",
		StartsAtTime: "06:00",
		EndsAtTime:   "14:00",
		TimeZone:     "Asia/Tehran",
	}, ownerID)
	_, _ = schedSvc.CreateShift(ctx, orgID, fac1ID, scheduling.CreateShiftParams{
		Name:         "Afternoon Shift",
		StartsAtTime: "14:00",
		EndsAtTime:   "22:00",
		TimeZone:     "Asia/Tehran",
	}, ownerID)
	_, _ = schedSvc.CreateShift(ctx, orgID, fac1ID, scheduling.CreateShiftParams{
		Name:         "Night Shift",
		StartsAtTime: "22:00",
		EndsAtTime:   "06:00",
		TimeZone:     "Asia/Tehran",
	}, ownerID)
	_, _ = schedSvc.CreateEnergyWindow(ctx, orgID, fac1ID, scheduling.CreateEnergyWindowParams{
		WindowType:  "limited_supply",
		StartsAt:    time.Now().Add(6 * time.Hour),
		EndsAt:      time.Now().Add(10 * time.Hour),
		Description: "Evening industrial peak electricity tariff window",
		Source:      "Regional Grid Dispatch",
	}, ownerID)

	// 6. Historical Resolved Downtimes + 1 Active Open Downtime + Work Orders
	now := time.Now()
	if len(createdAssets) >= 3 {
		pressID := uuid.UUID(createdAssets[0].ID.Bytes)
		cnc1ID := uuid.UUID(createdAssets[1].ID.Bytes)
		cnc2ID := uuid.UUID(createdAssets[2].ID.Bytes)

		// Historical mechanical downtime (resolved)
		if ev1, err := dtSvc.ReportDowntime(ctx, orgID, fac1ID, downtime.ReportDowntimeParams{
			AssetID:     &pressID,
			Category:    "mechanical",
			Description: "Main hydraulic cylinder pressure drop during die change",
			StartedAt:   now.Add(-48 * time.Hour),
		}, ownerID); err == nil {
			ev1ID := uuid.UUID(ev1.ID.Bytes)
			_, _ = dtSvc.ResolveDowntime(ctx, orgID, fac1ID, ev1ID, now.Add(-46*time.Hour-15*time.Minute), ownerID)
			if wo1, err := woSvc.CreateWorkOrder(ctx, orgID, fac1ID, workorder.CreateWorkOrderParams{
				AssetID:         &pressID,
				DowntimeEventID: &ev1ID,
				Title:           "Replace primary hydraulic seal & bleed circuit",
				Description:     "Inspect cylinder rod seal and calibrate relief valve to 320 bar",
				Priority:        "high",
			}, ownerID); err == nil {
				wo1ID := uuid.UUID(wo1.ID.Bytes)
				_, _ = woSvc.UpdateStatus(ctx, orgID, fac1ID, wo1ID, "in_progress", ownerID)
				_, _ = woSvc.CompleteWorkOrder(ctx, orgID, fac1ID, wo1ID,
					"Replaced ruptured Viton O-ring and pressure-tested at 320 bar for 20 minutes.",
					now.Add(-46*time.Hour-20*time.Minute), ownerID)
			}
		}

		// Historical electrical downtime (resolved)
		if ev2, err := dtSvc.ReportDowntime(ctx, orgID, fac1ID, downtime.ReportDowntimeParams{
			AssetID:     &cnc1ID,
			Category:    "electrical",
			Description: "Spindle VFD overcurrent trip (Alarm AL-41)",
			StartedAt:   now.Add(-18 * time.Hour),
		}, ownerID); err == nil {
			ev2ID := uuid.UUID(ev2.ID.Bytes)
			_, _ = dtSvc.ResolveDowntime(ctx, orgID, fac1ID, ev2ID, now.Add(-17*time.Hour-10*time.Minute), ownerID)
		}

		// Active Open Downtime + In-Progress Work Order
		if evOpen, err := dtSvc.ReportDowntime(ctx, orgID, fac1ID, downtime.ReportDowntimeParams{
			AssetID:     &cnc2ID,
			Category:    "process_issue",
			Description: "Coolant pump pressure below threshold; automatic feed hold triggered",
			StartedAt:   now.Add(-35 * time.Minute),
		}, ownerID); err == nil {
			evOpenID := uuid.UUID(evOpen.ID.Bytes)
			if woOpen, err := woSvc.CreateWorkOrder(ctx, orgID, fac1ID, workorder.CreateWorkOrderParams{
				AssetID:         &cnc2ID,
				DowntimeEventID: &evOpenID,
				Title:           "Inspect DMG coolant pump & clean intake strainer",
				Description:     "Verify pump impeller and clear chip accumulation in tank strainer",
				Priority:        "critical",
			}, ownerID); err == nil {
				woOpenID := uuid.UUID(woOpen.ID.Bytes)
				_, _ = woSvc.UpdateStatus(ctx, orgID, fac1ID, woOpenID, "in_progress", ownerID)
				_, _ = woSvc.AddNote(ctx, fac1ID, woOpenID, ownerID, "Drained coolant sump; metal swarf found clogging primary mesh.")
			}
		}
	}

	fmt.Println("Demo seed completed successfully!")
	fmt.Println("  Login URL: http://localhost:5173")
	fmt.Printf("  Email:     %s\n", ownerEmail)
	fmt.Println("  Password:  PlantOps123!")
}
