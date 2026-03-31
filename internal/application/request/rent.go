package request

type RentMovieRequest struct {
	CustomerID int `json:"customer_id" validation:""`
	MovieID    int `json:"movie_id" validation:""`
}
