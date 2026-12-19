package httpapi

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/plantops/plantops/db/generated"
	"github.com/plantops/plantops/internal/analytics"
	"github.com/plantops/plantops/internal/asset"
	"github.com/plantops/plantops/internal/auth"
	"github.com/plantops/plantops/internal/config"
	"github.com/plantops/plantops/internal/downtime"
	"github.com/plantops/plantops/internal/facility"
	"github.com/plantops/plantops/internal/httpapi/handlers"
	appMiddleware "github.com/plantops/plantops/internal/httpapi/middleware"
	"github.com/plantops/plantops/internal/organization"
	"github.com/plantops/plantops/internal/platform/audit"
	"github.com/plantops/plantops/internal/platform/cache"
	"github.com/plantops/plantops/internal/platform/database"
	"github.com/plantops/plantops/internal/platform/events"
	"github.com/plantops/plantops/internal/platform/observability"
	"github.com/plantops/plantops/internal/platform/ratelimit"
	"github.com/plantops/plantops/internal/scheduling"
	"github.com/plantops/plantops/internal/workorder"
)

type RouterDependencies struct {
	Config      *config.Config
	DB          *database.DB
	Queries     *generated.Queries
	Logger      *slog.Logger
	Metrics     *observability.Metrics
	RateLimiter ratelimit.RateLimiter
	Cache       cache.Cache
}

func NewRouter(deps RouterDependencies) http.Handler {
	r := chi.NewRouter()

	// Global Middlewares
	r.Use(appMiddleware.RequestID)
	if deps.Config.TrustProxy {
		r.Use(middleware.RealIP)
	}
	r.Use(appMiddleware.Logger(deps.Logger, deps.Metrics))
	r.Use(appMiddleware.Recoverer(deps.Logger))
	r.Use(appMiddleware.BodyLimit(deps.Config.MaxRequestBodyBytes))
	r.Use(appMiddleware.CORS(deps.Config.AllowedOrigins))

	// Services
	auditRecorder := audit.NewRecorder(deps.Queries)
	authService := auth.NewService(deps.DB, deps.Queries, auditRecorder, deps.Config)
	orgService := organization.NewService(deps.Queries, auditRecorder)
	facService := facility.NewService(deps.Queries, auditRecorder)
	assetService := asset.NewService(deps.Queries, auditRecorder)
	dtService := downtime.NewService(deps.DB, deps.Queries, auditRecorder)
	woService := workorder.NewService(deps.DB, deps.Queries, auditRecorder)
	schedService := scheduling.NewService(deps.Queries, auditRecorder)
	readQueries := deps.Queries
	if deps.DB != nil {
		readQueries = generated.New(deps.DB.ReadPoolOrPrimary())
	}
	analyticsService := analytics.NewService(readQueries)

	eventBroker := events.NewBroker()

	// Handlers
	healthHandler := handlers.NewHealthHandler(deps.DB)
	authHandler := handlers.NewAuthHandler(authService, deps.Config)
	orgHandler := handlers.NewOrganizationHandler(orgService, deps.Queries)
	facHandler := handlers.NewFacilityHandler(facService, deps.Queries)
	assetHandler := handlers.NewAssetHandler(assetService, deps.Queries)
	dtHandler := handlers.NewDowntimeHandler(dtService, deps.Queries, eventBroker)
	woHandler := handlers.NewWorkOrderHandler(woService, deps.Queries)
	schedHandler := handlers.NewSchedulingHandler(schedService, deps.Queries)
	analyticsHandler := handlers.NewAnalyticsHandler(analyticsService, deps.Queries)
	eventsHandler := handlers.NewEventsHandler(eventBroker, deps.Queries)
	docsHandler := handlers.NewDocsHandler()

	// Auth Middleware
	authMiddleware := appMiddleware.NewAuthMiddleware(authService, deps.Config.SessionCookieName)

	// Infrastructure & Documentation Endpoints
	r.Get("/health", healthHandler.Health)
	r.Get("/ready", healthHandler.Ready)
	r.Get("/openapi.yaml", docsHandler.OpenAPISpec)
	r.Get("/docs", docsHandler.ScalarDocs)
	r.Get("/docs/swagger", docsHandler.SwaggerDocs)
	r.Get("/swagger", docsHandler.SwaggerDocs)
	if deps.Metrics != nil {
		r.Get("/metrics", deps.Metrics.Handler())
	}

	// API v1 Routes
	r.Route("/api/v1", func(v1 chi.Router) {
		// Public Auth routes (rate-limited)
		v1.Group(func(pub chi.Router) {
			if deps.RateLimiter != nil {
				pub.Use(appMiddleware.RateLimit(deps.RateLimiter))
			}
			pub.Post("/auth/register", authHandler.Register)
			pub.Post("/auth/login", authHandler.Login)
		})

		// Authenticated Routes
		v1.Group(func(auth chi.Router) {
			auth.Use(authMiddleware.Authenticate)

			// Auth session management
			auth.Post("/auth/logout", authHandler.Logout)
			auth.Get("/auth/me", authHandler.Me)

			// Organizations
			auth.Get("/organizations", orgHandler.List)
			auth.Get("/organizations/{orgID}", orgHandler.Get)
			auth.Patch("/organizations/{orgID}", orgHandler.Update)
			auth.Get("/organizations/{orgID}/members", orgHandler.ListMembers)
			auth.Post("/organizations/{orgID}/members", orgHandler.AddMember)
			auth.Patch("/organizations/{orgID}/members/{userID}", orgHandler.UpdateMember)
			auth.Get("/organizations/{orgID}/audit-logs", orgHandler.ListAuditLogs)
			auth.Get("/organizations/{orgID}/outbox-events", orgHandler.ListOutboxEvents)

			// Facilities
			auth.Get("/organizations/{orgID}/facilities", facHandler.List)
			auth.Post("/organizations/{orgID}/facilities", facHandler.Create)
			auth.Get("/facilities/{facilityID}", facHandler.Get)
			auth.Get("/facilities/{facilityID}/production-lines", facHandler.ListProductionLines)
			auth.Post("/facilities/{facilityID}/production-lines", facHandler.CreateProductionLine)

			// Assets
			auth.Get("/facilities/{facilityID}/assets", assetHandler.List)
			auth.Post("/facilities/{facilityID}/assets", assetHandler.Create)
			auth.Get("/facilities/{facilityID}/assets/{assetID}", assetHandler.Get)
			auth.Get("/facilities/{facilityID}/assets/{assetID}/qr", assetHandler.QRCode)
			auth.Post("/facilities/{facilityID}/assets/{assetID}/retire", assetHandler.Retire)

			// Live Events (SSE)
			auth.Get("/facilities/{facilityID}/events/stream", eventsHandler.Stream)

			// Downtime Events
			idem := deps.Cache
			if idem == nil {
				idem = cache.NewMemoryCache()
			}
			idemMW := appMiddleware.Idempotency(idem, 24*time.Hour)

			auth.Get("/facilities/{facilityID}/downtime-events", dtHandler.List)
			auth.With(idemMW).Post("/facilities/{facilityID}/downtime-events", dtHandler.Report)
			auth.Get("/facilities/{facilityID}/downtime-events/{eventID}", dtHandler.Get)
			auth.Post("/facilities/{facilityID}/downtime-events/{eventID}/resolve", dtHandler.Resolve)
			auth.Post("/facilities/{facilityID}/downtime-events/{eventID}/cancel", dtHandler.Cancel)

			// Work Orders & Maintenance
			auth.Get("/facilities/{facilityID}/work-orders", woHandler.List)
			auth.With(idemMW).Post("/facilities/{facilityID}/work-orders", woHandler.Create)
			auth.Get("/facilities/{facilityID}/work-orders/{workOrderID}", woHandler.Get)
			auth.Patch("/facilities/{facilityID}/work-orders/{workOrderID}/status", woHandler.UpdateStatus)
			auth.Post("/facilities/{facilityID}/work-orders/{workOrderID}/assign", woHandler.Assign)
			auth.Post("/facilities/{facilityID}/work-orders/{workOrderID}/complete", woHandler.Complete)
			auth.Get("/facilities/{facilityID}/work-orders/{workOrderID}/notes", woHandler.ListNotes)
			auth.Post("/facilities/{facilityID}/work-orders/{workOrderID}/notes", woHandler.AddNote)
			auth.Get("/facilities/{facilityID}/schedules", woHandler.ListSchedules)
			auth.Post("/facilities/{facilityID}/schedules", woHandler.CreateSchedule)

			// Scheduling & Energy Windows
			auth.Get("/facilities/{facilityID}/shifts", schedHandler.ListShifts)
			auth.Post("/facilities/{facilityID}/shifts", schedHandler.CreateShift)
			auth.Get("/facilities/{facilityID}/energy-windows", schedHandler.ListEnergyWindows)
			auth.Post("/facilities/{facilityID}/energy-windows", schedHandler.CreateEnergyWindow)
			auth.Delete("/facilities/{facilityID}/energy-windows/{windowID}", schedHandler.DeleteEnergyWindow)
			auth.Get("/facilities/{facilityID}/calendar", schedHandler.GetCalendar)

			// Analytics & Reporting
			auth.Get("/facilities/{facilityID}/analytics/downtime-summary", analyticsHandler.DowntimeSummary)
			auth.Get("/facilities/{facilityID}/analytics/by-category", analyticsHandler.ByCategory)
			auth.Get("/facilities/{facilityID}/analytics/top-assets", analyticsHandler.TopAssets)
			auth.Get("/facilities/{facilityID}/analytics/work-orders", analyticsHandler.WorkOrders)
			auth.Get("/facilities/{facilityID}/analytics/export", analyticsHandler.ExportCSV)
		})
	})

	return r
}
