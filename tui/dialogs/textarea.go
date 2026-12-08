package dialogs

import (
	"charm.land/bubbles/v2/textarea"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/gabrielfu/refire/tui/messages"
	"github.com/gabrielfu/refire/tui/styles"
	"github.com/gabrielfu/refire/tui/views"
)

type TextAreaCmdFunc func(string) tea.Cmd

type TextAreaDialog struct {
	width         int
	maxWidth      int
	height        int
	maxHeight     int
	title         []string
	footer        []string
	submitCmdFunc TextAreaCmdFunc // func to generate a Cmd that submits the input value
	exitView      views.View
	textArea      textarea.Model
}

func NewTextAreaDialog(maxWidth, maxHeight int, title, footer []string, submitCmdFunc TextAreaCmdFunc, exitView views.View) TextAreaDialog {
	t := textarea.New()
	t.Prompt = ""
	lineNumber := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	areaStyles := t.Styles()
	areaStyles.Focused.LineNumber = lineNumber
	areaStyles.Blurred.LineNumber = lineNumber
	t.SetStyles(areaStyles)
	t.SetWidth(maxWidth - 2)
	t.SetHeight(maxHeight)
	return TextAreaDialog{
		width:         maxWidth,
		maxWidth:      maxWidth,
		height:        maxHeight,
		maxHeight:     maxHeight,
		title:         title,
		footer:        footer,
		submitCmdFunc: submitCmdFunc,
		exitView:      exitView,
		textArea:      t,
	}
}

func (m *TextAreaDialog) SetValue(value string) {
	m.textArea.SetValue(value)
}

func (m *TextAreaDialog) Focus() tea.Cmd {
	return m.textArea.Focus()
}

func (m TextAreaDialog) generateStyle() lipgloss.Style {
	border := styles.GenerateBorder(
		lipgloss.RoundedBorder(),
		styles.GenerateBorderOption{Title: m.title, Footer: m.footer},
		m.width,
	)
	return styles.SizedBorder(border, styles.FocusBorderColor, m.width, m.height, true).Padding(0, 1)
}

func (m TextAreaDialog) exit() tea.Cmd {
	return messages.ExitDialogCmd(m.exitView)
}

func (m *TextAreaDialog) SetWidth(windowWidth int) {
	m.width = min(m.maxWidth, windowWidth-4)
	m.textArea.SetWidth(max(m.width-2, 1))
}

func (m *TextAreaDialog) SetHeight(windowHeight int) {
	m.height = min(m.maxHeight, windowHeight-7)
	m.textArea.SetHeight(max(m.height, 1))
}

func (m *TextAreaDialog) SetCmdFunc(cmdFunc TextAreaCmdFunc) {
	m.submitCmdFunc = cmdFunc
}

func (m *TextAreaDialog) Update(msg tea.Msg) (any, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+w":
			return m, tea.Batch(m.exit(), m.submitCmdFunc(m.textArea.Value()))
		case "tab":
			m.textArea.InsertString("  ")
		case "ctrl+c", "esc":
			return m, m.exit()
		}
	}
	m.textArea, cmd = m.textArea.Update(msg)
	return m, cmd
}

func (m *TextAreaDialog) View() string {
	return styles.RenderIn(m.generateStyle(), m.textArea.View())
}
