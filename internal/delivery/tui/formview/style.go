package formview

import (
	"charm.land/bubbles/list"
	"charm.land/lipgloss/v2"
)

const listHeight = 14

type styles struct {
	title        lipgloss.Style
	item         lipgloss.Style
	selectedItem lipgloss.Style
	pagination   lipgloss.Style
	help         lipgloss.Style
	quitText     lipgloss.Style
}

func newStyles(darkBG bool) styles {
	var s styles
	s.title = lipgloss.NewStyle().MarginLeft(2)
	s.item = lipgloss.NewStyle().PaddingLeft(4)
	s.selectedItem = lipgloss.NewStyle().PaddingLeft(2).Foreground(lipgloss.Color("170"))
	s.pagination = list.DefaultStyles(darkBG).PaginationStyle.PaddingLeft(4)
	s.help = list.DefaultStyles(darkBG).HelpStyle.PaddingLeft(4).PaddingBottom(1)
	s.quitText = lipgloss.NewStyle().Margin(1, 0, 2, 4)
	return s
}

func (m *Model) updateStyles(isDark bool) {
	m.styles = newStyles(isDark)
	m.customers.Styles.Title = m.styles.title
	m.movies.Styles.Title = m.styles.title
	m.customers.Styles.PaginationStyle = m.styles.pagination
	m.movies.Styles.PaginationStyle = m.styles.pagination
	m.customers.Styles.HelpStyle = m.styles.help
	m.movies.Styles.HelpStyle = m.styles.help
	m.customers.SetDelegate(itemDelegate{styles: &m.styles})
	m.movies.SetDelegate(itemDelegate{styles: &m.styles})
}
