package postgres

import (
	"context"
	"testing"

	"github.com/mfmahendr/movie_rental/internal/config"
)

func TestNewPoolConnection(t *testing.T) {
	cfg := config.PostgresConfig{
		Host: "localhost",
		Port: 5433,
		DbUser: "root",
		DbPassword: "password",
		DbName: "movie_rental",
	}

	pool, err := NewPoolConnection(context.Background(), cfg)
	if err != nil {
		t.Error(err)
	}
	defer pool.Close()

	if pool == nil {
		t.Error("Failed test new pool connection")
	}
}
