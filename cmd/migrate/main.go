package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/plantops/plantops/internal/config"
	"github.com/pressly/goose/v3"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "FATAL: config error: %v\n", err)
		os.Exit(1)
	}

	command := "up"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}

	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "FATAL: opening database: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := goose.SetDialect("postgres"); err != nil {
		fmt.Fprintf(os.Stderr, "FATAL: setting dialect: %v\n", err)
		os.Exit(1)
	}

	migrationsDir := "db/migrations"
	ctx := context.Background()

	switch command {
	case "up":
		if err := goose.UpContext(ctx, db, migrationsDir); err != nil {
			fmt.Fprintf(os.Stderr, "migration up error: %v\n", err)
			os.Exit(1)
		}
	case "down":
		if err := goose.DownContext(ctx, db, migrationsDir); err != nil {
			fmt.Fprintf(os.Stderr, "migration down error: %v\n", err)
			os.Exit(1)
		}
	case "status":
		if err := goose.StatusContext(ctx, db, migrationsDir); err != nil {
			fmt.Fprintf(os.Stderr, "migration status error: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s (expected up, down, status)\n", command)
		os.Exit(1)
	}

	fmt.Println("Migration command completed successfully")
}
