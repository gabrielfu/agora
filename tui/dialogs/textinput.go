package dialogs

import (
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/gabrielfu/refire/tui/messages"
	"github.com/gabrielfu/refire/tui/styles"
	"github.com/gabrielfu/refire/tui/views"
)

type TextInputCmdFunc func(string) tea.Cmd

type TextInputDialog struct {
	width         int
	maxWidth      int
	title         []string
	footer        []string
	submitCmdFunc TextInputCmdFunc // func to generate a Cmd that submits the input value
	exitView      views.View
	textInput     textinput.Model
}

func NewTextInputDialog(maxWidth int, title, footer []string, submitCmdFunc TextInputCmdFunc, exitView views.View) TextInputDialog {
	t := textinput.New()
	t.Prompt = ""
	t.SetWidth(fieldWidth(maxWidth, t.Prompt))
	return TextInputDialog{
		width:         maxWidth,
		maxWidth:      maxWidth,
		title:         title,
		footer:        footer,
		submitCmdFunc: submitCmdFunc,
		exitView:      exitView,
		textInput:     t,
	}
}

func (m *TextInputDialog) SetPrompt(prompt string) {
	m.textInput.Prompt = prompt
	m.textInput.SetWidth(fieldWidth(m.width, prompt))
}

func (m *TextInputDialog) SetValue(value string) {
	m.textInput.SetValue(value)
}

func (m *TextInputDialog) Focus() tea.Cmd {
	return m.textInput.Focus()
}

func (m TextInputDialog) generateStyle() lipgloss.Style {
	border := styles.GenerateBorder(
		lipgloss.RoundedBorder(),
		styles.GenerateBorderOption{Title: m.title, Footer: m.footer},
		m.width,
	)
	return styles.SizedBorder(border, styles.FocusBorderColor, m.width, 0, false).Padding(0, 1)
}

func (m TextInputDialog) exit() tea.Cmd {
	return messages.ExitDialogCmd(m.exitView)
}

func (m *TextInputDialog) SetWidth(windowWidth int) {
	m.width = min(m.maxWidth, windowWidth-4)
	m.textInput.SetWidth(fieldWidth(m.width, m.textInput.Prompt))
}

func (m *TextInputDialog) SetHeight(int) {}

func (m *TextInputDialog) SetCmdFunc(cmdFunc TextInputCmdFunc) {
	m.submitCmdFunc = cmdFunc
}

func (m *TextInputDialog) SetTitle(title []string) {
	m.title = title
}

func (m *TextInputDialog) Update(msg tea.Msg) (any, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "enter":
			return m, tea.Batch(m.exit(), m.submitCmdFunc(m.textInput.Value()))
		case "ctrl+c", "esc":
			return m, m.exit()
		}
	}
	m.textInput, cmd = m.textInput.Update(msg)
	return m, cmd
}

func (m *TextInputDialog) View() string {
	return styles.RenderIn(m.generateStyle(), m.textInput.View())
}
