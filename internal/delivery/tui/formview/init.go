package formview

import (
	"context"

	tea "charm.land/bubbletea/v2"
)

func (m Model) Init() tea.Cmd {
	return m.fetchStartupData()
}

func (m Model) fetchStartupData() tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()

		custs, err := m.customerUsecase.GetAllNamesAndIDs(ctx)
		if err != nil {
			return ErrorMsg(err)
		}

		movs, err := m.movieUsecase.GetAllNamesAndIDs(ctx)
		if err != nil {
			return ErrorMsg(err)
		}

		cItems := make([]item, len(custs))
		for i, v := range custs {
			cItems[i] = item{ID: v.ID, Name: v.Name}
		}

		mItems := make([]item, len(movs))
		for i, v := range movs {
			mItems[i] = item{ID: v.ID, Name: v.Name}
		}

		return StartupDataMsg{Customers: cItems, Movies: mItems}
	}
}
