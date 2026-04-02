package formview

import (
	"charm.land/bubbles/v2/list"
	"github.com/mfmahendr/movie_rental/internal/application"
	"github.com/mfmahendr/movie_rental/internal/delivery/tui"
)

type StartupDataMsg struct {
	Customers []item
	Movies    []item
}

type ErrorMsg error

type Model struct {
	rentUsecase application.RentUsecase
	customerUsecase application.CustomerUsecase
	movieUsecase application.MovieUsecase

	customerList list.Model
	movieList    list.Model

	customerID int
	movieID    int
	step       int // 0: Customer, 1: Movie

	isLoading bool
	err       error
	styles    tui.Styles
}

func NewModel(r application.RentUsecase, c application.CustomerUsecase, m application.MovieUsecase) Model {
    mStyles := tui.DefaultStyles()
	delegate := itemDelegate{styles: &mStyles}

	customerList := list.New([]list.Item{}, delegate, 20, 10)
	movieList := list.New([]list.Item{}, delegate, 20, 10)
	customerList.Title = "Select Customer"
    movieList.Title = "Select Movie"
	customerList.SetShowPagination(true)
	movieList.SetShowPagination(true)

    model := Model{
		rentUsecase:     r,
        customerUsecase: c,
        movieUsecase:    m,
        customerList:    customerList,
        movieList:       movieList,
        customerID:      -1,
        movieID:         -1,
        step:            0,
        isLoading:       true,
        styles:          mStyles,
    }
    
    return model
}