package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/plantops/plantops/db/generated"
	"github.com/plantops/plantops/internal/config"
	"github.com/plantops/plantops/internal/httpapi"
	"github.com/plantops/plantops/internal/platform/database"
	"github.com/plantops/plantops/internal/platform/observability"
	"github.com/plantops/plantops/internal/platform/ratelimit"
	"github.com/plantops/plantops/internal/worker"
)

func setupTestApp(t *testing.T) (http.Handler, *database.DB, *config.Config) {
	t.Helper()
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://plantops:plantops_secret_password@localhost:5432/plantops_test?sslmode=disable"
	}

	cfg := &config.Config{
		Environment:             "test",
		Port:                    8080,
		DatabaseURL:             dbURL,
		DatabaseMaxConns:        10,
		DatabaseMinConns:        2,
		DatabaseMaxIdleTime:     5 * time.Minute,
		DatabaseMaxLifetime:     10 * time.Minute,
		RequestTimeout:          10 * time.Second,
		ServerReadTimeout:       5 * time.Second,
		ServerWriteTimeout:      10 * time.Second,
		ServerIdleTimeout:       30 * time.Second,
		ShutdownTimeout:         5 * time.Second,
		MaxRequestBodyBytes:     1048576,
		SessionCookieName:       "plantops_session",
		SessionTTL:              24 * time.Hour,
		SessionCookieSecure:     false,
		AllowedOrigins:          []string{"*"},
		RateLimitRequestsPerMin: 1000,
		LogLevel:                "error",
	}

	ctx := context.Background()
	db, err := database.Connect(ctx, cfg)
	if err != nil {
		t.Fatalf("failed to connect to test database: %v", err)
	}

	logger := observability.NewDiscardLogger()
	metrics := observability.NewMetrics()
	limiter := ratelimit.NewLimiter(1000, time.Minute)
	queries := generated.New(db.Pool)

	router := httpapi.NewRouter(httpapi.RouterDependencies{
		Config:      cfg,
		DB:          db,
		Queries:     queries,
		Logger:      logger,
		Metrics:     metrics,
		RateLimiter: limiter,
	})

	return router, db, cfg
}

func doJSON(t *testing.T, handler http.Handler, method, path string, body any, token string) *httptest.ResponseRecorder {
	t.Helper()
	var bodyReader *bytes.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("failed to marshal request body: %v", err)
		}
		bodyReader = bytes.NewReader(b)
	} else {
		bodyReader = bytes.NewReader([]byte{})
	}

	req := httptest.NewRequest(method, path, bodyReader)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestHealthAndReadinessEndpoints(t *testing.T) {
	router, db, _ := setupTestApp(t)
	defer db.Close()

	// 1. GET /health
	rec := doJSON(t, router, http.MethodGet, "/health", nil, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from /health, got %d", rec.Code)
	}

	var healthRes map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &healthRes); err != nil {
		t.Fatalf("invalid json from health: %v", err)
	}
	if healthRes["status"] != "ok" {
		t.Errorf("expected status ok, got %v", healthRes["status"])
	}

	// 2. GET /ready
	rec = doJSON(t, router, http.MethodGet, "/ready", nil, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from /ready, got %d", rec.Code)
	}
	var readyRes map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &readyRes); err != nil {
		t.Fatalf("invalid json from ready: %v", err)
	}
	if readyRes["status"] != "ready" || readyRes["database"] != "connected" {
		t.Errorf("unexpected ready body: %v", readyRes)
	}
}

func TestDocumentationEndpoints(t *testing.T) {
	router, db, _ := setupTestApp(t)
	defer db.Close()

	// 1. GET /openapi.yaml
	rec := doJSON(t, router, http.MethodGet, "/openapi.yaml", nil, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from /openapi.yaml, got %d", rec.Code)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("openapi: 3.1.0")) {
		t.Errorf("expected openapi: 3.1.0 in spec response")
	}

	// 2. GET /docs
	rec = doJSON(t, router, http.MethodGet, "/docs", nil, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from /docs, got %d", rec.Code)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("api-reference")) {
		t.Errorf("expected scalar api-reference in /docs")
	}

	// 3. GET /swagger
	rec = doJSON(t, router, http.MethodGet, "/swagger", nil, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from /swagger, got %d", rec.Code)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("swagger-ui")) {
		t.Errorf("expected swagger-ui in /swagger")
	}
}

func TestFullOperationalWorkflow(t *testing.T) {
	router, db, _ := setupTestApp(t)
	defer db.Close()

	suffix := uuid.NewString()[:8]
	email := fmt.Sprintf("owner_%s@plantops.local", suffix)
	password := "SecurePass123!"

	// 1. Register Owner & Initial Facility
	regBody := map[string]any{
		"email":              email,
		"password":           password,
		"full_name":          "Morteza Maintenance",
		"organization_name":  "Alborz Manufacturing " + suffix,
		"facility_name":      "Plant Karaj",
		"facility_code":      "KRJ-" + suffix,
		"facility_time_zone": "Asia/Tehran",
	}

	rec := doJSON(t, router, http.MethodPost, "/api/v1/auth/register", regBody, "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created from register, got %d: %s", rec.Code, rec.Body.String())
	}

	var regRes struct {
		User struct {
			ID    string `json:"id"`
			Email string `json:"email"`
		} `json:"user"`
		Organization struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"organization"`
		Facility struct {
			ID       string `json:"id"`
			Code     string `json:"code"`
			TimeZone string `json:"time_zone"`
		} `json:"facility"`
		Token string `json:"token"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &regRes); err != nil {
		t.Fatalf("failed to decode register response: %v", err)
	}

	token := regRes.Token
	orgID := regRes.Organization.ID
	facID := regRes.Facility.ID

	if token == "" || orgID == "" || facID == "" {
		t.Fatalf("missing token, orgID or facID")
	}

	// 2. Test Me endpoint
	rec = doJSON(t, router, http.MethodGet, "/api/v1/auth/me", nil, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from /auth/me, got %d: %s", rec.Code, rec.Body.String())
	}

	// 3. Create Production Line
	lineReq := map[string]any{
		"name": "Stamping Line A",
		"code": "LINE-A",
	}
	rec = doJSON(t, router, http.MethodPost, fmt.Sprintf("/api/v1/facilities/%s/production-lines", facID), lineReq, token)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created from create line, got %d: %s", rec.Code, rec.Body.String())
	}
	var lineRes struct {
		ID   string `json:"id"`
		Code string `json:"code"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &lineRes)

	// 4. Create Asset
	assetReq := map[string]any{
		"production_line_id": lineRes.ID,
		"asset_code":         "PRESS-01",
		"name":               "Hydraulic Press 500T",
		"asset_type":         "press",
		"manufacturer":       "Schuler",
		"model":              "HP-500",
		"serial_number":      "SN-884920",
	}
	rec = doJSON(t, router, http.MethodPost, fmt.Sprintf("/api/v1/facilities/%s/assets", facID), assetReq, token)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created from create asset, got %d: %s", rec.Code, rec.Body.String())
	}
	var assetRes struct {
		ID        string `json:"id"`
		AssetCode string `json:"asset_code"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &assetRes)

	// 5. Test Duplicate Asset Code Rejection in same facility
	rec = doJSON(t, router, http.MethodPost, fmt.Sprintf("/api/v1/facilities/%s/assets", facID), assetReq, token)
	if rec.Code != http.StatusBadRequest && rec.Code != http.StatusConflict {
		t.Fatalf("expected 400 or 409 duplicate asset code rejection, got %d: %s", rec.Code, rec.Body.String())
	}

	// 6. Report Downtime Event (Open)
	downtimeReq := map[string]any{
		"asset_id":    assetRes.ID,
		"category":    "mechanical",
		"description": "Main hydraulic cylinder pressure drop detected",
		"started_at":  time.Now().Add(-45 * time.Minute).Format(time.RFC3339),
	}
	rec = doJSON(t, router, http.MethodPost, fmt.Sprintf("/api/v1/facilities/%s/downtime-events", facID), downtimeReq, token)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created from report downtime, got %d: %s", rec.Code, rec.Body.String())
	}
	var dtRes struct {
		ID       string `json:"id"`
		Category string `json:"category"`
		Status   string `json:"status"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &dtRes)

	// 7. Verify Invariant: A second open downtime event for the SAME asset must be rejected!
	rec = doJSON(t, router, http.MethodPost, fmt.Sprintf("/api/v1/facilities/%s/downtime-events", facID), downtimeReq, token)
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict when opening second downtime for same asset, got %d: %s", rec.Code, rec.Body.String())
	}

	// 8. Create Work Order linked to downtime event
	woReq := map[string]any{
		"asset_id":          assetRes.ID,
		"downtime_event_id": dtRes.ID,
		"title":             "Inspect and replace hydraulic seal",
		"description":       "Technician inspection needed for pressure leak",
		"priority":          "high",
		"due_at":            time.Now().Add(4 * time.Hour).Format(time.RFC3339),
	}
	rec = doJSON(t, router, http.MethodPost, fmt.Sprintf("/api/v1/facilities/%s/work-orders", facID), woReq, token)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created from create work order, got %d: %s", rec.Code, rec.Body.String())
	}
	var woRes struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &woRes)

	// 9. Verify Duplicate Linked Work Order Rejection
	rec = doJSON(t, router, http.MethodPost, fmt.Sprintf("/api/v1/facilities/%s/work-orders", facID), woReq, token)
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict when creating second active work order for same downtime event, got %d", rec.Code)
	}

	// 10. Update Work Order Status: open -> in_progress
	statusReq := map[string]any{"status": "in_progress"}
	rec = doJSON(t, router, http.MethodPatch, fmt.Sprintf("/api/v1/facilities/%s/work-orders/%s/status", facID, woRes.ID), statusReq, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK updating work order status, got %d: %s", rec.Code, rec.Body.String())
	}

	// 11. Add Work Note
	noteReq := map[string]any{"note": "Disassembled valve block, seal ring ruptured. Replacement installed."}
	rec = doJSON(t, router, http.MethodPost, fmt.Sprintf("/api/v1/facilities/%s/work-orders/%s/notes", facID, woRes.ID), noteReq, token)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created adding note, got %d: %s", rec.Code, rec.Body.String())
	}

	// 12. Complete Work Order (requires non-empty resolution summary)
	emptyCompleteReq := map[string]any{"resolution_summary": ""}
	rec = doJSON(t, router, http.MethodPost, fmt.Sprintf("/api/v1/facilities/%s/work-orders/%s/complete", facID, woRes.ID), emptyCompleteReq, token)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request when completing work order without summary, got %d", rec.Code)
	}

	completeReq := map[string]any{
		"resolution_summary": "Replaced primary high-pressure seal and calibrated relief valve to 320 bar. Tested OK.",
		"completed_at":       time.Now().Format(time.RFC3339),
	}
	rec = doJSON(t, router, http.MethodPost, fmt.Sprintf("/api/v1/facilities/%s/work-orders/%s/complete", facID, woRes.ID), completeReq, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK completing work order, got %d: %s", rec.Code, rec.Body.String())
	}

	// 13. Resolve Downtime Event
	resolveReq := map[string]any{
		"ended_at": time.Now().Format(time.RFC3339),
	}
	rec = doJSON(t, router, http.MethodPost, fmt.Sprintf("/api/v1/facilities/%s/downtime-events/%s/resolve", facID, dtRes.ID), resolveReq, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK resolving downtime event, got %d: %s", rec.Code, rec.Body.String())
	}

	// 14. Create Facility Shift (Cross-Midnight test: 22:00 -> 06:00)
	shiftReq := map[string]any{
		"name":            "Night Shift",
		"starts_at_local": "22:00",
		"ends_at_local":   "06:00",
		"time_zone":       "Asia/Tehran",
	}
	rec = doJSON(t, router, http.MethodPost, fmt.Sprintf("/api/v1/facilities/%s/shifts", facID), shiftReq, token)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created creating shift, got %d: %s", rec.Code, rec.Body.String())
	}

	// 15. Create Energy Availability Window
	energyReq := map[string]any{
		"window_type": "planned_outage",
		"starts_at":   time.Now().Add(24 * time.Hour).Format(time.RFC3339),
		"ends_at":     time.Now().Add(28 * time.Hour).Format(time.RFC3339),
		"description": "Grid transformer maintenance by regional utility",
		"source":      "Regional Electric Co notification",
	}
	rec = doJSON(t, router, http.MethodPost, fmt.Sprintf("/api/v1/facilities/%s/energy-windows", facID), energyReq, token)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created creating energy window, got %d: %s", rec.Code, rec.Body.String())
	}

	// 16. Query Calendar
	rec = doJSON(t, router, http.MethodGet, fmt.Sprintf("/api/v1/facilities/%s/calendar", facID), nil, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from calendar, got %d: %s", rec.Code, rec.Body.String())
	}

	// 17. Query Analytics: Downtime Summary
	rec = doJSON(t, router, http.MethodGet, fmt.Sprintf("/api/v1/facilities/%s/analytics/downtime-summary", facID), nil, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from downtime summary, got %d: %s", rec.Code, rec.Body.String())
	}
	var sumRes struct {
		TotalEvents          int64   `json:"total_events"`
		ResolvedEvents       int64   `json:"resolved_events"`
		TotalDowntimeMinutes float64 `json:"total_downtime_minutes"`
		MTTRMinutes          float64 `json:"mttr_minutes"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &sumRes); err != nil {
		t.Fatalf("failed to decode downtime summary: %v", err)
	}
	if sumRes.TotalEvents < 1 || sumRes.ResolvedEvents < 1 {
		t.Errorf("expected at least 1 resolved event, got %+v", sumRes)
	}
	if sumRes.TotalDowntimeMinutes <= 0 {
		t.Errorf("expected positive downtime minutes, got %f", sumRes.TotalDowntimeMinutes)
	}

	// 18. Query Analytics: By Category
	rec = doJSON(t, router, http.MethodGet, fmt.Sprintf("/api/v1/facilities/%s/analytics/by-category", facID), nil, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from by-category, got %d", rec.Code)
	}

	// 19. Query Analytics: Work Orders
	rec = doJSON(t, router, http.MethodGet, fmt.Sprintf("/api/v1/facilities/%s/analytics/work-orders", facID), nil, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from work order metrics, got %d", rec.Code)
	}

	// 20. Export CSV
	rec = doJSON(t, router, http.MethodGet, fmt.Sprintf("/api/v1/facilities/%s/analytics/export", facID), nil, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK from CSV export, got %d", rec.Code)
	}
	if rec.Header().Get("Content-Type") != "text/csv; charset=utf-8" {
		t.Errorf("expected text/csv Content-Type, got %s", rec.Header().Get("Content-Type"))
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte("Event ID")) {
		t.Errorf("expected CSV header 'Event ID', got %s", rec.Body.String())
	}
}

func TestConcurrentDowntimeReportingConflict(t *testing.T) {
	router, db, _ := setupTestApp(t)
	defer db.Close()

	suffix := uuid.NewString()[:8]
	email := fmt.Sprintf("race_%s@plantops.local", suffix)

	regBody := map[string]any{
		"email":              email,
		"password":           "RacePass123!",
		"full_name":          "Ali Reza",
		"organization_name":  "Concurrency Plant " + suffix,
		"facility_name":      "Plant Tehran",
		"facility_code":      "TEH-" + suffix,
		"facility_time_zone": "Asia/Tehran",
	}
	rec := doJSON(t, router, http.MethodPost, "/api/v1/auth/register", regBody, "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("failed to register: %s", rec.Body.String())
	}

	var regRes struct {
		Token    string `json:"token"`
		Facility struct {
			ID string `json:"id"`
		} `json:"facility"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &regRes)
	token := regRes.Token
	facID := regRes.Facility.ID

	// Create Asset
	assetReq := map[string]any{
		"asset_code": "CNC-01",
		"name":       "CNC Milling Center",
		"asset_type": "cnc",
	}
	rec = doJSON(t, router, http.MethodPost, fmt.Sprintf("/api/v1/facilities/%s/assets", facID), assetReq, token)
	var assetRes struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &assetRes)

	// Launch 2 concurrent requests attempting to open downtime for the EXACT SAME asset
	concurrency := 2
	results := make(chan int, concurrency)
	var wg sync.WaitGroup

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			reqBody := map[string]any{
				"asset_id":    assetRes.ID,
				"category":    "electrical",
				"description": fmt.Sprintf("Spindle overload tripped by worker %d", workerID),
				"started_at":  time.Now().Format(time.RFC3339),
			}
			r := doJSON(t, router, http.MethodPost, fmt.Sprintf("/api/v1/facilities/%s/downtime-events", facID), reqBody, token)
			results <- r.Code
		}(i)
	}

	wg.Wait()
	close(results)

	successCount := 0
	conflictCount := 0

	for code := range results {
		if code == http.StatusCreated {
			successCount++
		} else if code == http.StatusConflict {
			conflictCount++
		}
	}

	// Exactly ONE must succeed (201 Created), and the other must be rejected with 409 Conflict!
	if successCount != 1 || conflictCount != 1 {
		t.Fatalf("concurrency invariant failed: expected exactly 1 Created and 1 Conflict, got %d created and %d conflicts", successCount, conflictCount)
	}
}

func TestTenantIsolation(t *testing.T) {
	router, db, _ := setupTestApp(t)
	defer db.Close()

	// Tenant A
	suffixA := uuid.NewString()[:8]
	recA := doJSON(t, router, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"email":             fmt.Sprintf("tenant_a_%s@plantops.local", suffixA),
		"password":          "PassTenantA123!",
		"full_name":         "Owner A",
		"organization_name": "Org A " + suffixA,
		"facility_name":     "Facility A",
		"facility_code":     "FAC-A",
	}, "")
	var resA struct {
		Token        string `json:"token"`
		Organization struct {
			ID string `json:"id"`
		} `json:"organization"`
		Facility struct {
			ID string `json:"id"`
		} `json:"facility"`
	}
	_ = json.Unmarshal(recA.Body.Bytes(), &resA)

	// Create asset in Facility A
	recAssetA := doJSON(t, router, http.MethodPost, fmt.Sprintf("/api/v1/facilities/%s/assets", resA.Facility.ID), map[string]any{
		"asset_code": "SECRET-A",
		"name":       "Confidential Machine A",
	}, resA.Token)
	var assetA struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(recAssetA.Body.Bytes(), &assetA)

	// Tenant B
	suffixB := uuid.NewString()[:8]
	recB := doJSON(t, router, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"email":             fmt.Sprintf("tenant_b_%s@plantops.local", suffixB),
		"password":          "PassTenantB123!",
		"full_name":         "Owner B",
		"organization_name": "Org B " + suffixB,
		"facility_name":     "Facility B",
		"facility_code":     "FAC-B",
	}, "")
	var resB struct {
		Token string `json:"token"`
		User  struct {
			ID string `json:"id"`
		} `json:"user"`
	}
	_ = json.Unmarshal(recB.Body.Bytes(), &resB)

	// Create Work Order + Note in Tenant A
	recWOA := doJSON(t, router, http.MethodPost, fmt.Sprintf("/api/v1/facilities/%s/work-orders", resA.Facility.ID), map[string]any{
		"asset_id": assetA.ID,
		"title":    "Private WO A",
		"priority": "normal",
	}, resA.Token)
	var woA struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(recWOA.Body.Bytes(), &woA)
	_ = doJSON(t, router, http.MethodPost, fmt.Sprintf("/api/v1/facilities/%s/work-orders/%s/notes", resA.Facility.ID, woA.ID), map[string]any{
		"note": "Tenant A secret note",
	}, resA.Token)

	// Tenant B tries to read Org A: MUST BE FORBIDDEN (403)
	crossOrgRec := doJSON(t, router, http.MethodGet, fmt.Sprintf("/api/v1/organizations/%s", resA.Organization.ID), nil, resB.Token)
	if crossOrgRec.Code != http.StatusForbidden {
		t.Errorf("tenant isolation broken: tenant B accessed Org A with code %d", crossOrgRec.Code)
	}

	// Tenant B tries to read Facility A assets: MUST BE FORBIDDEN (403)
	crossFacRec := doJSON(t, router, http.MethodGet, fmt.Sprintf("/api/v1/facilities/%s/assets", resA.Facility.ID), nil, resB.Token)
	if crossFacRec.Code != http.StatusForbidden {
		t.Errorf("tenant isolation broken: tenant B accessed Facility A with code %d", crossFacRec.Code)
	}

	// Tenant B tries to read Asset A directly: MUST BE FORBIDDEN or NOT FOUND (403/404)
	crossAssetRec := doJSON(t, router, http.MethodGet, fmt.Sprintf("/api/v1/facilities/%s/assets/%s", resA.Facility.ID, assetA.ID), nil, resB.Token)
	if crossAssetRec.Code != http.StatusForbidden && crossAssetRec.Code != http.StatusNotFound {
		t.Errorf("broken object level authorization: tenant B accessed Asset A with code %d", crossAssetRec.Code)
	}

	// Tenant B tries to read/add notes on Tenant A's work order: MUST BE FORBIDDEN (403)
	crossNotesGet := doJSON(t, router, http.MethodGet, fmt.Sprintf("/api/v1/facilities/%s/work-orders/%s/notes", resA.Facility.ID, woA.ID), nil, resB.Token)
	if crossNotesGet.Code != http.StatusForbidden {
		t.Errorf("IDOR: tenant B read Tenant A work order notes with code %d", crossNotesGet.Code)
	}
	crossNotesPost := doJSON(t, router, http.MethodPost, fmt.Sprintf("/api/v1/facilities/%s/work-orders/%s/notes", resA.Facility.ID, woA.ID), map[string]any{
		"note": "injected",
	}, resB.Token)
	if crossNotesPost.Code != http.StatusForbidden {
		t.Errorf("IDOR: tenant B added note to Tenant A work order with code %d", crossNotesPost.Code)
	}

	// Tenant B tries to read Tenant A's work order notes via Facility B URL: MUST BE NOT FOUND (404)
	var facB struct {
		Facility struct {
			ID string `json:"id"`
		} `json:"facility"`
	}
	_ = json.Unmarshal(recB.Body.Bytes(), &facB)
	spoofedFacNotes := doJSON(t, router, http.MethodGet, fmt.Sprintf("/api/v1/facilities/%s/work-orders/%s/notes", facB.Facility.ID, woA.ID), nil, resB.Token)
	if spoofedFacNotes.Code != http.StatusNotFound {
		t.Errorf("IDOR: tenant B read Tenant A work order notes via Facility B with code %d", spoofedFacNotes.Code)
	}

	// Tenant A tries to assign its work order to Tenant B's user: MUST BE REJECTED (400)
	crossAssign := doJSON(t, router, http.MethodPost, fmt.Sprintf("/api/v1/facilities/%s/work-orders/%s/assign", resA.Facility.ID, woA.ID), map[string]any{
		"technician_id": resB.User.ID,
	}, resA.Token)
	if crossAssign.Code != http.StatusBadRequest {
		t.Errorf("expected 400 rejecting cross-tenant technician assignment, got %d: %s", crossAssign.Code, crossAssign.Body.String())
	}
}

func TestIdempotencyKeyReplay(t *testing.T) {
	router, db, _ := setupTestApp(t)
	defer db.Close()

	suffix := uuid.NewString()[:8]
	rec := doJSON(t, router, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"email":             fmt.Sprintf("idem_%s@plantops.local", suffix),
		"password":          "IdemPass123!",
		"full_name":         "Operator Idem",
		"organization_name": "Idem Plant " + suffix,
		"facility_name":     "Facility Idem",
		"facility_code":     "IDM-" + suffix,
	}, "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("failed to register: %s", rec.Body.String())
	}

	var regRes struct {
		Token    string `json:"token"`
		Facility struct {
			ID string `json:"id"`
		} `json:"facility"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &regRes)

	// Create Asset
	recAst := doJSON(t, router, http.MethodPost, fmt.Sprintf("/api/v1/facilities/%s/assets", regRes.Facility.ID), map[string]any{
		"asset_code": "IDM-PRESS-01",
		"name":       "Idem Press",
		"asset_type": "press",
	}, regRes.Token)
	var ast struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(recAst.Body.Bytes(), &ast)

	payload, _ := json.Marshal(map[string]any{
		"asset_id":    ast.ID,
		"category":    "mechanical",
		"description": "Flaky Wi-Fi retry test",
	})

	idemKey := "req-" + uuid.NewString()
	url := fmt.Sprintf("/api/v1/facilities/%s/downtime-events", regRes.Facility.ID)

	// First request
	req1 := httptest.NewRequest(http.MethodPost, url, bytes.NewReader(payload))
	req1.Header.Set("Content-Type", "application/json")
	req1.Header.Set("Authorization", "Bearer "+regRes.Token)
	req1.Header.Set("Idempotency-Key", idemKey)
	rec1 := httptest.NewRecorder()
	router.ServeHTTP(rec1, req1)

	if rec1.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created on first request, got %d: %s", rec1.Code, rec1.Body.String())
	}

	// Second request (retry with same Idempotency-Key)
	req2 := httptest.NewRequest(http.MethodPost, url, bytes.NewReader(payload))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("Authorization", "Bearer "+regRes.Token)
	req2.Header.Set("Idempotency-Key", idemKey)
	rec2 := httptest.NewRecorder()
	router.ServeHTTP(rec2, req2)

	if rec2.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created replayed on retry, got %d: %s", rec2.Code, rec2.Body.String())
	}
	if rec2.Header().Get("Idempotent-Replayed") != "true" {
		t.Errorf("expected Idempotent-Replayed: true header")
	}
	if rec1.Body.String() != rec2.Body.String() {
		t.Errorf("replayed body mismatch: %s vs %s", rec1.Body.String(), rec2.Body.String())
	}
}

func TestTransactionalOutboxAndWorkerDelivery(t *testing.T) {
	router, db, _ := setupTestApp(t)
	defer db.Close()

	var mu sync.Mutex
	var receivedType string
	webhookSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		receivedType = r.Header.Get("X-PlantOps-Event-Type")
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer webhookSrv.Close()

	suffix := uuid.NewString()[:8]
	rec := doJSON(t, router, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"email":             fmt.Sprintf("outbox_%s@plantops.local", suffix),
		"password":          "OutboxPass123!",
		"full_name":         "Worker Tester",
		"organization_name": "Outbox Plant " + suffix,
		"facility_name":     "Facility Outbox",
		"facility_code":     "OBX-" + suffix,
	}, "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("failed to register: %s", rec.Body.String())
	}

	var regRes struct {
		Token    string `json:"token"`
		Facility struct {
			ID string `json:"id"`
		} `json:"facility"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &regRes)

	recAst := doJSON(t, router, http.MethodPost, fmt.Sprintf("/api/v1/facilities/%s/assets", regRes.Facility.ID), map[string]any{
		"asset_code": "OBX-CNC-01",
		"name":       "Outbox CNC",
		"asset_type": "cnc",
	}, regRes.Token)
	var ast struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(recAst.Body.Bytes(), &ast)

	// Reporting downtime atomically writes a downtime.reported outbox event
	recDT := doJSON(t, router, http.MethodPost, fmt.Sprintf("/api/v1/facilities/%s/downtime-events", regRes.Facility.ID), map[string]any{
		"asset_id":    ast.ID,
		"category":    "electrical",
		"description": "Servo drive fault",
	}, regRes.Token)
	if recDT.Code != http.StatusCreated {
		t.Fatalf("failed to report downtime: %s", recDT.Body.String())
	}

	// Process pending outbox batch via worker
	proc := worker.NewProcessor(generated.New(db.Pool), observability.NewDiscardLogger(), webhookSrv.URL)
	if err := proc.ProcessBatch(context.Background()); err != nil {
		t.Fatalf("ProcessBatch failed: %v", err)
	}

	mu.Lock()
	gotType := receivedType
	mu.Unlock()
	if gotType != "downtime.reported" {
		t.Errorf("expected webhook event type downtime.reported, got %q", gotType)
	}
}

func TestReadPoolFallbackAndOrgTxCursor(t *testing.T) {
	_, db, _ := setupTestApp(t)
	defer db.Close()

	if db.ReadPoolOrPrimary() != db.Pool {
		t.Fatalf("expected ReadPoolOrPrimary to fall back to primary Pool when DATABASE_READ_URL is unset")
	}

	orgID := uuid.New()
	err := db.RunInOrgTx(context.Background(), orgID, func(tx pgx.Tx) error {
		qtx := generated.New(tx)
		_, err := qtx.ListAuditLogsCursor(context.Background(), generated.ListAuditLogsCursorParams{
			OrganizationID: pgtype.UUID{Bytes: orgID, Valid: true},
			Limit:          10,
		})
		return err
	})
	if err != nil {
		t.Fatalf("RunInOrgTx + ListAuditLogsCursor failed: %v", err)
	}
}
