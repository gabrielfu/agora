package panes

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/gabrielfu/refire/internal"
	"github.com/gabrielfu/refire/tui/dialogs"
	"github.com/gabrielfu/refire/tui/messages"
	"github.com/gabrielfu/refire/tui/states"
	"github.com/gabrielfu/refire/tui/styles"
	"github.com/gabrielfu/refire/tui/views"
)

var focusedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color(styles.FocusBorderColor))

type requestPaneTab int

const (
	requestParamsTab requestPaneTab = iota
	requestBodyTab
	requestHeadersTab
	requestAuthTab
)

func updateParamCmdFunc(cursor int, key string) dialogs.TextInputCmdFunc {
	return func(value string) tea.Cmd {
		return messages.UpdateRequestCmd(func(r *internal.Request) {
			r.UpdateParam(cursor, key, value)
		})
	}
}

var newParamCmdFunc dialogs.DoubleTextInputCmdFunc = func(key, value string) tea.Cmd {
	return messages.UpdateRequestCmd(func(r *internal.Request) {
		r.WithParam(key, value)
	})
}

func updateHeaderCmdFunc(cursor int, key string) dialogs.TextInputCmdFunc {
	return func(value string) tea.Cmd {
		return messages.UpdateRequestCmd(func(r *internal.Request) {
			r.UpdateHeader(cursor, key, value)
		})
	}
}

var updateBodyCmdFunc dialogs.TextAreaCmdFunc = func(body string) tea.Cmd {
	return messages.UpdateRequestCmd(func(r *internal.Request) {
		r.Body = body
	})
}

var newHeaderCmdFunc dialogs.DoubleTextInputCmdFunc = func(key, value string) tea.Cmd {
	return messages.UpdateRequestCmd(func(r *internal.Request) {
		r.WithHeader(key, value)
	})
}

func updateFormCmdFunc(cursor int, key string) dialogs.TextInputCmdFunc {
	return func(value string) tea.Cmd {
		return messages.UpdateRequestCmd(func(r *internal.Request) {
			r.UpdateForm(cursor, key, value)
		})
	}
}

var newFormCmdFunc dialogs.DoubleTextInputCmdFunc = func(key, value string) tea.Cmd {
	return messages.UpdateRequestCmd(func(r *internal.Request) {
		r.WithFormPair(key, value)
	})
}

type RequestPaneModel struct {
	width       int
	height      int
	borderColor string

	rctx *states.RequestContext
	dctx *states.DialogContext

	tab                   requestPaneTab
	textInputDialog       dialogs.TextInputDialog
	doubleTextInputDialog dialogs.DoubleTextInputDialog
	textAreaDialog        dialogs.TextAreaDialog
	selectListDialog      dialogs.SelectListDialog
	viewport              viewport.Model
	table                 selectableTable
}

func NewRequestPaneModel(rctx *states.RequestContext, dctx *states.DialogContext) RequestPaneModel {
	t := newSelectableTable(makeKeyValueColumns(0), tableStyles(), keyColumnStyle)
	t.KeyMap.HalfPageUp.SetEnabled(false)
	t.KeyMap.HalfPageDown.SetEnabled(false)
	return RequestPaneModel{
		rctx: rctx,
		dctx: dctx,
		tab:  requestParamsTab,
		textInputDialog: dialogs.NewTextInputDialog(
			64,
			[]string{"Param"},
			nil,
			nil,
			views.RequestPaneView,
		),
		doubleTextInputDialog: dialogs.NewDoubleTextInputDialog(
			64,
			[]string{"Key"},
			nil,
			[]string{"Value"},
			nil,
			nil,
			views.RequestPaneView,
		),
		textAreaDialog: dialogs.NewTextAreaDialog(
			64,
			7,
			[]string{"Body"},
			nil,
			nil,
			views.RequestPaneView,
		),
		selectListDialog: dialogs.NewSelectListDialog(views.RequestPaneView),
		table:            t,
		viewport:         viewport.New(),
	}
}

func (m *RequestPaneModel) SetWidth(width int) {
	m.width = width
	m.table.SetWidth(width)
	m.table.SetColumns(makeKeyValueColumns(width))
	m.viewport.SetWidth(width - 2)
}

func (m *RequestPaneModel) SetHeight(height int) {
	m.height = height
	m.layoutWidgets()
}

// layoutWidgets sizes the table and the body scroller for the visible tab.
// The body tab keeps one line for the type.
func (m *RequestPaneModel) layoutWidgets() {
	tableH := m.height - 1
	viewH := m.height - 2
	if m.tab == requestBodyTab {
		viewH = m.height - 3
		if m.bodyIsForm() {
			tableH = m.height - 2
		}
	}
	if viewH < 0 {
		viewH = 0
	}
	m.table.SetHeight(tableH)
	m.viewport.SetHeight(viewH)
}

func (m *RequestPaneModel) SetBorderColor(color string) {
	m.borderColor = color
}

func (m RequestPaneModel) renderTabBar() string {
	tabs := requestTabLabels()
	tabs[m.tab] = focusedStyle.Render(tabs[m.tab])
	separator := strings.Repeat(lipgloss.RoundedBorder().Bottom, m.width)
	separator = lipgloss.NewStyle().Foreground(lipgloss.Color(m.borderColor)).Render(separator)
	return strings.Join(tabs, " - ") + "\n" + separator + "\n"
}

func (m *RequestPaneModel) switchTab(direction int) {
	n := len(requestTabLabels())
	m.tab = requestPaneTab((int(m.tab) + direction + n) % n)
}

func (m RequestPaneModel) generateStyle() lipgloss.Style {
	var footer []string
	switch {
	case m.bodyIsForm():
		footer = append(footer, tableFooter(&m.table))
	case m.tab == requestBodyTab && m.viewport.TotalLineCount() > 0:
		footer = append(footer, fmt.Sprintf("%3.f%%", m.viewport.ScrollPercent()*100))
	case m.tab == requestParamsTab || m.tab == requestHeadersTab || m.tab == requestAuthTab:
		footer = append(footer, tableFooter(&m.table))
	}
	border := styles.GenerateBorder(
		lipgloss.RoundedBorder(),
		styles.GenerateBorderOption{
			Title:  []string{"[4]", "Request"},
			Footer: footer,
		},
		m.width,
	)
	// make the corner for the tab bar
	border.Left = border.Left + border.MiddleLeft + strings.Repeat(border.Left, m.height)
	border.Right = border.Right + border.MiddleRight + strings.Repeat(border.Right, m.height)
	return styles.SizedBorder(border, m.borderColor, m.width, m.height, true)
}

func (m *RequestPaneModel) handleUpdateParam() tea.Cmd {
	cursor, key, value, err := getKeyValueFromTableCursor(&m.table)
	if err != nil {
		return nil
	}
	m.textInputDialog.SetTitle([]string{"Param"})
	m.textInputDialog.SetCmdFunc(updateParamCmdFunc(cursor, key))
	m.textInputDialog.SetPrompt(focusedStyle.Render(key + "="))
	m.textInputDialog.SetValue(value)
	m.dctx.SetDialog(&m.textInputDialog)
	return m.textInputDialog.Focus()
}

func (m *RequestPaneModel) handleNewParam() tea.Cmd {
	m.doubleTextInputDialog.SetCmdFunc(newParamCmdFunc)
	m.doubleTextInputDialog.SetUpperValue("")
	m.doubleTextInputDialog.SetLowerValue("")
	m.dctx.SetDialog(&m.doubleTextInputDialog)
	return m.doubleTextInputDialog.FocusUpper()
}

func (m *RequestPaneModel) handleDeleteParam() tea.Cmd {
	cursor, _, _, err := getKeyValueFromTableCursor(&m.table)
	if err != nil {
		return nil
	}
	return messages.UpdateRequestCmd(func(r *internal.Request) {
		r.RemoveParamI(cursor)
	})
}

func (m *RequestPaneModel) handleUpdateHeader() tea.Cmd {
	cursor, key, value, err := getKeyValueFromTableCursor(&m.table)
	if err != nil {
		return nil
	}
	m.textInputDialog.SetTitle([]string{"Header"})
	m.textInputDialog.SetCmdFunc(updateHeaderCmdFunc(cursor, key))
	m.textInputDialog.SetPrompt(focusedStyle.Render(key + "="))
	m.textInputDialog.SetValue(value)
	m.dctx.SetDialog(&m.textInputDialog)
	return m.textInputDialog.Focus()
}

func (m *RequestPaneModel) handleNewHeader() tea.Cmd {
	m.doubleTextInputDialog.SetCmdFunc(newHeaderCmdFunc)
	m.doubleTextInputDialog.SetUpperValue("")
	m.doubleTextInputDialog.SetLowerValue("")
	m.dctx.SetDialog(&m.doubleTextInputDialog)
	return m.doubleTextInputDialog.FocusUpper()
}

func (m *RequestPaneModel) handleDeleteHeader() tea.Cmd {
	cursor, _, _, err := getKeyValueFromTableCursor(&m.table)
	if err != nil {
		return nil
	}
	return messages.UpdateRequestCmd(func(r *internal.Request) {
		r.RemoveHeaderI(cursor)
	})
}

func (m *RequestPaneModel) handleUpdateBody() tea.Cmd {
	if m.rctx.Empty() {
		return nil
	}
	request := m.rctx.Request()
	body := string(request.Body)
	m.textAreaDialog.SetCmdFunc(updateBodyCmdFunc)
	m.textAreaDialog.SetValue(body)
	m.dctx.SetDialog(&m.textAreaDialog)
	return m.textAreaDialog.Focus()
}

func (m *RequestPaneModel) handleDeleteBody() tea.Cmd {
	return messages.UpdateRequestCmd(func(r *internal.Request) {
		r.Body = ""
	})
}

func (m *RequestPaneModel) handleUpdateForm() tea.Cmd {
	cursor, key, value, err := getKeyValueFromTableCursor(&m.table)
	if err != nil {
		return nil
	}
	m.textInputDialog.SetTitle([]string{"Form"})
	m.textInputDialog.SetCmdFunc(updateFormCmdFunc(cursor, key))
	m.textInputDialog.SetPrompt(focusedStyle.Render(key + "="))
	m.textInputDialog.SetValue(value)
	m.dctx.SetDialog(&m.textInputDialog)
	return m.textInputDialog.Focus()
}

func (m *RequestPaneModel) handleNewForm() tea.Cmd {
	m.doubleTextInputDialog.SetCmdFunc(newFormCmdFunc)
	m.doubleTextInputDialog.SetUpperValue("")
	m.doubleTextInputDialog.SetLowerValue("")
	m.dctx.SetDialog(&m.doubleTextInputDialog)
	return m.doubleTextInputDialog.FocusUpper()
}

func (m *RequestPaneModel) handleDeleteForm() tea.Cmd {
	cursor, _, _, err := getKeyValueFromTableCursor(&m.table)
	if err != nil {
		return nil
	}
	return messages.UpdateRequestCmd(func(r *internal.Request) {
		r.RemoveFormI(cursor)
	})
}

func (m *RequestPaneModel) openBodyTypeDialog() tea.Cmd {
	options := []string{"JSON", "Text", "XML", "Form"}
	selected := 0
	current := m.rctx.Request().BodyTypeLabel()
	for i, option := range options {
		if option == current {
			selected = i
		}
	}
	m.selectListDialog.SetOptions("Type", options, selected, func(choice string) tea.Cmd {
		return messages.UpdateRequestCmd(func(r *internal.Request) {
			r.SetBodyType(internal.BodyTypeFromLabel(choice))
		})
	})
	m.dctx.SetDialog(&m.selectListDialog)
	return nil
}

func (m RequestPaneModel) bodyIsForm() bool {
	return m.tab == requestBodyTab && !m.rctx.Empty() && m.rctx.Request().EffectiveBodyType() == internal.BodyForm
}

func (m RequestPaneModel) bodyTypeLine() string {
	label := "JSON"
	if !m.rctx.Empty() {
		label = m.rctx.Request().BodyTypeLabel()
	}
	keyWidth := int(float64(m.width) * 0.4)
	if keyWidth < 1 {
		keyWidth = 1
	}
	key := lipgloss.NewStyle().
		Width(keyWidth).
		Foreground(lipgloss.Color(styles.KeyColor)).
		Bold(true).
		Render("Type")
	return key + label
}

type authRow struct {
	id    string
	label string
	value string
}

func authRows(auth internal.Auth) []authRow {
	rows := []authRow{{id: "type", label: "Type", value: auth.KindLabel()}}
	switch auth.Type {
	case internal.AuthAPIKey:
		rows = append(rows,
			authRow{id: "key", label: "Key", value: auth.Key},
			authRow{id: "value", label: "Value", value: auth.Value},
			authRow{id: "in", label: "Add to", value: auth.InLabel()},
		)
	case internal.AuthBasic:
		rows = append(rows,
			authRow{id: "username", label: "Username", value: auth.Username},
			authRow{id: "password", label: "Password", value: auth.Password},
		)
	case internal.AuthBearer:
		rows = append(rows, authRow{id: "token", label: "Token", value: auth.Token})
	}
	return rows
}

func (m *RequestPaneModel) authAtCursor() (authRow, bool) {
	if m.rctx.Empty() {
		return authRow{}, false
	}
	rows := authRows(m.rctx.Request().Auth)
	cursor := m.table.Cursor()
	if cursor < 0 || cursor >= len(rows) {
		return authRow{}, false
	}
	return rows[cursor], true
}

func (m *RequestPaneModel) handleEditAuth() tea.Cmd {
	row, ok := m.authAtCursor()
	if !ok {
		return nil
	}
	switch row.id {
	case "type":
		return m.openAuthKindDialog()
	case "in":
		return m.openAuthInDialog()
	default:
		return m.openAuthFieldDialog(row)
	}
}

func (m *RequestPaneModel) openAuthKindDialog() tea.Cmd {
	options := []string{"No auth", "API key", "Basic", "Bearer"}
	selected := 0
	current := m.rctx.Request().Auth.KindLabel()
	for i, option := range options {
		if option == current {
			selected = i
		}
	}
	m.selectListDialog.SetOptions("Type", options, selected, func(choice string) tea.Cmd {
		return messages.UpdateRequestCmd(func(r *internal.Request) {
			kind, ok := internal.AuthKindFromLabel(choice)
			if !ok {
				return
			}
			r.Auth.SetKind(kind)
		})
	})
	m.dctx.SetDialog(&m.selectListDialog)
	return nil
}

func (m *RequestPaneModel) openAuthInDialog() tea.Cmd {
	options := []string{"Header", "Query"}
	selected := 0
	if m.rctx.Request().Auth.In == internal.AuthInQuery {
		selected = 1
	}
	m.selectListDialog.SetOptions("Add to", options, selected, func(choice string) tea.Cmd {
		return messages.UpdateRequestCmd(func(r *internal.Request) {
			r.Auth.In = internal.AuthInFromLabel(choice)
		})
	})
	m.dctx.SetDialog(&m.selectListDialog)
	return nil
}

func (m *RequestPaneModel) openAuthFieldDialog(row authRow) tea.Cmd {
	id := row.id
	m.textInputDialog.SetTitle([]string{row.label})
	m.textInputDialog.SetCmdFunc(func(value string) tea.Cmd {
		return messages.UpdateRequestCmd(func(r *internal.Request) {
			r.Auth.SetField(id, value)
		})
	})
	m.textInputDialog.SetPrompt("")
	m.textInputDialog.SetValue(row.value)
	m.dctx.SetDialog(&m.textInputDialog)
	return m.textInputDialog.Focus()
}

func (m *RequestPaneModel) handleDeleteAuth() tea.Cmd {
	row, ok := m.authAtCursor()
	if !ok {
		return nil
	}
	id := row.id
	return messages.UpdateRequestCmd(func(r *internal.Request) {
		r.Auth.Clear(id)
	})
}

// HintKind selects the footer keys for the visible tab.
// "auth", "body", and "form" have their own keys. Anything else uses the
// param and header keys.
func (m RequestPaneModel) HintKind() string {
	switch m.tab {
	case requestAuthTab:
		return "auth"
	case requestBodyTab:
		if m.bodyIsForm() {
			return "form"
		}
		return "body"
	default:
		return ""
	}
}

// Refresh refreshes the table items based on the current tab.
func (m *RequestPaneModel) Refresh() {
	rows := make([]row, 0)
	if m.rctx.Empty() {
		m.viewport.SetContent("")
		m.table.SetRows(rows)
		m.layoutWidgets()
		return
	}
	switch m.tab {
	case requestParamsTab:
		for _, kv := range m.rctx.Request().Params {
			rows = append(rows, row{kv.Key, kv.Value})
		}
		m.table.SetRows(rows)
	case requestHeadersTab:
		for _, kv := range m.rctx.Request().Headers {
			rows = append(rows, row{kv.Key, kv.Value})
		}
		m.table.SetRows(rows)
	case requestAuthTab:
		for _, field := range authRows(m.rctx.Request().Auth) {
			rows = append(rows, row{field.label, field.value})
		}
		m.table.SetRows(rows)
	case requestBodyTab:
		if m.bodyIsForm() {
			for _, kv := range m.rctx.Request().Form {
				rows = append(rows, row{kv.Key, kv.Value})
			}
			m.table.SetRows(rows)
			m.viewport.SetContent("")
			break
		}
		body := m.rctx.Request().Body
		if m.rctx.Request().EffectiveBodyType() == internal.BodyJSON {
			body = styles.ColorizeJsonIfValid(body)
		}
		m.viewport.SetContent(body)
	default:
		m.table.SetRows(rows)
	}
	m.layoutWidgets()
}

func (m *RequestPaneModel) Update(msg tea.Msg) tea.Cmd {
	var refresh bool
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if m.dctx.Empty() {
			switch msg.String() {
			case "esc":
				return messages.SetFocusCmd(views.CollectionPaneView)
			case "[", "shift+tab":
				m.switchTab(-1)
				refresh = true
			case "]", "tab":
				m.switchTab(1)
				refresh = true
			}

			if !m.rctx.Empty() {
				switch msg.String() {
				case "x":
					return messages.ExecuteRequestCmd
				case "enter":
					switch m.tab {
					case requestParamsTab:
						return m.handleUpdateParam()
					case requestHeadersTab:
						return m.handleUpdateHeader()
					case requestBodyTab:
						if m.bodyIsForm() {
							return m.handleUpdateForm()
						}
						return m.handleUpdateBody()
					case requestAuthTab:
						return m.handleEditAuth()
					}
				case "n":
					switch m.tab {
					case requestParamsTab:
						return m.handleNewParam()
					case requestHeadersTab:
						return m.handleNewHeader()
					case requestBodyTab:
						if m.bodyIsForm() {
							return m.handleNewForm()
						}
						return m.handleUpdateBody()
					}
				case "d":
					switch m.tab {
					case requestParamsTab:
						return m.handleDeleteParam()
					case requestHeadersTab:
						return m.handleDeleteHeader()
					case requestBodyTab:
						if m.bodyIsForm() {
							return m.handleDeleteForm()
						}
						return m.handleDeleteBody()
					case requestAuthTab:
						return m.handleDeleteAuth()
					}
				case "t":
					if m.tab == requestBodyTab {
						return m.openBodyTypeDialog()
					}
				}
			}
		}
	}
	if refresh {
		m.Refresh()
		return nil
	}
	return m.updateVisible(msg)
}

// updateVisible sends the message to the widget on the current tab.
// Params, headers, auth, and a form body show the table. A text body shows
// the scroller.
func (m *RequestPaneModel) updateVisible(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	if m.tab == requestBodyTab && !m.bodyIsForm() {
		m.viewport, cmd = m.viewport.Update(msg)
		return cmd
	}
	m.table, cmd = m.table.Update(msg)
	return cmd
}

func (m *RequestPaneModel) Blur() {
	m.table.SetStyles(tableBlurStyles())
}

func (m *RequestPaneModel) Focus() {
	m.table.SetStyles(tableStyles())
}

func requestTabLabels() []string {
	return []string{"Params", "Body", "Headers", "Auth"}
}

// Click handles a left click. x and y are inside the pane border.
// y 0 is the tab line. Data rows start two lines below that.
func (m *RequestPaneModel) Click(x, y int) {
	if y == 0 {
		tab := tabIndex(requestTabLabels(), x)
		if tab < 0 || requestPaneTab(tab) == m.tab {
			return
		}
		m.tab = requestPaneTab(tab)
		m.Refresh()
		return
	}
	if y < 2 || m.rctx.Empty() {
		return
	}
	if m.tab == requestBodyTab && !m.bodyIsForm() {
		return
	}
	rowLine := y - 2
	if m.bodyIsForm() {
		if y < 3 {
			return
		}
		rowLine = y - 3
	}
	var n int
	switch m.tab {
	case requestParamsTab:
		n = len(m.rctx.Request().Params)
	case requestHeadersTab:
		n = len(m.rctx.Request().Headers)
	case requestAuthTab:
		n = len(authRows(m.rctx.Request().Auth))
	case requestBodyTab:
		n = len(m.rctx.Request().Form)
	}
	index := visibleTableRow(m.table, rowLine)
	if index < 0 || index >= n {
		return
	}
	m.table.SetCursor(index)
}

// Scroll moves the body or the active table by delta lines.
func (m *RequestPaneModel) Scroll(delta int) {
	if delta == 0 {
		return
	}
	if m.tab == requestBodyTab && !m.bodyIsForm() {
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

func (m RequestPaneModel) View() string {
	var text string
	text = m.renderTabBar()
	if !m.rctx.Empty() {
		switch m.tab {
		case requestParamsTab, requestHeadersTab, requestAuthTab:
			text += m.table.View()
		case requestBodyTab:
			text += m.bodyTypeLine() + "\n"
			if m.bodyIsForm() {
				text += m.table.View()
			} else {
				text += m.viewport.View()
			}
		}
	}
	return styles.RenderIn(m.generateStyle(), text)
}
