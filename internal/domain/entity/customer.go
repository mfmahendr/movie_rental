package entity

type Customer struct {
	ID              int
	SalutationID    int
	FirstName       string
	LastName        string
	PhysicalAddress string
}

type CustomerSimple struct {
    ID       int
    FullName string
}