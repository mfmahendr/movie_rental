package main

import (
	"context"
	"fmt"
	"log"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/mfmahendr/movie_rental/internal/application/usecase"
	"github.com/mfmahendr/movie_rental/internal/config"
	"github.com/mfmahendr/movie_rental/internal/delivery/tui/mainmodel"
	"github.com/mfmahendr/movie_rental/internal/infra/database/postgres"
	"github.com/mfmahendr/movie_rental/internal/infra/validator"
)

func main() {

	ctx := context.Background()

	pool, err := postgres.NewPoolConnection(ctx, config.PostgresConfig{
		Host:       "localhost",
		Port:       5432,
		DbUser:     "root",
		DbPassword: "password",
		DbName:     "movie_rental",
	})
	if err != nil {
		log.Fatal(err.Error())
	}
	defer pool.Close()

	val := validator.NewValidator()

	custRepo := postgres.NewCustomerRepository(pool)
	movieRepo := postgres.NewMovieRepository(pool)
	rentRepo := postgres.NewRentRepository(pool)
	transactor := postgres.NewTransactor(pool)

	custUsecase := usecase.NewCustomerUsecase(custRepo, val)
	movieUsecase := usecase.NewMovieUsecaes(movieRepo, val)
	rentUsecase := usecase.NewRentUsecase(rentRepo, custRepo, movieRepo, val, transactor)

	m := mainmodel.NewModel(rentUsecase, custUsecase, movieUsecase)
	if _, err := tea.NewProgram(m).Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}
}
