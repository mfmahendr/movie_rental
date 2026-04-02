package formview

import (
	"fmt"
	"io"
	"strings"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"github.com/mfmahendr/movie_rental/internal/delivery/tui"
)

type item struct {
	ID   int
	Name string
}

func (i item) FilterValue() string { return i.Name }

type itemDelegate struct {
	styles *tui.Styles
}

func (d itemDelegate) Height() int                             { return 1 }
func (d itemDelegate) Spacing() int                            { return 0 }
func (d itemDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }
func (d itemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	i, ok := listItem.(item)
	if !ok {
		return
	}

	str := fmt.Sprintf("%d | %s", i.ID, i.Name)

	fn := d.styles.FocusedText.Render
	if index == m.Index() {
		fn = func(s ...string) string {
			return d.styles.SelectedRow.Render("> " + strings.Join(s, " "))
		}
	}

	fmt.Fprint(w, fn(str))
}
