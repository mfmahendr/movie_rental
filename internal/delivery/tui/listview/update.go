package listview

import (
	"charm.land/lipgloss/v2"
	"github.com/mfmahendr/movie_rental/internal/delivery/tui"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case []table.Row:
		m.table.SetRows(msg)
		return m, nil
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			if m.table.Focused() {
				m.table.Blur()
			} else {
				m.table.Focus()
			}
		case "b", "backspace":
			return m, func() tea.Msg {
				return tui.GoToWelcomeMsg{}
			}
		case "right", "l":
			m.page++
			return m, m.FetchDataCmd()
		case "left", "h":
			if m.page > 1 {
				m.page--
			}
			return m, m.FetchDataCmd()
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	return m, cmd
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

	t.KeyMap.PageUp = key.NewBinding(
		key.WithKeys("right", "l"),
		key.WithHelp("->/l", "next page"),
	)
	t.KeyMap.PageDown = key.NewBinding(
		key.WithKeys("left", "h"),
		key.WithHelp("<-/h", "previous page"),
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
