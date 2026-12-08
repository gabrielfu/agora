package panes

import (
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/gabrielfu/agora/internal"
	"github.com/gabrielfu/agora/tui/dialogs"
	"github.com/gabrielfu/agora/tui/messages"
	"github.com/gabrielfu/agora/tui/states"
	"github.com/gabrielfu/agora/tui/styles"
	"github.com/gabrielfu/agora/tui/views"
)

type CollectionPaneModel struct {
	width       int
	height      int
	borderColor string

	collection     string
	requests       []internal.Request
	table          table.Model
	cursor         int
	rctx           *states.RequestContext
	dctx           *states.DialogContext
	editNameDialog dialogs.TextInputDialog
}

func NewCollectionPaneModel(rctx *states.RequestContext, dctx *states.DialogContext, collection string) CollectionPaneModel {
	t := table.New(
		table.WithColumns(makeCollectionColumns(0)),
		table.WithRows(make([]table.Row, 0)),
		table.WithFocused(true),
		table.WithStyles(tableStyles()),
		// UNSTABLE: StyleFunc feature was removed from 0.19.0
		// see https://github.com/charmbracelet/bubbles/pull/586
		// we are using a commit before 0.19.0
		// 549d0767b3edee6301709463ace03de1aa5ae72c
		table.WithStyleFunc(func(row, col int, value string) lipgloss.Style {
			if col == 0 { // is method column
				color := styles.GetMethodColor(value)
				return lipgloss.NewStyle().Foreground(lipgloss.Color(color))
			}
			return lipgloss.NewStyle()
		}),
	)

	// disable "u" and "d"
	t.KeyMap.HalfPageUp.SetEnabled(false)
	t.KeyMap.HalfPageDown.SetEnabled(false)

	return CollectionPaneModel{
		table:      t,
		collection: collection,
		rctx:       rctx,
		dctx:       dctx,
		editNameDialog: dialogs.NewTextInputDialog(
			64,
			[]string{"Name"},
			nil,
			updateNameCmd,
			views.CollectionPaneView,
		),
	}
}

func makeCollectionColumns(width int) []table.Column {
	return []table.Column{
		{Title: "Method", Width: 6},
		{Title: "URL", Width: max(0, width-6)},
	}
}

func (m *CollectionPaneModel) SetWidth(width int) {
	m.width = width
	m.table.SetWidth(width)
	m.table.SetColumns(makeCollectionColumns(width))
}

func (m *CollectionPaneModel) SetHeight(height int) {
	m.height = height
	m.table.SetHeight(height)
}

func (m *CollectionPaneModel) SetBorderColor(color string) {
	m.borderColor = color
}

func (m *CollectionPaneModel) SetCollection(collection string) {
	m.collection = collection
}

func (m *CollectionPaneModel) SetRequests(requests []internal.Request) {
	m.requests = requests
	var rows []table.Row
	for _, request := range requests {
		// TODO: cell level color doesn't work yet for bubbles table
		method := styles.RenderMethod(request.Method)
		var display string
		if request.Name != "" {
			display = request.Name
		} else if request.URL != "" {
			display = styles.RenderURL(request.URL)
		} else {
			display = "untitled"
		}
		rows = append(rows, table.Row{method, display})
	}
	m.table.SetRows(rows)
	switch {
	case len(rows) == 0:
		m.table.SetCursor(0)
	case m.table.Cursor() < 0:
		m.table.SetCursor(0)
	case m.table.Cursor() >= len(rows):
		m.table.SetCursor(len(rows) - 1)
	}
	m.syncCursor(true)
}

func (m *CollectionPaneModel) syncCursor(force bool) {
	cursor := m.table.Cursor()
	if cursor < 0 || cursor >= len(m.requests) {
		if !m.rctx.Empty() {
			m.rctx.Clear()
		}
		m.cursor = cursor
		return
	}
	if force || cursor != m.cursor {
		m.rctx.SetRequest(&m.requests[cursor])
	}
	m.cursor = cursor
}

func (m CollectionPaneModel) generateStyle() lipgloss.Style {
	title := []string{"[1]", "Collection", "(" + m.collection + ")"}
	border := styles.GenerateBorder(
		lipgloss.RoundedBorder(),
		styles.GenerateBorderOption{
			Title:  title,
			Footer: []string{tableFooter(&m.table)},
		},
		m.width,
	)
	return lipgloss.NewStyle().
		BorderStyle(border).
		BorderForeground(lipgloss.Color(m.borderColor)).
		Width(m.width).
		Height(m.height)
}

func (m *CollectionPaneModel) Blur() {
	m.table.SetStyles(tableBlurStyles())
}

func (m *CollectionPaneModel) Focus() {
	m.table.SetStyles(tableStyles())
}

// ClickRow selects the visible table line. line is 0 at the first rendered
// data row. The header is not part of the pane body.
func (m *CollectionPaneModel) ClickRow(line int) {
	index := visibleTableRow(m.table, line)
	if index < 0 || index >= len(m.requests) {
		return
	}
	m.table.SetCursor(index)
	m.syncCursor(false)
}

// Scroll moves the selection. The table scrolls by moving its cursor.
func (m *CollectionPaneModel) Scroll(delta int) {
	if delta < 0 {
		m.table.MoveUp(-delta)
	} else if delta > 0 {
		m.table.MoveDown(delta)
	}
	m.syncCursor(false)
}

func (m *CollectionPaneModel) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "x":
			if m.rctx.Empty() {
				return nil
			}
			return messages.ExecuteRequestCmd
		case "enter":
			return messages.SetFocusCmd(views.UrlPaneView)
		case "n":
			return messages.CreateRequestCmd(*internal.NewRequest("GET", ""))
		case "r":
			if !m.rctx.Empty() {
				m.editNameDialog.SetValue(m.rctx.Request().Name)
				m.dctx.SetDialog(&m.editNameDialog)
				return m.editNameDialog.Focus()
			}
		case "d":
			if !m.rctx.Empty() {
				return messages.DeleteRequestCmd(m.rctx.Request().ID)
			}
		case "c":
			if !m.rctx.Empty() {
				return messages.CopyRequestCmd(*m.rctx.Request())
			}
		}
	}

	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	m.syncCursor(false)
	return cmd
}

func (m CollectionPaneModel) View() string {
	text := renderTableWithoutHeader(&m.table)
	return m.generateStyle().Render(text)
}
