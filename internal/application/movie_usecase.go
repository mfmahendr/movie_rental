package application

import (
	"context"

	"github.com/mfmahendr/movie_rental/internal/application/response"
)

type MovieUsecase interface {
	GetAllNamesAndIDs(context.Context) ([]response.MovieName, error)
}
