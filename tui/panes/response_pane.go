package panes

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/gabrielfu/agora/internal"
	"github.com/gabrielfu/agora/tui/messages"
	"github.com/gabrielfu/agora/tui/states"
	"github.com/gabrielfu/agora/tui/styles"
	"github.com/gabrielfu/agora/tui/views"
)

type responsePaneTab int

const (
	responseHeadersTab responsePaneTab = iota
	responseBodyTab
	responseHistoryTab
	responseTabCount
)

type ResponsePaneModel struct {
	width       int
	height      int
	borderColor string

	rctx        *states.RequestContext
	fingerprint string
	historyKey  string

	tab          responsePaneTab
	viewport     viewport.Model
	table        selectableTable
	historyTable selectableTable
}

func NewResponsePaneModel(rctx *states.RequestContext) ResponsePaneModel {
	t := newSelectableTable(makeKeyValueColumns(0), tableStyles(), keyColumnStyle)
	t.KeyMap.HalfPageUp.SetEnabled(false)
	t.KeyMap.HalfPageDown.SetEnabled(false)
	history := newSelectableTable(makeHistoryColumns(0), tableStyles(), historyStatusStyle)
	history.KeyMap.HalfPageUp.SetEnabled(false)
	history.KeyMap.HalfPageDown.SetEnabled(false)
	return ResponsePaneModel{
		rctx:         rctx,
		tab:          responseHeadersTab,
		table:        t,
		historyTable: history,
		viewport:     viewport.New(),
	}
}

func (m *ResponsePaneModel) SetWidth(width int) {
	m.width = width
	m.table.SetWidth(width)
	m.table.SetColumns(makeKeyValueColumns(width))
	m.historyTable.SetWidth(width)
	m.historyTable.SetColumns(makeHistoryColumns(width))
	m.viewport.SetWidth(width - 2)
}

func (m *ResponsePaneModel) SetHeight(height int) {
	m.height = height
	m.table.SetHeight(height - 2)
	m.historyTable.SetHeight(height - 2)
	m.viewport.SetHeight(height - 3)
}

func (m *ResponsePaneModel) SetBorderColor(color string) {
	m.borderColor = color
}

func (m ResponsePaneModel) renderTabBar() string {
	tabs := responseTabLabels()
	tabs[m.tab] = focusedStyle.Render(tabs[m.tab])
	separator := strings.Repeat(lipgloss.RoundedBorder().Bottom, m.width)
	separator = lipgloss.NewStyle().Foreground(lipgloss.Color(m.borderColor)).Render(separator)
	return strings.Join(tabs, " - ") + "\n" + separator + "\n"
}

func (m *ResponsePaneModel) switchTab(direction int) {
	m.tab = responsePaneTab((int(m.tab) + direction + int(responseTabCount)) % int(responseTabCount))
}

func (m ResponsePaneModel) renderStatus() (text, color string) {
	if m.rctx.Empty() {
		return "", styles.DefaultBorderColor
	}
	if err := m.rctx.Error(); err != nil {
		text = "Error"
		color = styles.StatusErrorColor
	} else if m.rctx.Response() != nil {
		statusCode := m.rctx.Response().StatusCode
		text = fmt.Sprintf("%d %s", statusCode, internal.StatusText(statusCode))
		color = styles.StatusCodeColor(statusCode)
	} else {
		return "", styles.DefaultBorderColor
	}
	return
}

func (m ResponsePaneModel) renderDuration() (text string) {
	if m.rctx.Response() == nil {
		return ""
	}
	text = m.rctx.Duration().String()
	return
}

func (m ResponsePaneModel) selectionPosition() string {
	n := len(m.rctx.History())
	index := m.rctx.Selected()
	if index <= 0 || index >= n {
		return ""
	}
	return fmt.Sprintf("%d/%d", index+1, n)
}

func (m ResponsePaneModel) renderRightStatus() string {
	duration := m.renderDuration()
	position := m.selectionPosition()
	switch {
	case duration != "" && position != "":
		return duration + "  " + position
	case duration != "":
		return duration
	default:
		return position
	}
}

func (m ResponsePaneModel) renderStatusDuration() string {
	status, statusColor := m.renderStatus()
	right := m.renderRightStatus()

	widthForStatus := m.width - ansi.StringWidth(right) - 2
	if widthForStatus < 0 {
		status = ""
	} else if widthForStatus < ansi.StringWidth(status) {
		status = ansi.Truncate(status, widthForStatus, "…")
	}
	numSpaces := widthForStatus - ansi.StringWidth(status)
	spaces := "  "
	if numSpaces > 0 {
		spaces += strings.Repeat(" ", numSpaces)
	}
	status = lipgloss.NewStyle().
		MaxHeight(1).
		Foreground(lipgloss.Color(statusColor)).
		Render(status)
	right = lipgloss.NewStyle().
		MaxHeight(1).
		Foreground(lipgloss.Color(statusColor)).
		Render(right)
	return status + spaces + right + "\n"
}

func (m ResponsePaneModel) generateStyle() lipgloss.Style {
	var footer []string
	switch m.tab {
	case responseBodyTab:
		if m.viewport.TotalLineCount() > 0 {
			footer = append(footer, fmt.Sprintf("%3.f%%", m.viewport.ScrollPercent()*100))
		}
	case responseHistoryTab:
		footer = append(footer, tableFooter(&m.historyTable))
	default:
		footer = append(footer, tableFooter(&m.table))
	}
	border := styles.GenerateBorder(
		lipgloss.RoundedBorder(),
		styles.GenerateBorderOption{Title: []string{"[5]", "Response"}, Footer: footer},
		m.width,
	)
	// make the corner for the tab bar
	border.Left = border.Left + border.MiddleLeft + strings.Repeat(border.Left, m.height)
	border.Right = border.Right + border.MiddleRight + strings.Repeat(border.Right, m.height)
	return styles.SizedBorder(border, m.borderColor, m.width, m.height, true)
}

func (m *ResponsePaneModel) Refresh() {
	if m.rctx.Empty() {
		m.fingerprint = ""
		m.historyKey = ""
		m.viewport.SetContent("")
		m.table.SetRows(nil)
		m.historyTable.SetRows(nil)
		return
	}

	m.refreshHistory()

	if m.fingerprint == m.rctx.Fingerprint() {
		return
	}
	m.fingerprint = m.rctx.Fingerprint()

	var text string
	if err := m.rctx.Error(); err != nil {
		text = err.Error()
	} else if m.rctx.Response() != nil {
		text = m.rctx.Response().String()
	}
	text = styles.ColorizeJsonIfValid(text)
	if entry, ok := m.rctx.SelectedEntry(); ok && entry.Truncated {
		if text != "" {
			text += "\n"
		}
		text += "body truncated"
	}
	text = lipgloss.NewStyle().Width(m.width - 2).Render(text)
	m.viewport.SetContent(text)

	rows := make([]row, 0)
	if m.rctx.Response() != nil {
		for _, kv := range m.rctx.Response().Headers {
			rows = append(rows, row{kv.Key, kv.Value})
		}
	}
	m.table.SetRows(rows)
}

func (m *ResponsePaneModel) refreshHistory() {
	entries := m.rctx.History()
	key := historyKey(entries)
	if key == m.historyKey {
		return
	}
	m.historyKey = key
	rows := make([]row, 0, len(entries))
	for _, entry := range entries {
		rows = append(rows, row{
			formatHistoryTime(entry.At),
			formatHistoryStatus(entry),
			formatHistoryDuration(entry),
		})
	}
	m.historyTable.SetRows(rows)
	m.historyTable.SetCursor(m.rctx.Selected())
}

func (m *ResponsePaneModel) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			return messages.SetFocusCmd(views.CollectionPaneView)
		case "[", "shift+tab":
			m.switchTab(-1)
			return nil
		case "]", "tab":
			m.switchTab(1)
			return nil
		}
	}
	return m.updateVisible(msg)
}

// updateVisible sends the message to the widget on the current tab.
// Headers shows the header table. Body shows the scroller.
// History shows attempts and selects the row under the cursor.
func (m *ResponsePaneModel) updateVisible(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	switch m.tab {
	case responseBodyTab:
		m.viewport, cmd = m.viewport.Update(msg)
	case responseHistoryTab:
		m.historyTable, cmd = m.historyTable.Update(msg)
		m.syncHistorySelection()
	default:
		m.table, cmd = m.table.Update(msg)
	}
	return cmd
}

func (m *ResponsePaneModel) syncHistorySelection() {
	index := m.historyTable.Cursor()
	if index < 0 {
		return
	}
	m.rctx.Select(index)
}

// Invalidate forces the next Refresh to rebuild the wrapped body.
func (m *ResponsePaneModel) Invalidate() {
	m.fingerprint = ""
}

func (m *ResponsePaneModel) Blur() {
	m.table.SetStyles(tableBlurStyles())
	m.historyTable.SetStyles(tableBlurStyles())
}

func (m *ResponsePaneModel) Focus() {
	m.table.SetStyles(tableStyles())
	m.historyTable.SetStyles(tableStyles())
}

func responseTabLabels() []string {
	return []string{"Headers", "Body", "History"}
}

// Click handles a left click. x and y are inside the pane border.
// y 0 is the tab line. The status line sits above the rows.
func (m *ResponsePaneModel) Click(x, y int) {
	if y == 0 {
		tab := tabIndex(responseTabLabels(), x)
		if tab < 0 || responsePaneTab(tab) == m.tab {
			return
		}
		m.tab = responsePaneTab(tab)
		return
	}
	if y < 3 || m.tab == responseBodyTab {
		return
	}
	if m.tab == responseHistoryTab {
		n := len(m.rctx.History())
		index := visibleTableRow(m.historyTable, y-3)
		if index < 0 || index >= n {
			return
		}
		m.historyTable.SetCursor(index)
		m.syncHistorySelection()
		return
	}
	n := 0
	if !m.rctx.Empty() && m.rctx.Response() != nil {
		n = len(m.rctx.Response().Headers)
	}
	index := visibleTableRow(m.table, y-3)
	if index < 0 || index >= n {
		return
	}
	m.table.SetCursor(index)
}

// Scroll moves the body, the header table, or the history table by delta lines.
func (m *ResponsePaneModel) Scroll(delta int) {
	if delta == 0 {
		return
	}
	switch m.tab {
	case responseBodyTab:
		if delta < 0 {
			m.viewport.ScrollUp(-delta)
		} else {
			m.viewport.ScrollDown(delta)
		}
	case responseHistoryTab:
		if delta < 0 {
			m.historyTable.MoveUp(-delta)
		} else {
			m.historyTable.MoveDown(delta)
		}
		m.syncHistorySelection()
	default:
		if delta < 0 {
			m.table.MoveUp(-delta)
		} else {
			m.table.MoveDown(delta)
		}
	}
}

func (m ResponsePaneModel) View() string {
	text := m.renderTabBar()
	text += m.renderStatusDuration()
	switch m.tab {
	case responseHeadersTab:
		text += m.table.View()
	case responseBodyTab:
		text += m.viewport.View()
	case responseHistoryTab:
		text += m.historyTable.View()
	}
	return styles.RenderIn(m.generateStyle(), text)
}

func makeHistoryColumns(width int) []column {
	const timeW = 11
	const statusW = 5
	durW := width - timeW - statusW
	if durW < 1 {
		durW = 1
	}
	return []column{
		{Title: "Time", Width: timeW},
		{Title: "Status", Width: statusW},
		{Title: "Duration", Width: durW},
	}
}

func historyStatusStyle(_, col int, value string) lipgloss.Style {
	if col != 1 || value == "" {
		return lipgloss.NewStyle()
	}
	color := styles.StatusErrorColor
	if code, err := strconv.Atoi(value); err == nil {
		color = styles.StatusCodeColor(code)
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(color))
}

func historyKey(entries []internal.HistoryEntry) string {
	var b strings.Builder
	for _, entry := range entries {
		b.WriteString(entry.ID)
		b.WriteByte('\n')
	}
	return b.String()
}

func formatHistoryTime(at time.Time) string {
	if at.IsZero() {
		return ""
	}
	local := at.In(time.Local)
	now := time.Now().In(time.Local)
	if local.Year() == now.Year() && local.YearDay() == now.YearDay() {
		return local.Format("15:04:05")
	}
	return local.Format("01-02 15:04")
}

func formatHistoryStatus(entry internal.HistoryEntry) string {
	if entry.Error != "" {
		return "Error"
	}
	if entry.StatusCode == 0 {
		return ""
	}
	return strconv.Itoa(entry.StatusCode)
}

func formatHistoryDuration(entry internal.HistoryEntry) string {
	if entry.Error != "" || entry.StatusCode == 0 {
		return ""
	}
	return entry.Duration.String()
}
