package postgres

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mfmahendr/movie_rental/internal/domain/entity"
	"github.com/mfmahendr/movie_rental/internal/infra/database"
)

type RentRepository struct {
	pool *pgxpool.Pool
}

func NewRentRepository(db *pgxpool.Pool) *RentRepository {
	return &RentRepository{db}
}

func (r *RentRepository) RentMovie(ctx context.Context, rent *entity.Rent) error {
	db := getDB(ctx, r.pool)
	_, err := db.Exec(ctx, "INSERT INTO rent(customer_id, movie_id) VALUES($1, $2)", rent.CustomerID, rent.MovieID)
	if err != nil {
		return database.ErrDBFailedRent
	}

	return nil
}

func (r *RentRepository) ListRentDetails(ctx context.Context, limit, offset int) ([]entity.RentList, error) {
	q := `SELECT concat(c.first_name, ' ', c.last_name) as full_name,
			c.physical_address,
			m.movie_name,
			s.salutation_type
			from customers c
			join salutation s on s.id = c.salutation_id
			join rent r on r.customer_id = c.id
			join movies m on r.movie_id = m.id
			order by c.first_name
			LIMIT $1 OFFSET $2;`
	rows, err := getDB(ctx, r.pool).Query(ctx, q, limit, offset)
	if err != nil {
		log.Println("Query Error: ", err)
		return nil, database.ErrListRentDetail
	}
	defer rows.Close()

	rentList := make([]entity.RentList, 0, 1)
	for rows.Next() {
		var rentDetail entity.RentList
		if err := rows.Scan(&rentDetail.FullName, &rentDetail.PhysicalAddress, &rentDetail.MovieName, &rentDetail.SalutationType); err != nil {
			log.Println("Query Error: ", err)
		}
		rentList = append(rentList, rentDetail)
	}

	if len(rentList) == 0 {
		return nil, database.ErrRentedMovieNotFound
	}

	return rentList, nil
}
