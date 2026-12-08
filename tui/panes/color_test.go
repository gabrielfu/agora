package panes

import (
	"net/http"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/gabrielfu/refire/internal"
	"github.com/gabrielfu/refire/tui/states"
	"github.com/gabrielfu/refire/tui/styles"
)

func TestCollectionRowKeepsMethodColorOnSelection(t *testing.T) {
	rctx := states.NewRequestContext()
	pane := NewCollectionPaneModel(rctx, states.NewDialogContext(), "default")
	pane.SetWidth(40)
	pane.SetHeight(8)
	req := internal.NewRequest(http.MethodPost, "http://example.com").WithName("alpha")
	pane.SetRequests([]internal.Request{*req})

	method := colorSequence(lipgloss.NewStyle().Foreground(lipgloss.Color(styles.MethodPostColor)))
	selected := colorSequence(lipgloss.NewStyle().Background(lipgloss.Color(styles.SelectedBackgroundColor)))
	if method == "" || selected == "" {
		t.Fatal("could not read a color sequence")
	}
	focused := pane.View()
	if !strings.Contains(focused, method) {
		t.Fatal("focused row lost the method color")
	}
	if !strings.Contains(focused, selected) {
		t.Fatal("focused row lost the selection background")
	}

	pane.Blur()
	blurred := pane.View()
	if !strings.Contains(blurred, method) {
		t.Fatal("blurred row lost the method color")
	}
	if strings.Contains(blurred, selected) {
		t.Fatal("blurred row kept the selection background")
	}
}

func TestKeyColumnKeepsColorOnSelection(t *testing.T) {
	rctx := states.NewRequestContext()
	pane := NewRequestPaneModel(rctx, states.NewDialogContext())
	pane.SetWidth(40)
	pane.SetHeight(10)
	req := internal.NewRequest(http.MethodGet, "http://example.com").WithParam("token", "abc")
	rctx.SetRequest(req)
	pane.Refresh()

	keyColor := colorSequence(lipgloss.NewStyle().Foreground(lipgloss.Color(styles.KeyColor)))
	selected := colorSequence(lipgloss.NewStyle().Background(lipgloss.Color(styles.SelectedBackgroundColor)))
	if keyColor == "" || selected == "" {
		t.Fatal("could not read a color sequence")
	}
	focused := pane.View()
	if !strings.Contains(focused, keyColor) {
		t.Fatal("focused key lost its color")
	}
	if !strings.Contains(focused, selected) {
		t.Fatal("focused key row lost the selection background")
	}

	pane.Blur()
	blurred := pane.View()
	if !strings.Contains(blurred, keyColor) {
		t.Fatal("blurred key lost its color")
	}
	if strings.Contains(blurred, selected) {
		t.Fatal("blurred key row kept the selection background")
	}
}

func TestTabCornerSitsOnTheSeparator(t *testing.T) {
	rctx := states.NewRequestContext()
	pane := NewRequestPaneModel(rctx, states.NewDialogContext())
	pane.SetWidth(40)
	pane.SetHeight(10)
	pane.SetBorderColor(styles.FocusBorderColor)
	req := internal.NewRequest(http.MethodGet, "http://example.com")
	rctx.SetRequest(req)
	pane.Refresh()

	lines := strings.Split(pane.View(), "\n")
	if len(lines) < 3 {
		t.Fatalf("lines %d", len(lines))
	}
	if !strings.Contains(lines[2], "├") || !strings.Contains(lines[2], "┤") {
		t.Fatalf("separator line %q", lines[2])
	}
}

func colorSequence(style lipgloss.Style) string {
	rendered := style.Render("X")
	start := strings.Index(rendered, "\x1b[")
	if start < 0 {
		return ""
	}
	rendered = rendered[start+2:]
	end := strings.IndexByte(rendered, 'm')
	if end < 0 {
		return ""
	}
	return rendered[:end]
}
