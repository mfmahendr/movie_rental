package mainmodel

import (
	"charm.land/bubbles/v2/help"
	"github.com/mfmahendr/movie_rental/internal/application"
	"github.com/mfmahendr/movie_rental/internal/delivery/tui/formview"
	"github.com/mfmahendr/movie_rental/internal/delivery/tui/listview"
)

type model struct {
	keys          keyMap
	help          help.Model
	state         screenState
	listViewModel listview.Model
	formViewModel formview.Model
}

func NewModel(r application.RentUsecase) model {
	lvModel := listview.NewModel(r)
	fvModel := formview.NewModel(r)

	return model{keys, help.New(), welcomeView, lvModel, fvModel}
}
