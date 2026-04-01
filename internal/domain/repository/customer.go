package repository

import "context"

type CustomerRepository interface {
	Exist(context.Context, int) (bool, error)
}
