package application

import (
	"context"

	"github.com/mfmahendr/movie_rental/internal/application/response"
)

type CustomerUsecase interface {
	GetAllNamesAndIDs(ctx context.Context) ([]response.CustomerName, error)
}
