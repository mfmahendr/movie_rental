package response

type ListRentDetail struct {
	FullName        string        `json:"full_name"`
	PhysicalAddress string        `json:"physical_address"`
	Movies          []MovieDetail `json:"movies"`
	Salutation      string        `json:"salutation"`
}
