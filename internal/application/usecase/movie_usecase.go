package usecase

import (
	"context"

	"github.com/go-playground/validator/v10"
	"github.com/mfmahendr/movie_rental/internal/application/response"
	"github.com/mfmahendr/movie_rental/internal/domain/repository"
)

type MovieUsecaes struct {
	movieRepo repository.MovieRepository
	val          *validator.Validate
}

func NewMovieUsecaes(c repository.MovieRepository, v *validator.Validate) *MovieUsecaes {
	return &MovieUsecaes{c, v}
}

func (u *MovieUsecaes) GetAllNamesAndIDs(ctx context.Context) ([]response.MovieName, error) {
	movies, err := u.movieRepo.GetAllNamesAndIDs(ctx)
	if err != nil {
		return nil, err
	}

	var res []response.MovieName
	for _, movie := range movies {
		res = append(res, response.MovieName{
			ID:   movie.ID,
			Name: movie.MovieName,
		})
	}
	return res, nil
}
