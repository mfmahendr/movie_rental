package listview

import (
	"charm.land/bubbles/v2/table"
	"github.com/mfmahendr/movie_rental/internal/application"
	"github.com/mfmahendr/movie_rental/internal/application/response"
	"github.com/mfmahendr/movie_rental/internal/delivery/tui"
)

type Model struct {
	rentUsecase application.RentUsecase
	items       []response.ListRentDetail
	table       table.Model
	page        int
	size        int
	style       tui.Styles
}

func NewModel(r application.RentUsecase) Model {

	t := updateTable([]table.Row{})
	m := Model{
		rentUsecase: r,
		items:       make([]response.ListRentDetail, 0, 1),
		table:       t,
		page:        1,
		size:        5}

	return m
}
