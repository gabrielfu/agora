package panes

import (
	"fmt"
	"strings"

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
)

type ResponsePaneModel struct {
	width       int
	height      int
	borderColor string

	rctx        *states.RequestContext
	fingerprint string

	tab      responsePaneTab
	viewport viewport.Model
	table    selectableTable
}

func NewResponsePaneModel(rctx *states.RequestContext) ResponsePaneModel {
	t := newSelectableTable(makeKeyValueColumns(0), tableStyles(), keyColumnStyle)
	t.KeyMap.HalfPageUp.SetEnabled(false)
	t.KeyMap.HalfPageDown.SetEnabled(false)
	return ResponsePaneModel{
		rctx:     rctx,
		tab:      responseHeadersTab,
		table:    t,
		viewport: viewport.New(),
	}
}

func (m *ResponsePaneModel) SetWidth(width int) {
	m.width = width
	m.table.SetWidth(width)
	m.table.SetColumns(makeKeyValueColumns(width))
	m.viewport.SetWidth(width - 2)
}

func (m *ResponsePaneModel) SetHeight(height int) {
	m.height = height
	m.table.SetHeight(height - 2)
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
	m.tab = responsePaneTab((int(m.tab) + direction + 2) % 2)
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

func (m ResponsePaneModel) renderStatusDuration() string {
	status, statusColor := m.renderStatus()
	duration := m.renderDuration()

	widthForStatus := m.width - ansi.StringWidth(duration) - 2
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
	duration = lipgloss.NewStyle().
		MaxHeight(1).
		Foreground(lipgloss.Color(statusColor)).
		Render(duration)
	return status + spaces + duration + "\n"
}

func (m ResponsePaneModel) generateStyle() lipgloss.Style {
	var footer []string
	if m.tab == responseBodyTab && m.viewport.TotalLineCount() > 0 {
		footer = append(footer, fmt.Sprintf("%3.f%%", m.viewport.ScrollPercent()*100))
	} else if m.tab == responseHeadersTab {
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
	rows := make([]row, 0)
	if m.rctx.Empty() {
		m.fingerprint = ""
		m.viewport.SetContent("")
		m.table.SetRows(rows)
		return
	}

	if m.fingerprint != m.rctx.Fingerprint() {
		m.fingerprint = m.rctx.Fingerprint()

		var text string
		if err := m.rctx.Error(); err != nil {
			text = err.Error()
		} else if m.rctx.Response() != nil {
			text = m.rctx.Response().String()
		}
		text = styles.ColorizeJsonIfValid(text)
		text = lipgloss.NewStyle().Width(m.width - 2).Render(text)
		m.viewport.SetContent(text)

		if m.rctx.Response() != nil {
			for _, kv := range m.rctx.Response().Headers {
				rows = append(rows, row{kv.Key, kv.Value})
			}
		}
		m.table.SetRows(rows)
	}
}

func (m *ResponsePaneModel) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			return messages.SetFocusCmd(views.CollectionPaneView)
		case "[", "shift+tab":
			m.switchTab(-1)
		case "]", "tab":
			m.switchTab(1)
		}
	}
	return m.updateVisible(msg)
}

// updateVisible sends the message to the widget on the current tab.
// Headers shows the table. Body shows the scroller.
func (m *ResponsePaneModel) updateVisible(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	if m.tab == responseBodyTab {
		m.viewport, cmd = m.viewport.Update(msg)
		return cmd
	}
	m.table, cmd = m.table.Update(msg)
	return cmd
}

// Invalidate forces the next Refresh to rebuild the wrapped body.
func (m *ResponsePaneModel) Invalidate() {
	m.fingerprint = ""
}

func (m *ResponsePaneModel) Blur() {
	m.table.SetStyles(tableBlurStyles())
}

func (m *ResponsePaneModel) Focus() {
	m.table.SetStyles(tableStyles())
}

func responseTabLabels() []string {
	return []string{"Headers", "Body"}
}

// Click handles a left click. x and y are inside the pane border.
// y 0 is the tab line. The status line sits above the header rows.
func (m *ResponsePaneModel) Click(x, y int) {
	if y == 0 {
		tab := tabIndex(responseTabLabels(), x)
		if tab < 0 || responsePaneTab(tab) == m.tab {
			return
		}
		m.tab = responsePaneTab(tab)
		return
	}
	if y < 3 || m.tab != responseHeadersTab {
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

// Scroll moves the body or the header table by delta lines.
func (m *ResponsePaneModel) Scroll(delta int) {
	if delta == 0 {
		return
	}
	if m.tab == responseBodyTab {
		if delta < 0 {
			m.viewport.ScrollUp(-delta)
		} else {
			m.viewport.ScrollDown(delta)
		}
		return
	}
	if delta < 0 {
		m.table.MoveUp(-delta)
	} else {
		m.table.MoveDown(delta)
	}
}

func (m ResponsePaneModel) View() string {
	var text string
	text = m.renderTabBar()
	text += m.renderStatusDuration()
	switch m.tab {
	case responseHeadersTab:
		text += m.table.View()
	case responseBodyTab:
		text += m.viewport.View()
	}
	return styles.RenderIn(m.generateStyle(), text)
}
