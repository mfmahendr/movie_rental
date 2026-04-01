package repository

import (
	"context"

	"github.com/mfmahendr/movie_rental/internal/domain/entity"
)

type RentRepository interface {
	RentMovie(ctx context.Context, newRent *entity.Rent) error
	ListRentDetails(ctx context.Context, limit, offset int) ([]entity.RentList, error)
}