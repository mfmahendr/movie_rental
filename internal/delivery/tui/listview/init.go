package listview

import tea "charm.land/bubbletea/v2"

func (m Model) Init() tea.Cmd { 
	m.updateItemProperties()
	rows := m.updateAndGetRows()
	updateTable(rows)
	return nil
 }
