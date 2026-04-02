package mainmodel

import (
	"charm.land/bubbles/v2/help"
	"github.com/mfmahendr/movie_rental/internal/application"
	"github.com/mfmahendr/movie_rental/internal/delivery/tui"
	"github.com/mfmahendr/movie_rental/internal/delivery/tui/formview"
	"github.com/mfmahendr/movie_rental/internal/delivery/tui/listview"
)

type model struct {
	keys          keyMap
	help          help.Model
	state         screenState
	listViewModel listview.Model
	formViewModel formview.Model
	style         tui.Styles
}

func NewModel(r application.RentUsecase, c application.CustomerUsecase, m application.MovieUsecase) model {
	lvModel := listview.NewModel(r)
	fvModel := formview.NewModel(r, c, m)

	return model{keys, help.New(), welcomeView, lvModel, fvModel, tui.DefaultStyles()}
}
