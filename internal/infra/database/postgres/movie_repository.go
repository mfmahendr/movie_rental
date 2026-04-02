package postgres

import (
	"context"
	"errors"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mfmahendr/movie_rental/internal/domain/entity"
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

func (r *MovieRepository) GetAllNamesAndIDs(ctx context.Context) ([]entity.Movie, error) {
	q := "SELECT id, movie_name FROM movies"

	db := getDB(ctx, r.pool)
	rows, err := db.Query(ctx, q)
	if err != nil {
		log.Println("Query Error: ", err)
		return nil, database.ErrDBFailedQuery
	}
	defer rows.Close()

	var movies []entity.Movie
	for rows.Next() {
		var c entity.Movie
		if err := rows.Scan(&c.ID, &c.MovieName); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, database.ErrNotFound
			}
			log.Println("Scan Error: ", err)
			return nil, database.ErrDBFailedQuery
		}
		movies = append(movies, c)
	}
	if err := rows.Err(); err != nil {
		log.Println("Rows Error: ", err)
		return nil, database.ErrDBFailedQuery
	}
	return movies, nil
}
