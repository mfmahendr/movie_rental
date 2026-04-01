package request

type RentMovieRequest struct {
	CustomerID int `json:"customer_id" validate:"required,min=1"`
	MovieID    int `json:"movie_id" validate:"required,min=1"`
}

// type RentMovieRequest struct {
// 	Customer
// 	MovieID int
// }

// type Customer struct {
// 	SalutationID    int
// 	FirstName       string
// 	LastName        string
// 	PhysicalAddress string
// }