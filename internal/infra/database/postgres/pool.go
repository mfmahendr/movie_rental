package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mfmahendr/movie_rental/internal/config"
	"github.com/mfmahendr/movie_rental/internal/infra/database"
)

func NewPoolConnection(ctx context.Context, cfg config.PostgresConfig) (*pgxpool.Pool, error) {
	connStr := fmt.Sprintf("postgres://%s:%s@%s:%d/%s", cfg.DbUser, cfg.DbPassword, cfg.Host, cfg.Port, cfg.DbName)
	
	pool, err := pgxpool.New(ctx, connStr)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", database.ErrDBConnect, err)
	}

	if err = pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("%s: %w", database.ErrDBPing, err)
	}

	return pool, nil
}