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
	"github.com/gabrielfu/refire/internal"
	"github.com/gabrielfu/refire/tui/messages"
	"github.com/gabrielfu/refire/tui/states"
	"github.com/gabrielfu/refire/tui/styles"
	"github.com/gabrielfu/refire/tui/views"
)

type responsePaneTab int

const (
	responseBodyTab responsePaneTab = iota
	responseHeadersTab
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

	historyListLines   int
	historyHeaderLines int
	historyBodyLines   int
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
		tab:          responseBodyTab,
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
	m.layout()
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
		footer = append(footer, "enter: body", tableFooter(&m.historyTable))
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
		case "enter":
			if m.tab == responseHistoryTab && len(m.rctx.History()) > 0 {
				m.tab = responseBodyTab
				return nil
			}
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
	return []string{"Body", "Headers", "History"}
}

// ShowingHistory reports whether the history list is the visible tab.
func (m *ResponsePaneModel) ShowingHistory() bool {
	return m.tab == responseHistoryTab
}

// Click handles a left click. x and y are inside the pane border.
// y 0 is the tab line. The status line sits above the rows.

func (m *ResponsePaneModel) Click(x, y int) {
	m.layout()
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
		line := y - 3
		if line < 0 || line >= m.historyListLines {
			return
		}
		n := len(m.rctx.History())
		index := visibleTableRow(m.historyTable, line)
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
	m.layout()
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

func (m *ResponsePaneModel) View() string {
	m.layout()
	text := m.renderTabBar()
	text += m.renderStatusDuration()
	switch m.tab {
	case responseHeadersTab:
		text += m.table.View()
	case responseBodyTab:
		text += m.viewport.View()
	case responseHistoryTab:
		text += m.renderHistory()
	}
	return styles.RenderIn(m.generateStyle(), text)
}

// layout sizes the history list and the selected attempt under it.
// Headers and Body keep the full pane.
func (m *ResponsePaneModel) layout() {
	if m.height <= 0 {
		return
	}
	if m.tab != responseHistoryTab {
		m.historyListLines = 0
		m.historyHeaderLines = 0
		m.historyBodyLines = 0
		m.historyTable.SetHeight(m.height - 2)
		m.viewport.SetHeight(max(m.height-3, 0))
		return
	}
	rows := len(m.rctx.History())
	headers := 0
	if resp := m.rctx.Response(); resp != nil {
		headers = len(resp.Headers)
	}
	listLines, headerLines, bodyLines := historySplit(m.height, rows, headers)
	m.historyListLines = listLines
	m.historyHeaderLines = headerLines
	m.historyBodyLines = bodyLines
	if listLines < 1 {
		listLines = 1
	}
	m.historyTable.SetHeight(listLines + 1)
	m.viewport.SetHeight(max(bodyLines, 1))
}

func (m ResponsePaneModel) renderHistory() string {
	parts := make([]string, 0, 4)
	if list := m.historyTable.View(); list != "" {
		parts = append(parts, list)
	}
	if m.historyHeaderLines > 0 || m.historyBodyLines > 0 {
		parts = append(parts, m.detailRule())
	}
	if preview := m.renderHeaderPreview(); preview != "" {
		parts = append(parts, preview)
	}
	if m.historyBodyLines > 0 {
		if body := m.viewport.View(); body != "" {
			parts = append(parts, body)
		}
	}
	return strings.Join(parts, "\n")
}

func (m ResponsePaneModel) detailRule() string {
	const label = " response "
	width := m.width
	if width <= len(label) {
		return label
	}
	side := (width - len(label)) / 2
	line := strings.Repeat(lipgloss.RoundedBorder().Bottom, side) + label + strings.Repeat(lipgloss.RoundedBorder().Bottom, width-side-len(label))
	if m.borderColor == "" {
		return line
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(m.borderColor)).Render(line)
}

func (m ResponsePaneModel) renderHeaderPreview() string {
	resp := m.rctx.Response()
	lines := m.historyHeaderLines
	if resp == nil || lines <= 0 || len(resp.Headers) == 0 {
		return ""
	}
	show := lines
	ellipsis := false
	if len(resp.Headers) > lines && lines > 1 {
		show = lines - 1
		ellipsis = true
	}
	limit := m.width
	if limit < 1 {
		limit = 1
	}
	out := make([]string, 0, lines)
	for i := 0; i < show && i < len(resp.Headers); i++ {
		line := resp.Headers[i].Key + ": " + resp.Headers[i].Value
		out = append(out, ansi.Truncate(line, limit, "…"))
	}
	if ellipsis {
		out = append(out, "…")
	}
	return strings.Join(out, "\n")
}

// historySplit divides the response pane while History is open.
// height is the pane content height. The result leaves room for the tab
// bar, the status line, and a rule above the selected attempt.
func historySplit(height, rows, headers int) (listLines, headerLines, bodyLines int) {
	available := height - 4
	if available < 1 {
		if rows > 0 {
			return 1, 0, 0
		}
		return 0, 0, 0
	}
	if rows == 0 {
		return 0, 0, 0
	}
	listCap := available / 2
	if listCap < 1 {
		listCap = 1
	}
	listLines = rows
	if listLines > listCap {
		listLines = listCap
	}
	rest := available - listLines
	if rest < 1 || headers <= 0 {
		bodyLines = max(rest, 0)
		return listLines, 0, bodyLines
	}
	headerLines = headers
	if headerLines > 4 {
		headerLines = 4
	}
	if headerLines >= rest {
		headerLines = rest - 1
	}
	if headerLines < 0 {
		headerLines = 0
	}
	bodyLines = rest - headerLines
	return listLines, headerLines, bodyLines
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
