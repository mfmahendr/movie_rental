package database

import "errors"

var (
	ErrDBConnect = errors.New("failed to establish database connection")
	ErrDBPing = errors.New("failed to ping the database")
	ErrTransaction = errors.New("failed commit transaction")
	ErrListRentDetail = errors.New("failed to list rent detail")
	ErrRentedMovieNotFound = errors.New("no rented movie found")
	ErrNotFound = errors.New("resource no found")
	ErrDBFailedRent = errors.New("failed to rent movie")
	ErrDBFailedQuery = errors.New("failed to execute query")
)