package usecase

import (
	"context"

	"github.com/go-playground/validator/v10"
	"github.com/mfmahendr/movie_rental/internal/application"
	"github.com/mfmahendr/movie_rental/internal/application/request"
	"github.com/mfmahendr/movie_rental/internal/application/response"
	"github.com/mfmahendr/movie_rental/internal/domain/entity"
	"github.com/mfmahendr/movie_rental/internal/domain/repository"
)

type RentUsecase struct {
	rentRepo     repository.RentRepository
	customerRepo repository.CustomerRepository
	movieRepo    repository.MovieRepository
	val          *validator.Validate
	transactor application.Transactor
}

func NewRentUsecase(r repository.RentRepository, c repository.CustomerRepository, m repository.MovieRepository, v *validator.Validate, t application.Transactor) *RentUsecase {
	return &RentUsecase{r, c, m, v, t}
}

func (u *RentUsecase) RentMovie(ctx context.Context, req request.RentMovieRequest) error {
	if err := u.val.Struct(req); err != nil {
		return application.ErrValidation
	}

	return u.transactor.WithTx(ctx, func(ctx context.Context) error {
		// check if customer exist
		exists, err := u.customerRepo.Exist(ctx, req.CustomerID)
		if err != nil {
			return err
		}
		if !exists {
			return application.ErrCustomerNotFound
		}

		// check if movie exist
		exists, err = u.movieRepo.Exist(ctx, req.MovieID)
		if err != nil {
			return err
		}
		if !exists {
			return application.ErrMovieNotFound
		}

		newRent := &entity.Rent{
			CustomerID: req.CustomerID,
			MovieID: req.MovieID,
		}

		// rent
		return u.rentRepo.RentMovie(ctx, newRent)
	})
}

func (u *RentUsecase) ListRentDetails(ctx context.Context, pagination *request.PaginationInput) ([]response.ListRentDetail, error) {
	// validate pagination request
	if err := u.val.Struct(pagination); err != nil {
		return nil, application.ErrValidation
	}

	offset := pagination.GetOffset()
	limit := pagination.Size

	rentEntities, err := u.rentRepo.ListRentDetails(ctx, limit, offset)
	if err != nil {
		return nil, err
	}


	listRentDetail := make([]response.ListRentDetail, 0, len(rentEntities))
	for _, e := range rentEntities {
		listRentDetail = append(listRentDetail, response.ListRentDetail{
			FullName:        e.FullName,
			PhysicalAddress: e.PhysicalAddress,
			Movie:          e.MovieName,
			Salutation:      e.SalutationType,
		})
	}

	return listRentDetail, nil
}
