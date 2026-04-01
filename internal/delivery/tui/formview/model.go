package formview

import (
	"charm.land/bubbles/list"
	"github.com/mfmahendr/movie_rental/internal/application"
	"github.com/mfmahendr/movie_rental/internal/application/response"
)

var (
	defaultWidth = 60
)

type Model struct {
	rentUsecase application.RentUsecase
	customers list.Model
	movies list.Model
	styles  styles

	customerID int
	movieID int

	step int
}

func NewModel(r application.RentUsecase) Model {
	listHeight := 20
	customerList:= list.New([]list.Item{}, itemDelegate{}, defaultWidth, listHeight)
	movieList:= list.New([]list.Item{}, itemDelegate{}, defaultWidth, listHeight)

	m := Model{customers: customerList, movies: movieList}
	m.updateStyles(true)

	return Model{
		rentUsecase: r,
		customers: make([]response.CustomerName, 0, 1),
		movies: make([]response.MovieName, 0, 1),
		customerID: -1,
		movieID: -1,
		step: 0,
	}
}