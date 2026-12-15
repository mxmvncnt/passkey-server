package database

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"passkey-server/utils/logger"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// RunMigrations applies all pending goose SQL migrations against the database pool.
func RunMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	fsys, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		return fmt.Errorf("create migrations sub-fs: %w", err)
	}

	db := stdlib.OpenDBFromPool(pool)
	defer db.Close()

	provider, err := goose.NewProvider(goose.DialectPostgres, db, fsys)
	if err != nil {
		return fmt.Errorf("create goose provider: %w", err)
	}

	results, err := provider.Up(ctx)
	if err != nil {
		return fmt.Errorf("apply database migrations: %w", err)
	}

	if len(results) == 0 {
		logger.Info("Database migrations are up to date")
		return nil
	}

	for _, r := range results {
		logger.Infof("Applied migration %s (%s)", r.Source.Path, r.Duration)
	}
	return nil
}
