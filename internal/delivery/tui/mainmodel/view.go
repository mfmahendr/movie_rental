package mainmodel

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

type keyMap struct {
	New  key.Binding
	View key.Binding
	Help  key.Binding
	Quit  key.Binding
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Help, k.Quit}
}

func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.New, k.View}, // first column
		{k.Help, k.Quit},                // second column
	}
}

var keys = keyMap{
	New: key.NewBinding(
		key.WithKeys("new", "n"),
		key.WithHelp("n", "new rent"),
	),
	View: key.NewBinding(
		key.WithKeys("list", "l"),
		key.WithHelp("l", "list rents"),
	),
	Help: key.NewBinding(
		key.WithKeys("?"),
		key.WithHelp("?", "toggle help"),
	),
	Quit: key.NewBinding(
		key.WithKeys("q", "ctrl+c"),
		key.WithHelp("q", "quit"),
	),
}


func (m model) View() tea.View {
    var title, content string
    switch m.state {
    case welcomeView:
        title = m.style.Title.Render("Welcome to Movie Rental App!")
		content = m.style.FocusedText.Render("This is a simple TUI application for a movie rental staff to manage rentals.")
    case listView:
        return m.listViewModel.View()
    case formView:
        return m.formViewModel.View()
    }
    return tea.NewView(title + "\n" + content + "\n\n" + m.help.View(m.keys))
}