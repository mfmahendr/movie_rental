package mainmodel

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/mfmahendr/movie_rental/internal/delivery/tui"
	"github.com/mfmahendr/movie_rental/internal/delivery/tui/formview"
	"github.com/mfmahendr/movie_rental/internal/delivery/tui/listview"
)

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.help.SetWidth(msg.Width)

		newListModel, _ := m.listViewModel.Update(msg)
		m.listViewModel = newListModel.(listview.Model)
		newFormModel, _ := m.formViewModel.Update(msg)
		m.formViewModel = newFormModel.(formview.Model)
	case tui.GoToWelcomeMsg:
		m.state = welcomeView
		return m, nil

	case tui.GoToListViewMsg:
		m.state = listView
		return m, m.listViewModel.Init()

	case tea.KeyPressMsg:
		if m.state != welcomeView {
			break
		}
		switch {
		case key.Matches(msg, m.keys.Quit):
			return m, tea.Quit
		case key.Matches(msg, m.keys.View):
			m.state = listView
			return m, m.listViewModel.Init()
		case key.Matches(msg, m.keys.New):
			m.state = formView
			return m, m.formViewModel.Init()
		case key.Matches(msg, m.keys.Help):
			if m.help.ShowAll {
				m.help.ShowAll = false
			} else {
				m.help.ShowAll = true
			}
		}
	}

	switch m.state {
	case listView:
		var newModel tea.Model
		newModel, cmd = m.listViewModel.Update(msg)
		m.listViewModel = newModel.(listview.Model)
	case formView:
		var newModel tea.Model
		newModel, cmd = m.formViewModel.Update(msg)
		m.formViewModel = newModel.(formview.Model)
	}
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}
