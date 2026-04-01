package listview

import (
	"context"

	"charm.land/lipgloss/v2"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"github.com/mfmahendr/movie_rental/internal/application/request"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			if m.table.Focused() {
				m.table.Blur()
			} else {
				m.table.Focus()
			}
		case "down":
			m.page++
			m.updateItemProperties()
		case "up":
			m.page--
			if m.page < 1 {
				m.page = 1
			}
			m.updateItemProperties()
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	rows := m.updateAndGetRows()
	m.table = updateTable(rows)
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m *Model) updateItemProperties() error {
	pagination := &request.PaginationInput{Page: m.page, Size: m.size}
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
