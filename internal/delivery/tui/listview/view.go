package listview

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type keyMap struct {
	FocusToggle key.Binding
	PrevPage    key.Binding
	NextPage    key.Binding
	Help        key.Binding
	BackToHome  key.Binding
	Quit        key.Binding
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Help, k.Quit}
}

func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.PrevPage, k.NextPage,k.FocusToggle},
		{k.Help, k.BackToHome, k.Quit},
	}
}

var keys = keyMap{
	FocusToggle: key.NewBinding(
		key.WithKeys("esc"),
		key.WithHelp("esc", "focus toggle"),
	),
	PrevPage: key.NewBinding(
		key.WithKeys("h", "left"),
		key.WithHelp("h/<-", "previous page"),
	),
	NextPage: key.NewBinding(
		key.WithKeys("l", "right"),
		key.WithHelp("l/->", "next page"),
	),
	Help: key.NewBinding(
		key.WithKeys("?"),
		key.WithHelp("?", "toggle help"),
	),
	Quit: key.NewBinding(
		key.WithKeys("q", "esc", "ctrl+c"),
		key.WithHelp("q", "quit"),
	),
}

func (m Model) View() tea.View {
	header := m.style.HeaderRow.Render("RENT LIST")

	tableWithBorder := m.style.BaseBorder.Render(m.table.View())

	footer := m.style.MutedText.Render(m.table.HelpView())

	fullView := lipgloss.JoinVertical(lipgloss.Left,
		header,
		tableWithBorder,
		footer,
	)

	return tea.NewView(fullView)
}
