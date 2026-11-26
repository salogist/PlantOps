package database

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/plantops/plantops/internal/config"
)

type DB struct {
	Pool     *pgxpool.Pool
	ReadPool *pgxpool.Pool
}

func Connect(ctx context.Context, cfg *config.Config) (*DB, error) {
	poolConfig, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("parsing db config: %w", err)
	}

	poolConfig.MaxConns = cfg.DatabaseMaxConns
	poolConfig.MinConns = cfg.DatabaseMinConns
	poolConfig.MaxConnIdleTime = cfg.DatabaseMaxIdleTime
	poolConfig.MaxConnLifetime = cfg.DatabaseMaxLifetime

	ctxTimeout, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctxTimeout, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("creating db pool: %w", err)
	}

	if err := pool.Ping(ctxTimeout); err != nil {
		pool.Close()
		return nil, fmt.Errorf("pinging db: %w", err)
	}

	db := &DB{Pool: pool}

	if cfg.DatabaseReadURL != "" {
		readCfg, err := pgxpool.ParseConfig(cfg.DatabaseReadURL)
		if err != nil {
			slog.Warn("invalid DATABASE_READ_URL, falling back to primary pool", slog.String("error", err.Error()))
		} else {
			readCfg.MaxConns = cfg.DatabaseMaxConns
			readCfg.MinConns = cfg.DatabaseMinConns
			readCfg.MaxConnIdleTime = cfg.DatabaseMaxIdleTime
			readCfg.MaxConnLifetime = cfg.DatabaseMaxLifetime
			if rPool, err := pgxpool.NewWithConfig(ctxTimeout, readCfg); err == nil {
				if pingErr := rPool.Ping(ctxTimeout); pingErr == nil {
					db.ReadPool = rPool
					slog.Info("connected to PostgreSQL read replica")
				} else {
					rPool.Close()
					slog.Warn("read replica unreachable, falling back to primary pool", slog.String("error", pingErr.Error()))
				}
			}
		}
	}

	return db, nil
}

func (db *DB) ReadPoolOrPrimary() *pgxpool.Pool {
	if db.ReadPool != nil {
		return db.ReadPool
	}
	return db.Pool
}

func (db *DB) Close() {
	if db.ReadPool != nil {
		db.ReadPool.Close()
	}
	if db.Pool != nil {
		db.Pool.Close()
	}
}

func (db *DB) Ping(ctx context.Context) error {
	return db.Pool.Ping(ctx)
}

func (db *DB) RunInTx(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}

	defer func() {
		_ = tx.Rollback(ctx)
	}()

	if err := fn(tx); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}

	return nil
}

// RunInOrgTx runs fn inside a PostgreSQL transaction scoped to orgID via RLS session setting.
func (db *DB) RunInOrgTx(ctx context.Context, orgID uuid.UUID, fn func(pgx.Tx) error) error {
	return db.RunInTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT set_config('app.current_org_id', $1, true)", orgID.String()); err != nil {
			return fmt.Errorf("setting RLS org context: %w", err)
		}
		return fn(tx)
	})
}
