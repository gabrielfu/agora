package dialogs

import (
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/gabrielfu/agora/tui/views"
)

func TestDialogsDoNotMultiplyBlinks(t *testing.T) {
	steps := []tea.KeyMsg{
		{Type: tea.KeyRunes, Runes: []rune("a")},
		{Type: tea.KeyRunes, Runes: []rune("b")},
		{Type: tea.KeyEnter},
		{Type: tea.KeyRunes, Runes: []rune("c")},
	}
	t.Run("param and header", func(t *testing.T) {
		dialog := NewDoubleTextInputDialog(
			64,
			[]string{"Key"},
			nil,
			[]string{"Value"},
			nil,
			func(string, string) tea.Cmd { return nil },
			views.RequestPaneView,
		)
		_ = dialog.FocusUpper()
		assertNoBlinkStorm(t, &dialog, steps)
	})
	t.Run("single line", func(t *testing.T) {
		dialog := NewTextInputDialog(64, []string{"URL"}, nil, func(string) tea.Cmd { return nil }, views.UrlPaneView)
		_ = dialog.Focus()
		assertNoBlinkStorm(t, &dialog, steps)
	})
	t.Run("body", func(t *testing.T) {
		dialog := NewTextAreaDialog(64, 7, []string{"Body"}, nil, func(string) tea.Cmd { return nil }, views.RequestPaneView)
		_ = dialog.Focus()
		assertNoBlinkStorm(t, &dialog, steps)
	})
	t.Run("method", func(t *testing.T) {
		dialog := NewSelectMethodDialog()
		assertNoBlinkStorm(t, &dialog, []tea.KeyMsg{
			{Type: tea.KeyDown},
			{Type: tea.KeyRunes, Runes: []rune("j")},
			{Type: tea.KeyEnter},
		})
	})
}

type updater interface {
	Update(tea.Msg) (any, tea.Cmd)
}

func assertNoBlinkStorm(t *testing.T, dialog updater, steps []tea.KeyMsg) {
	t.Helper()
	var cmd tea.Cmd
	for _, key := range steps {
		_, cmd = dialog.Update(key)
		immediate := 0
		for immediate < 8 {
			msg, ok := messageWithin(cmd, 40*time.Millisecond)
			if !ok {
				break
			}
			immediate++
			_, cmd = dialog.Update(msg)
		}
		if immediate > 1 {
			t.Fatalf("key %q scheduled %d immediate follow-ups", key, immediate)
		}
	}
}

func messageWithin(cmd tea.Cmd, limit time.Duration) (tea.Msg, bool) {
	if cmd == nil {
		return nil, false
	}
	done := make(chan tea.Msg, 1)
	go func() {
		done <- cmd()
	}()
	select {
	case msg := <-done:
		return msg, true
	case <-time.After(limit):
		return nil, false
	}
}
