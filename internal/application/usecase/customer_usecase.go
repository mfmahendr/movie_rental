package usecase

import (
	"context"

	"github.com/go-playground/validator/v10"
	"github.com/mfmahendr/movie_rental/internal/application/response"
	"github.com/mfmahendr/movie_rental/internal/domain/repository"
)

type CustomerUsecase struct {
	customerRepo repository.CustomerRepository
	val          *validator.Validate
}

func NewCustomerUsecase(c repository.CustomerRepository, v *validator.Validate) *CustomerUsecase {
	return &CustomerUsecase{c, v}
}

func (u *CustomerUsecase) GetAllNamesAndIDs(ctx context.Context) ([]response.CustomerName, error) {
	customers, err := u.customerRepo.GetAllNamesAndIDs(ctx)
	if err != nil {
		return nil, err
	}

	var res []response.CustomerName
	for _, customer := range customers {
		res = append(res, response.CustomerName{
			ID:   customer.ID,
			Name: customer.FullName,
		})
	}
	return res, nil
}
