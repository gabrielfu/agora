package panes

import (
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// selectableTable draws rows with a style per cell.
//
// The bubbles table in v2 paints every cell with one style, then paints the
// selection over the whole row. Refire colors the method and key columns, and
// that color has to stay on top of the selection background. This model keeps
// the rendering of the pinned bubbles table: style the cell, inherit the
// selection onto that cell, then paint the selection across the row.
type selectableTable struct {
	columns   []column
	rows      []row
	cursor    int
	offset    int
	bodyLines int
	KeyMap    tableKeyMap
	styles    tableStyleSet
	styleFunc func(rowIndex, col int, value string) lipgloss.Style
}

type column struct {
	Title string
	Width int
}

type row []string

type tableKeyMap struct {
	LineUp       key.Binding
	LineDown     key.Binding
	PageUp       key.Binding
	PageDown     key.Binding
	HalfPageUp   key.Binding
	HalfPageDown key.Binding
	GotoTop      key.Binding
	GotoBottom   key.Binding
}

type tableStyleSet struct {
	Cell     lipgloss.Style
	Selected lipgloss.Style
}

func defaultTableKeyMap() tableKeyMap {
	return tableKeyMap{
		LineUp:       key.NewBinding(key.WithKeys("up", "k")),
		LineDown:     key.NewBinding(key.WithKeys("down", "j")),
		PageUp:       key.NewBinding(key.WithKeys("b", "pgup")),
		PageDown:     key.NewBinding(key.WithKeys("f", "pgdown", "space")),
		HalfPageUp:   key.NewBinding(key.WithKeys("u", "ctrl+u")),
		HalfPageDown: key.NewBinding(key.WithKeys("d", "ctrl+d")),
		GotoTop:      key.NewBinding(key.WithKeys("home", "g")),
		GotoBottom:   key.NewBinding(key.WithKeys("end", "G")),
	}
}

func newSelectableTable(columns []column, styles tableStyleSet, styleFunc func(rowIndex, col int, value string) lipgloss.Style) selectableTable {
	return selectableTable{
		columns:   columns,
		cursor:    -1,
		KeyMap:    defaultTableKeyMap(),
		styles:    styles,
		styleFunc: styleFunc,
	}
}

func (m *selectableTable) SetStyles(styles tableStyleSet) {
	m.styles = styles
}

func (m *selectableTable) SetColumns(columns []column) {
	m.columns = columns
}

func (m *selectableTable) SetRows(rows []row) {
	m.rows = rows
	if len(m.rows) == 0 {
		m.cursor = -1
		m.offset = 0
		return
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor >= len(m.rows) {
		m.cursor = len(m.rows) - 1
	}
	m.ensureVisible()
}

// SetWidth is a no-op. A row is as wide as its columns.
func (m *selectableTable) SetWidth(int) {}

// SetHeight reserves one line for the header the panes used to strip off the
// bubbles table. The returned view is only the body, and it has h-1 lines.
func (m *selectableTable) SetHeight(h int) {
	m.bodyLines = h - 1
	if m.bodyLines < 0 {
		m.bodyLines = 0
	}
	m.ensureVisible()
}

func (m *selectableTable) SetCursor(n int) {
	if len(m.rows) == 0 {
		m.cursor = -1
		m.offset = 0
		return
	}
	m.cursor = clampInt(n, 0, len(m.rows)-1)
	m.ensureVisible()
}

func (m selectableTable) Cursor() int {
	return m.cursor
}

func (m selectableTable) Rows() []row {
	return m.rows
}

func (m *selectableTable) MoveUp(n int) {
	if n <= 0 || len(m.rows) == 0 {
		return
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	m.cursor = clampInt(m.cursor-n, 0, len(m.rows)-1)
	m.ensureVisible()
}

func (m *selectableTable) MoveDown(n int) {
	if n <= 0 || len(m.rows) == 0 {
		return
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	m.cursor = clampInt(m.cursor+n, 0, len(m.rows)-1)
	m.ensureVisible()
}

func (m *selectableTable) ensureVisible() {
	if m.cursor < 0 || m.bodyLines <= 0 || len(m.rows) == 0 {
		m.offset = 0
		return
	}
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+m.bodyLines {
		m.offset = m.cursor - m.bodyLines + 1
	}
	maxOffset := len(m.rows) - m.bodyLines
	if maxOffset < 0 {
		maxOffset = 0
	}
	if m.offset < 0 {
		m.offset = 0
	}
	if m.offset > maxOffset {
		m.offset = maxOffset
	}
}

// visibleRow maps a line in the rendered body to a row index.
// line 0 is the first row currently on screen.
func (m selectableTable) visibleRow(line int) int {
	if line < 0 {
		return -1
	}
	return m.offset + line
}

func (m selectableTable) Update(msg tea.Msg) (selectableTable, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return m, nil
	}
	switch {
	case key.Matches(keyMsg, m.KeyMap.LineUp):
		m.MoveUp(1)
	case key.Matches(keyMsg, m.KeyMap.LineDown):
		m.MoveDown(1)
	case key.Matches(keyMsg, m.KeyMap.PageUp):
		m.MoveUp(m.bodyLines)
	case key.Matches(keyMsg, m.KeyMap.PageDown):
		m.MoveDown(m.bodyLines)
	case key.Matches(keyMsg, m.KeyMap.HalfPageUp):
		m.MoveUp(m.bodyLines / 2)
	case key.Matches(keyMsg, m.KeyMap.HalfPageDown):
		m.MoveDown(m.bodyLines / 2)
	case key.Matches(keyMsg, m.KeyMap.GotoTop):
		if m.cursor > 0 {
			m.MoveUp(m.cursor)
		}
	case key.Matches(keyMsg, m.KeyMap.GotoBottom):
		m.MoveDown(len(m.rows))
	}
	return m, nil
}

func (m selectableTable) View() string {
	if m.bodyLines <= 0 || len(m.rows) == 0 {
		return ""
	}
	end := m.offset + m.bodyLines
	if end > len(m.rows) {
		end = len(m.rows)
	}
	if m.offset >= end {
		return ""
	}
	lines := make([]string, 0, end-m.offset)
	for i := m.offset; i < end; i++ {
		lines = append(lines, m.renderRow(i))
	}
	return strings.Join(lines, "\n")
}

func (m selectableTable) renderRow(r int) string {
	cells := make([]string, 0, len(m.columns))
	for i, value := range m.rows[r] {
		if i >= len(m.columns) || m.columns[i].Width <= 0 {
			continue
		}
		cellStyle := m.styles.Cell
		if m.styleFunc != nil {
			cellStyle = m.styleFunc(r, i, value)
			if r == m.cursor {
				cellStyle = cellStyle.Inherit(m.styles.Selected)
			}
		}
		fitted := lipgloss.NewStyle().
			Width(m.columns[i].Width).
			MaxWidth(m.columns[i].Width).
			Inline(true)
		rendered := cellStyle.Render(fitted.Render(ansi.Truncate(value, m.columns[i].Width, "…")))
		cells = append(cells, rendered)
	}
	line := lipgloss.JoinHorizontal(lipgloss.Top, cells...)
	if r == m.cursor {
		return m.styles.Selected.Render(line)
	}
	return line
}

func clampInt(v, low, high int) int {
	return min(max(v, low), high)
}
