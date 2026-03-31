package postgres

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
)

func getDB(ctx context.Context, db *pgxpool.Pool) DBTX {
	if tx := ExtractTx(ctx); tx != nil {
		return tx
	}
	return db
}