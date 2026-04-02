package formview

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m Model) View() tea.View {
	if m.err != nil {
		return tea.NewView(m.styles.ErrorText.Render("Error: " + m.err.Error()))
	}
	if m.isLoading {
		return tea.NewView(m.styles.MutedText.Render("Loading data..."))
	}

	var header, content, footer string
	if m.step == 0 {
		header = m.styles.HeaderRow.Render("STEP 1: CHOOSE CUSTOMER")
		content = m.customerList.View()
		footer = m.styles.MutedText.Render(fmt.Sprintf("Page %d/%d", m.customerList.Paginator.Page+1, m.customerList.Paginator.TotalPages))
	} else {
		header = m.styles.HeaderRow.Render("STEP 2: CHOOSE FILM")
		content = m.movieList.View()
		footer = m.styles.MutedText.Render(fmt.Sprintf("Page %d/%d", m.movieList.Paginator.Page+1, m.movieList.Paginator.TotalPages))
	}

	finalContent := lipgloss.JoinVertical(lipgloss.Left, header, content, footer)
	return tea.NewView(m.styles.BaseBorder.Render(finalContent))
}
