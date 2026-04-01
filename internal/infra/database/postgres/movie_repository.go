package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mfmahendr/movie_rental/internal/infra/database"
)

type MovieRepository struct {
	pool *pgxpool.Pool
}

func NewMovieRepository(pool *pgxpool.Pool) *MovieRepository {
	return &MovieRepository{pool}
}

func (r *MovieRepository) Exist(ctx context.Context, id int) (bool, error) {
	q := "SELECT id FROM movies WHERE id = $1"

	db := getDB(ctx, r.pool)
	row, err := db.Query(ctx, q, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, database.ErrNotFound
		}
		return false, err
	}
	defer row.Close()
	return true, nil
}
