package application

import (
	"context"

	"github.com/mfmahendr/movie_rental/internal/application/request"
	"github.com/mfmahendr/movie_rental/internal/application/response"
)

type RentUsecase interface {
	RentMovie(ctx context.Context, req request.RentMovieRequest) error
	ListRentDetails(ctx context.Context, pagination *request.PaginationInput) ([]response.ListRentDetail, error)
}
