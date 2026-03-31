package entity

type Rent struct {
	ID         int
	CustomerID int
	MovieID    int
}

type RentList struct {
	FullName        string
	PhysicalAddress string
	MovieName       string
	SalutationType  string
}
