package repository

import (
	"context"

	"github.com/mfmahendr/movie_rental/internal/domain/entity"
)

type CustomerRepository interface {
	Exist(context.Context, int) (bool, error)
	GetAllNamesAndIDs(context.Context) ([]entity.CustomerSimple, error)
}
