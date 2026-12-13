package database

import (
	"context"
	"errors"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	migratepostgres "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"

	embeddedmigrations "github.com/andreyaici3/forex-qfa-3/internal/migrations"
)

const migrationsPath = "."

// Migrate applies every pending embedded migration against the given pool.
// It is safe to run on startup: a database that is already up to date is a
// no-op.
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	source, err := iofs.New(embeddedmigrations.Files, migrationsPath)
	if err != nil {
		return fmt.Errorf("load embedded migrations: %w", err)
	}

	// Closing the returned *sql.DB does not close the pgxpool.Pool.
	db := stdlib.OpenDBFromPool(pool)

	driver, err := migratepostgres.WithInstance(db, &migratepostgres.Config{})
	if err != nil {
		db.Close()

		return fmt.Errorf("create migration driver: %w", err)
	}

	migrator, err := migrate.NewWithInstance("iofs", source, "postgres", driver)
	if err != nil {
		db.Close()

		return fmt.Errorf("create migrator: %w", err)
	}

	// migrator.Close releases the connection held by the driver before
	// closing the *sql.DB. Closing the DB first would block until that
	// connection is returned, which never happens while the driver lives.
	defer func() {
		_, _ = migrator.Close()
	}()

	if err := migrator.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("apply migrations: %w", err)
	}

	return nil
}
