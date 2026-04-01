package formview

import (
	"context"

	"charm.land/lipgloss/v2"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"github.com/mfmahendr/movie_rental/internal/application/request"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.customers.SetWidth(msg.Width)
		m.movies.SetWidth(msg.Width)
		return m, nil

	case tea.KeyPressMsg:
		switch keypress := msg.String(); keypress {
		case "q", "ctrl+c":
			return m, tea.Quit

		case "enter":
			if m.step == 0 {
				i, ok := m.customers.SelectedItem().(item)
				if ok {
					m.customerID = i.ID
				}
				return m, nil
			} else {
				i, ok := m.movies.SelectedItem().(item)
				if ok {
					m.movieID = i.ID
				}
				

				return m, tea.Quit
			}
		}
	}

	var cmd tea.Cmd
	m.customers, cmd = m.customers.Update(msg)
	m.customers, cmd = m.customers.Update(msg)
	m.movies, cmd = m.movies.Update(msg)
	return m, cmd
}

func (m *Model) updateItemProperties() error {
	res, err := m.rentUsecase.ListRentDetails(context.Background(), pagination)
	if err != nil {
		return err
	}

	m.items = res
	return nil
}

func (m *Model) updateAndGetRows() []table.Row {
	rows := make([]table.Row, 0, 1)
	for _, item := range m.items {
		rows = append(rows, table.Row{item.FullName, item.PhysicalAddress, item.Movie, item.Salutation})
	}
	return rows
}

func updateTable(rows []table.Row) table.Model {
	columns := []table.Column{
		{Title: "Full Name", Width: 15},
		{Title: "Physical Address", Width: 15},
		{Title: "Movie", Width: 25},
		{Title: "Salutation", Width: 10},
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(14),
		table.WithWidth(65),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(false)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")).
		Bold(false)
	t.SetStyles(s)
	return t
}
