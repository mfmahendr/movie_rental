package formview

import (
	"context"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"github.com/mfmahendr/movie_rental/internal/application/request"
	"github.com/mfmahendr/movie_rental/internal/delivery/tui"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case StartupDataMsg:
		m.isLoading = false

		cItems := make([]list.Item, len(msg.Customers))
		for i, v := range msg.Customers {
			cItems[i] = v
		}
		cmds = append(cmds, m.customerList.SetItems(cItems))

		mItems := make([]list.Item, len(msg.Movies))
		for i, v := range msg.Movies {
			mItems[i] = v
		}
		cmds = append(cmds, m.movieList.SetItems(mItems))
	case tea.WindowSizeMsg:
		frameWidth, frameHeight := m.styles.BaseBorder.GetFrameSize()
		m.customerList.SetSize(msg.Width-frameWidth, msg.Height-frameHeight)
		m.movieList.SetSize(msg.Width-frameWidth, msg.Height-frameHeight)
		return m, nil
	case ErrorMsg:
		m.err = msg
		m.isLoading = false

	case tea.KeyPressMsg:
		switch msg.String() {
		case "enter":
			if m.step == 0 {
				if i, ok := m.customerList.SelectedItem().(item); ok {
					m.customerID = i.ID
					m.step = 1
				}
			} else {
				if i, ok := m.movieList.SelectedItem().(item); ok {
					m.movieID = i.ID
					req := request.RentMovieRequest{
						CustomerID: m.customerID,
						MovieID:    m.movieID,
					}
					err := m.rentUsecase.RentMovie(context.Background(), req)
					if err != nil {
						m.err = err
						m.isLoading = false
					} else {
						return m, func() tea.Msg {
							return tui.GoToListViewMsg{}
						}
					}

				}
			}
		case "esc":
			if m.step == 1 {
				m.step = 0
			}
		case "b", "backspace":
			if m.customerList.FilterState() == list.Filtering || m.movieList.FilterState() == list.Filtering {
				break
			}
			return m, func() tea.Msg {
				return tui.GoToWelcomeMsg{}
			}
		}
	}

	if m.step == 0 {
		var listCmd tea.Cmd
		m.customerList, listCmd = m.customerList.Update(msg)
		cmds = append(cmds, listCmd)
	} else {
		var listCmd tea.Cmd
		m.movieList, listCmd = m.movieList.Update(msg)
		cmds = append(cmds, listCmd)
	}

	return m, tea.Batch(cmds...)
}
