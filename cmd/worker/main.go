package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/plantops/plantops/db/generated"
	"github.com/plantops/plantops/internal/config"
	"github.com/plantops/plantops/internal/platform/database"
	"github.com/plantops/plantops/internal/platform/observability"
	"github.com/plantops/plantops/internal/worker"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load configuration", slog.String("error", err.Error()))
		os.Exit(1)
	}

	isProd := cfg.Environment == "production"
	logger := observability.NewLogger(cfg.LogLevel, isProd)
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := database.Connect(ctx, cfg)
	if err != nil {
		logger.Error("worker failed to connect to database", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer db.Close()

	webhookURL := os.Getenv("WEBHOOK_URL")
	queries := generated.New(db.Pool)
	processor := worker.NewProcessor(queries, logger, webhookURL)

	if err := processor.Run(ctx); err != nil {
		logger.Error("worker exited with error", slog.String("error", err.Error()))
		os.Exit(1)
	}
}
