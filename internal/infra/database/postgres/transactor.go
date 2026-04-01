package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mfmahendr/movie_rental/internal/infra/database"
)

var TxKey = "tx"

type transactor struct {
	db *pgxpool.Pool
}

func NewTransactor(db *pgxpool.Pool) *transactor {
	return &transactor{ db }
}

func (t *transactor) WithTx(ctx context.Context, fn func(ctx context.Context) error) error {
	tx, err := t.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}

	txCtx := context.WithValue(ctx, TxKey, tx)

	if err = fn(txCtx); err == nil {
		return tx.Commit(ctx)
	}

	rollbackErr := tx.Rollback(ctx)
	if rollbackErr != nil {
		return fmt.Errorf(database.ErrTransaction.Error(), rollbackErr)
	}

	return err
}

func ExtractTx(ctx context.Context) pgx.Tx {
    tx, ok := ctx.Value(TxKey).(pgx.Tx)
    if !ok {
        return nil
    }
    return tx
}