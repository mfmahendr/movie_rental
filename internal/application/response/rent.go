package response

type ListRentDetail struct {
	FullName        string `json:"full_name"`
	PhysicalAddress string `json:"physical_address"`
	Movie           string `json:"movie"`
	Salutation      string `json:"salutation"`
}
