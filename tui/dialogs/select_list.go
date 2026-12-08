package dialogs

import (
	"fmt"
	"io"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/gabrielfu/refire/tui/messages"
	"github.com/gabrielfu/refire/tui/styles"
	"github.com/gabrielfu/refire/tui/views"
)

// SelectListCmdFunc runs with the chosen entry.
type SelectListCmdFunc func(string) tea.Cmd

type plainDelegate struct{}

func (d plainDelegate) Height() int                             { return 1 }
func (d plainDelegate) Spacing() int                            { return 0 }
func (d plainDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }
func (d plainDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	it, ok := listItem.(item)
	if !ok {
		return
	}
	fn := itemStyle.Render
	if index == m.Index() {
		fn = selectedItemStyle.Render
	}
	fmt.Fprint(w, fn(string(it)))
}

// SelectListDialog is a short list of choices. Enter submits the selected line.
type SelectListDialog struct {
	width    int
	title    []string
	list     list.Model
	submit   SelectListCmdFunc
	exitView views.View
}

func NewSelectListDialog(exitView views.View) SelectListDialog {
	width := 16
	l := list.New(nil, plainDelegate{}, width-2, 1)
	l.SetShowTitle(false)
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)
	l.SetShowHelp(false)
	l.SetShowPagination(false)
	l.SetShowFilter(false)
	return SelectListDialog{
		width:    width,
		list:     l,
		exitView: exitView,
	}
}

// SetOptions replaces the choices. selected is the line the cursor starts on.
func (m *SelectListDialog) SetOptions(title string, options []string, selected int, submit SelectListCmdFunc) {
	items := make([]list.Item, len(options))
	for i, option := range options {
		items[i] = item(option)
	}
	m.title = []string{title}
	m.submit = submit
	m.list.SetItems(items)
	height := len(options)
	if height < 1 {
		height = 1
	}
	m.list.SetHeight(height)
	if selected >= 0 && selected < len(options) {
		m.list.Select(selected)
	}
}

func (m *SelectListDialog) SetWidth(int) {}

func (m *SelectListDialog) SetHeight(int) {}

func (m SelectListDialog) exit() tea.Cmd {
	return messages.ExitDialogCmd(m.exitView)
}

func (m *SelectListDialog) Update(msg tea.Msg) (any, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "enter":
			selected, _ := m.list.SelectedItem().(item)
			submit := m.submit
			if submit == nil {
				submit = func(string) tea.Cmd { return nil }
			}
			return m, tea.Batch(m.exit(), submit(string(selected)))
		case "ctrl+c", "esc":
			return m, m.exit()
		}
	}
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m *SelectListDialog) View() string {
	border := styles.GenerateBorder(
		lipgloss.RoundedBorder(),
		styles.GenerateBorderOption{Title: m.title},
		m.width,
	)
	box := styles.SizedBorder(border, styles.FocusBorderColor, m.width, 0, false).Padding(0, 1)
	return styles.RenderIn(box, m.list.View())
}
