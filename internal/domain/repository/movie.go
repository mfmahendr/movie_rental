package repository

import (
	"context"

	"github.com/mfmahendr/movie_rental/internal/domain/entity"
)

type MovieRepository interface {
	Exist(context.Context, int) (bool, error)
	GetAllNamesAndIDs(context.Context) ([]entity.Movie, error)
}
