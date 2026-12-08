package dialogs

import (
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/gabrielfu/agora/tui/views"
)

func TestParamDialogDoesNotMultiplyBlinks(t *testing.T) {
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

	var cmd tea.Cmd
	steps := []tea.KeyMsg{
		{Type: tea.KeyRunes, Runes: []rune("a")},
		{Type: tea.KeyRunes, Runes: []rune("b")},
		{Type: tea.KeyEnter},
		{Type: tea.KeyRunes, Runes: []rune("c")},
	}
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
