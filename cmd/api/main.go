package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/plantops/plantops/db/generated"
	"github.com/plantops/plantops/internal/config"
	"github.com/plantops/plantops/internal/httpapi"
	"github.com/plantops/plantops/internal/platform/database"
	"github.com/plantops/plantops/internal/platform/observability"
	"github.com/plantops/plantops/internal/platform/ratelimit"
)

func main() {
	// 1. Load and validate configuration
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "FATAL: configuration error: %v\n", err)
		os.Exit(1)
	}

	// 2. Initialize structured logging
	isProd := cfg.Environment == "production"
	logger := observability.NewLogger(cfg.LogLevel, isProd)
	slog.SetDefault(logger)

	logger.Info("starting PlantOps API service",
		slog.String("env", cfg.Environment),
		slog.Int("port", cfg.Port),
	)

	// 3. Initialize OpenTelemetry tracing & connect to PostgreSQL
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	shutdownTracing, err := observability.InitTracing(ctx, "plantops-api", cfg.Environment)
	if err != nil {
		logger.Warn("failed to initialize OpenTelemetry tracing, continuing without remote export", slog.String("error", err.Error()))
	} else {
		defer func() {
			shutCtx, shutCancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer shutCancel()
			_ = shutdownTracing(shutCtx)
		}()
	}

	db, err := database.Connect(ctx, cfg)
	if err != nil {
		logger.Error("failed to connect to database", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer db.Close()
	logger.Info("connected to PostgreSQL successfully")

	// 4. Initialize metrics & rate limiter
	metrics := observability.NewMetrics()
	metrics.SetDBPoolStatProvider(func() observability.DBPoolStat {
		s := db.Pool.Stat()
		return observability.DBPoolStat{
			AcquiredConns: s.AcquiredConns(),
			IdleConns:     s.IdleConns(),
			TotalConns:    s.TotalConns(),
			MaxConns:      s.MaxConns(),
		}
	})
	limiter := ratelimit.NewLimiter(cfg.RateLimitRequestsPerMin, 1*time.Minute)

	// 5. Initialize SQL queries and HTTP router
	queries := generated.New(db.Pool)
	router := httpapi.NewRouter(httpapi.RouterDependencies{
		Config:      cfg,
		DB:          db,
		Queries:     queries,
		Logger:      logger,
		Metrics:     metrics,
		RateLimiter: limiter,
	})

	// 6. Setup HTTP server with explicit safe timeouts
	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Port),
		Handler:           router,
		ReadHeaderTimeout: cfg.ServerReadTimeout,
		ReadTimeout:       cfg.ServerReadTimeout,
		WriteTimeout:      cfg.ServerWriteTimeout,
		IdleTimeout:       cfg.ServerIdleTimeout,
	}

	// 7. Run server in background goroutine
	serverErrors := make(chan error, 1)
	go func() {
		logger.Info("HTTP server listening", slog.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	// 8. Graceful shutdown on SIGINT / SIGTERM
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		logger.Error("server failed", slog.String("error", err.Error()))
		os.Exit(1)
	case sig := <-shutdown:
		logger.Info("shutdown signal received", slog.String("signal", sig.String()))

		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer shutdownCancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			logger.Error("server forced to shutdown", slog.String("error", err.Error()))
			_ = srv.Close()
			os.Exit(1)
		}
		logger.Info("server exited gracefully")
	}
}
