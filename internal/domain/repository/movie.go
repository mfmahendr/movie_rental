package repository

import "context"

type MovieRepository interface {
	Exist(context.Context, int) (bool, error)
}