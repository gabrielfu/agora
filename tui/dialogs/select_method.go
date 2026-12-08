package dialogs

import (
	"fmt"
	"io"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/gabrielfu/refire/internal"
	"github.com/gabrielfu/refire/tui/messages"
	"github.com/gabrielfu/refire/tui/styles"
	"github.com/gabrielfu/refire/tui/views"
)

var (
	itemStyle         = lipgloss.NewStyle()
	selectedItemStyle = lipgloss.NewStyle().Background(lipgloss.Color(styles.SelectedBackgroundColor))
)

type item string

func (i item) FilterValue() string { return "" }

type itemDelegate struct{}

func (d itemDelegate) Height() int                             { return 1 }
func (d itemDelegate) Spacing() int                            { return 0 }
func (d itemDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }
func (d itemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	it, ok := listItem.(item)
	if !ok {
		return
	}
	method := fmt.Sprintf("%-8s", string(it))
	color := styles.GetMethodColor(string(it))
	fn := itemStyle.Foreground(lipgloss.Color(color)).Render
	if index == m.Index() {
		fn = selectedItemStyle.Render
	}
	fmt.Fprint(w, fn(method))
}

var methods = []list.Item{
	item("GET"),
	item("POST"),
	item("PUT"),
	item("PATCH"),
	item("DELETE"),
	item("HEAD"),
	item("OPTIONS"),
}

type SelectMethodDialog struct {
	width int
	list  list.Model
}

func NewSelectMethodDialog() SelectMethodDialog {
	width := 10
	// Padding takes one column on each side, so the list matches the inner box.
	l := list.New(methods, itemDelegate{}, width-2, 7)
	l.SetShowTitle(false)
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)
	l.SetShowHelp(false)
	l.SetShowPagination(false)
	l.SetShowFilter(false)
	return SelectMethodDialog{list: l, width: width}
}

func (m SelectMethodDialog) generateStyle() lipgloss.Style {
	border := styles.GenerateBorder(
		lipgloss.RoundedBorder(),
		styles.GenerateBorderOption{Title: []string{"Method"}},
		m.width,
	)
	return styles.SizedBorder(border, styles.FocusBorderColor, m.width, 0, false).Padding(0, 1)
}

func (m SelectMethodDialog) exit() tea.Cmd {
	return messages.ExitDialogCmd(views.UrlPaneView)
}

func (m SelectMethodDialog) updateRequest() tea.Cmd {
	method := string(m.list.SelectedItem().(item))
	return messages.UpdateRequestCmd(func(r *internal.Request) {
		r.Method = method
	})
}

func (m *SelectMethodDialog) SetWidth(width int) {}

func (m *SelectMethodDialog) SetHeight(width int) {}

func (m *SelectMethodDialog) Update(msg tea.Msg) (any, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "enter":
			return m, tea.Batch(m.exit(), m.updateRequest())
		case "ctrl+c", "esc":
			return m, m.exit()
		}
	}
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m *SelectMethodDialog) View() string {
	return styles.RenderIn(m.generateStyle(), m.list.View())
}
