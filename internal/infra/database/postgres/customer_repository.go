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

type CustomerRepository struct {
	pool *pgxpool.Pool
}

func NewCustomerRepository(pool *pgxpool.Pool) *CustomerRepository {
	return &CustomerRepository{pool}
}

func (r *CustomerRepository) Exist(ctx context.Context, id int) (bool, error) {
	q := "SELECT id FROM customers WHERE id = $1"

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

func (r *CustomerRepository) GetAllNamesAndIDs(ctx context.Context) ([]entity.CustomerSimple, error) {
	q := "SELECT id, concat(first_name, ' ', last_name) as full_name FROM customers"

	db := getDB(ctx, r.pool)
	rows, err := db.Query(ctx, q)
	if err != nil {
		log.Println("Query Error: ", err)
		return nil, database.ErrDBFailedQuery
	}
	defer rows.Close()

	var customers []entity.CustomerSimple
	for rows.Next() {
		var c entity.CustomerSimple
		if err := rows.Scan(&c.ID, &c.FullName); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, database.ErrNotFound
			}
			log.Println("Scan Error: ", err)
			return nil, database.ErrDBFailedQuery
		}
		customers = append(customers, c)
	}
	if err := rows.Err(); err != nil {
		log.Println("Rows Error: ", err)
		return nil, database.ErrDBFailedQuery
	}
	return customers, nil
}
