package application

import "errors"

var (
	ErrValidation = errors.New("request is invalid")
	ErrCustomerNotFound = errors.New("customer not found")
	ErrMovieNotFound = errors.New("movie not found")
)
