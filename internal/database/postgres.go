package database

import (
	"context"
	"fmt"

	"github.com/andreyaici3/forex-qfa-3/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

func DSNName(cfg *config.Database) string {
	str := fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.User,
		cfg.Pass,
		cfg.Host,
		cfg.Port,
		cfg.Name,
		cfg.SSLMode,
	)

	return str
}

func NewPostgresPool(
	ctx context.Context,
	cfg *config.Database,
) (*pgxpool.Pool, error) {
	dsn := DSNName(cfg)

	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf(
			"parse database configuration: %w",
			err,
		)
	}

	poolConfig.MaxConns = cfg.MaxConns
	poolConfig.MinConns = cfg.MinConns

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf(
			"create postgres connection pool: %w",
			err,
		)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()

		return nil, fmt.Errorf(
			"ping postgres: %w",
			err,
		)
	}

	return pool, nil

}
