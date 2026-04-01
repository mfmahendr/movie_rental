package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"github.com/mfmahendr/movie_rental/internal/application/request"
	"github.com/mfmahendr/movie_rental/internal/application/usecase"
	"github.com/mfmahendr/movie_rental/internal/config"
	"github.com/mfmahendr/movie_rental/internal/infra/database/postgres"
	"github.com/mfmahendr/movie_rental/internal/infra/validator"
)

var (
	customerID *int = flag.Int("customer_id", 1, "customer ID that want to rent a movie")
	movieID    *int = flag.Int("movie_id", 1, "movie to be rented")
)

func main() {
	flag.Parse()
	fmt.Println(*customerID, *movieID)

	// bootstrapping
	ctx := context.Background()
	pool, err := postgres.NewPoolConnection(ctx, config.PostgresConfig{
		Host:       "localhost",
		Port:       5432,
		DbUser:     "root",
		DbPassword: "password",
		DbName:     "movie_rental",
	})
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	val := validator.NewValidator()

	custRepo := postgres.NewCustomerRepository(pool)
	movieRepo := postgres.NewMovieRepository(pool)
	rentRepo := postgres.NewRentRepository(pool)
	transactor := postgres.NewTransactor(pool)

	rentUsecase := usecase.NewRentUsecase(rentRepo, custRepo, movieRepo, val, transactor)

	// do transaction and store data
	req := request.RentMovieRequest{
		CustomerID: *customerID,
		MovieID:    *movieID,
	}
	if err := rentUsecase.RentMovie(ctx, req); err != nil {
		log.Printf("Failed to input data: %s", err.Error())
		return
	}

	// 	list all data
	pagination := &request.PaginationInput{
		Page: 1,
		Size: 10,
	}
	res, err := rentUsecase.ListRentDetails(ctx, pagination)
	if err != nil {
		log.Printf("Failed to list data: %s", err.Error())
		return
	}
	fmt.Println("FullName\t\tPhysicalAddress\t\tMovie\t\tSalutation")
	for _, i := range res {
		fmt.Printf("%s\t\t%s\t\t\t%s\t\t\t%s\n", i.FullName, i.PhysicalAddress, i.Movie, i.Salutation)
	}
	
}
