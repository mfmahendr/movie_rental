package formview

import tea "charm.land/bubbletea/v2"

func (m Model) Init() tea.Cmd { 
	m.updateItemProperties()
	m.updateAndGetRows()
	return nil
 }
