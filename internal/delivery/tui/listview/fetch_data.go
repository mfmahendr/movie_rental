package listview

import (
	"context"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"github.com/mfmahendr/movie_rental/internal/application/request"
)

func (m Model) FetchDataCmd() tea.Cmd {
	return func() tea.Msg {
		pagination := &request.PaginationInput{Page: m.page, Size: m.size}
		res, _ := m.rentUsecase.ListRentDetails(context.Background(), pagination)

		rows := make([]table.Row, 0)
		for _, item := range res {
			rows = append(rows, table.Row{item.FullName, item.PhysicalAddress, item.Movie, item.Salutation})
		}
		return rows
	}
}
