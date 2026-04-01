package formview

import tea "charm.land/bubbletea/v2"

func (m Model) View() tea.View {
	return tea.NewView(baseStyle.Render(m.table.View()) + "\n  " + m.table.HelpView() + "\n")
}
