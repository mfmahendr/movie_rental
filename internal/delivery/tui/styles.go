package tui

import "charm.land/lipgloss/v2"

const (
	ColorPrimary   = "#00b7ff"
	ColorSecondary = "#00ffe1"
	ColorSuccess   = "#04eb00"
	ColorError     = "#ff0000"
	ColorMuted     = "#626262"
)

type Styles struct {
	// container
	BaseBorder lipgloss.Style
	FullPage   lipgloss.Style

	// text
	Title       lipgloss.Style
	FocusedText lipgloss.Style
	MutedText   lipgloss.Style
	ErrorText   lipgloss.Style

	//list/tabless
	SelectedRow lipgloss.Style
	HeaderRow   lipgloss.Style
}

func DefaultStyles() Styles {
	s := Styles{}

	s.BaseBorder = lipgloss.NewStyle().
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		Padding(0, 1).
		Width(67)

	s.FullPage = lipgloss.NewStyle().
		Margin(1, 2)

	s.Title = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color(ColorPrimary)).
		MarginBottom(1)

	s.FocusedText = lipgloss.NewStyle().
		Foreground(lipgloss.Color(ColorSecondary))

	s.MutedText = lipgloss.NewStyle().
		Foreground(lipgloss.Color(ColorMuted))

	s.ErrorText = lipgloss.NewStyle().
		Foreground(lipgloss.Color(ColorError)).
		Bold(true)

	s.SelectedRow = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#ffffff")).
		Background(lipgloss.Color(ColorSecondary)).
		Bold(true)

	s.HeaderRow = lipgloss.NewStyle().
		Foreground(lipgloss.Color(ColorPrimary)).
		Border(lipgloss.NormalBorder(), false, false, true, false).
		BorderForeground(lipgloss.Color(ColorMuted))

	return s
}
