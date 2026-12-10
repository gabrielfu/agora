package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/gabrielfu/refire/tui/views"
)

type keyHint struct {
	label string
	key   string
}

type NavigationModel struct {
	content string
	focus   views.View
}

func (m *NavigationModel) SetContent(content string) {
	m.content = content
}

func (m *NavigationModel) SetFocus(focus views.View) {
	m.focus = focus
	m.content = renderKeyHints(hintsFor(focus))
}

func renderKeyHints(hints []keyHint) string {
	parts := make([]string, len(hints))
	for i, hint := range hints {
		parts[i] = hint.label + ": " + hint.key
	}
	return strings.Join(parts, " | ")
}

func hintsFor(focus views.View) []keyHint {
	switch focus {
	case views.CollectionPaneView:
		return collectionPaneHints()
	case views.CollectionListPaneView:
		return collectionListPaneHints()
	case views.UrlPaneView:
		return urlPaneHints()
	case views.RequestPaneView:
		return requestPaneHints("")
	case views.ResponsePaneView:
		return responsePaneHints(false)
	case views.SelectMethodDialogView:
		return selectMethodDialogHints()
	case views.TextInputDialogView:
		return textInputDialogHints()
	case views.TextAreaDialogView:
		return textAreaDialogHints()
	default:
		return nil
	}
}

func collectionPaneHints() []keyHint {
	return []keyHint{
		{label: "Select", key: "<enter>"},
		{label: "Execute", key: "x"},
		{label: "New", key: "n"},
		{label: "Rename", key: "r"},
		{label: "Delete", key: "d"},
		{label: "Copy", key: "c"},
	}
}

func collectionListPaneHints() []keyHint {
	return []keyHint{
		{label: "Select", key: "<enter>"},
		{label: "New", key: "n"},
		{label: "Rename", key: "r"},
		{label: "Delete", key: "d"},
	}
}

func urlPaneHints() []keyHint {
	return []keyHint{
		{label: "Execute", key: "x"},
		{label: "Select method", key: "m"},
		{label: "Edit", key: "<enter>"},
		{label: "Rename", key: "r"},
		{label: "Back", key: "<esc>"},
	}
}

func requestPaneHints(kind string) []keyHint {
	switch kind {
	case "auth":
		return []keyHint{
			{label: "Execute", key: "x"},
			{label: "Edit", key: "<enter>"},
			{label: "Clear", key: "d"},
			{label: "Back", key: "<esc>"},
		}
	case "body":
		return []keyHint{
			{label: "Execute", key: "x"},
			{label: "Type", key: "t"},
			{label: "Edit", key: "<enter>"},
			{label: "Clear", key: "d"},
			{label: "Back", key: "<esc>"},
		}
	case "form":
		return []keyHint{
			{label: "Execute", key: "x"},
			{label: "Type", key: "t"},
			{label: "Edit", key: "<enter>"},
			{label: "New", key: "n"},
			{label: "Delete", key: "d"},
			{label: "Back", key: "<esc>"},
		}
	default:
		return []keyHint{
			{label: "Execute", key: "x"},
			{label: "Edit", key: "<enter>"},
			{label: "New", key: "n"},
			{label: "Delete", key: "d"},
			{label: "Back", key: "<esc>"},
		}
	}
}

func responsePaneHints(history bool) []keyHint {
	if history {
		return []keyHint{
			{label: "Open body", key: "<enter>"},
			{label: "Body", key: "<]>"},
			{label: "Back", key: "<esc>"},
		}
	}
	return []keyHint{
		{label: "History", key: "<]>"},
		{label: "Back", key: "<esc>"},
	}
}

func selectMethodDialogHints() []keyHint {
	return []keyHint{
		{label: "Select", key: "<enter>"},
		{label: "Cancel", key: "<esc>"},
	}
}

func textInputDialogHints() []keyHint {
	return []keyHint{
		{label: "Submit", key: "<enter>"},
		{label: "Cancel", key: "<esc>"},
	}
}

func textAreaDialogHints() []keyHint {
	return []keyHint{
		{label: "Submit", key: "<ctrl+w>"},
		{label: "Cancel", key: "<esc>"},
		{label: "New line", key: "<enter>"},
	}
}

func (m NavigationModel) Update(msg tea.Msg) (NavigationModel, tea.Cmd) {
	return m, nil
}

func (m NavigationModel) View() string {
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color("#61AFEF")).
		Render(m.content)
}
