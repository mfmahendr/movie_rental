package repository

import (
	"context"

	"github.com/mfmahendr/movie_rental/internal/domain/entity"
)

type RentRepository interface {
	RentMovie(context.Context, entity.Rent) error
	ListRentDetails(context.Context) ([]entity.Rent, error)
}