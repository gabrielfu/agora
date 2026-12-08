package dialogs

import (
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/gabrielfu/refire/tui/messages"
	"github.com/gabrielfu/refire/tui/styles"
	"github.com/gabrielfu/refire/tui/views"
)

type DoubleTextInputCmdFunc func(string, string) tea.Cmd

type DoubleTextInputDialog struct {
	width          int
	maxWidth       int
	upperTitle     []string
	upperFooter    []string
	lowerTitle     []string
	lowerFooter    []string
	submitCmdFunc  DoubleTextInputCmdFunc // func to generate a Cmd that submits the input values
	exitView       views.View
	upperTextInput textinput.Model
	lowerTextInput textinput.Model
	focusUpper     bool
}

func NewDoubleTextInputDialog(maxWidth int, upperTitle, upperFooter, lowerTitle, lowerFooter []string, submitCmdFunc DoubleTextInputCmdFunc, exitView views.View) DoubleTextInputDialog {
	upper := textinput.New()
	upper.Prompt = ""
	upper.SetWidth(fieldWidth(maxWidth, upper.Prompt))
	lower := textinput.New()
	lower.Prompt = ""
	lower.SetWidth(fieldWidth(maxWidth, lower.Prompt))
	return DoubleTextInputDialog{
		width:          maxWidth,
		maxWidth:       maxWidth,
		upperTitle:     upperTitle,
		upperFooter:    upperFooter,
		lowerTitle:     lowerTitle,
		lowerFooter:    lowerFooter,
		submitCmdFunc:  submitCmdFunc,
		exitView:       exitView,
		upperTextInput: upper,
		lowerTextInput: lower,
		focusUpper:     true,
	}
}

func (m *DoubleTextInputDialog) SetUpperPrompt(prompt string) {
	m.upperTextInput.Prompt = prompt
	m.upperTextInput.SetWidth(fieldWidth(m.width, prompt))
}

func (m *DoubleTextInputDialog) SetLowerPrompt(prompt string) {
	m.lowerTextInput.Prompt = prompt
	m.lowerTextInput.SetWidth(fieldWidth(m.width, prompt))
}

func (m *DoubleTextInputDialog) SetUpperValue(value string) {
	m.upperTextInput.SetValue(value)
}

func (m *DoubleTextInputDialog) SetLowerValue(value string) {
	m.lowerTextInput.SetValue(value)
}

func (m *DoubleTextInputDialog) FocusUpper() tea.Cmd {
	m.lowerTextInput.Blur()
	m.focusUpper = true
	return m.upperTextInput.Focus()
}

func (m *DoubleTextInputDialog) FocusLower() tea.Cmd {
	m.upperTextInput.Blur()
	m.focusUpper = false
	return m.lowerTextInput.Focus()
}

func (m DoubleTextInputDialog) generateStyle(focused bool, title, footer []string) lipgloss.Style {
	color := styles.DefaultBorderColor
	if focused {
		color = styles.FocusBorderColor
	}
	border := styles.GenerateBorder(
		lipgloss.RoundedBorder(),
		styles.GenerateBorderOption{Title: title, Footer: footer},
		m.width,
	)
	return styles.SizedBorder(border, color, m.width, 0, false).Padding(0, 1)
}

func (m DoubleTextInputDialog) exit() tea.Cmd {
	return messages.ExitDialogCmd(m.exitView)
}

func (m *DoubleTextInputDialog) SetWidth(windowWidth int) {
	m.width = min(m.maxWidth, windowWidth-4)
	m.upperTextInput.SetWidth(fieldWidth(m.width, m.upperTextInput.Prompt))
	m.lowerTextInput.SetWidth(fieldWidth(m.width, m.lowerTextInput.Prompt))
}

func (m *DoubleTextInputDialog) SetHeight(int) {}

func (m *DoubleTextInputDialog) SetCmdFunc(cmdFunc DoubleTextInputCmdFunc) {
	m.submitCmdFunc = cmdFunc
}

func (m *DoubleTextInputDialog) updateUpper(msg tea.Msg) (any, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "enter":
			return m, m.FocusLower()
		case "ctrl+c", "esc":
			return m, m.exit()
		}
	}
	m.upperTextInput, cmd = m.upperTextInput.Update(msg)
	return m, cmd
}

func (m *DoubleTextInputDialog) updateLower(msg tea.Msg) (any, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "enter":
			upper := m.upperTextInput.Value()
			lower := m.lowerTextInput.Value()
			return m, tea.Batch(m.exit(), m.submitCmdFunc(upper, lower))
		case "ctrl+c", "esc":
			return m, m.exit()
		}
	}
	m.lowerTextInput, cmd = m.lowerTextInput.Update(msg)
	return m, cmd
}

func (m *DoubleTextInputDialog) Update(msg tea.Msg) (any, tea.Cmd) {
	if m.focusUpper {
		return m.updateUpper(msg)
	} else {
		return m.updateLower(msg)
	}
}

func (m *DoubleTextInputDialog) View() string {
	return styles.RenderIn(m.generateStyle(m.focusUpper, m.upperTitle, m.upperFooter), m.upperTextInput.View()) +
		"\n" +
		styles.RenderIn(m.generateStyle(!m.focusUpper, m.lowerTitle, m.lowerFooter), m.lowerTextInput.View())
}
