package panes

import (
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/table"
	"github.com/gabrielfu/agora/internal"
	"github.com/gabrielfu/agora/tui/states"
)

func TestVisibleTableRowFollowsScroll(t *testing.T) {
	rows := make([]table.Row, 30)
	for i := range rows {
		rows[i] = table.Row{"GET", "row"}
	}
	tbl := table.New(
		table.WithColumns([]table.Column{{Title: "M", Width: 6}, {Title: "U", Width: 10}}),
		table.WithRows(rows),
		table.WithFocused(true),
	)
	tbl.SetHeight(6)
	tbl.SetCursor(0)
	if got := visibleTableRow(tbl, 0); got != 0 {
		t.Fatalf("top row %d", got)
	}
	tbl.MoveDown(12)
	if visibleTableRow(tbl, 0) >= tbl.Cursor() && tbl.Cursor() > 0 {
		t.Fatalf("first visible row %d is not above cursor %d", visibleTableRow(tbl, 0), tbl.Cursor())
	}
	if visibleTableRow(tbl, 0) < 0 {
		t.Fatal("negative row")
	}
}

func TestTabIndex(t *testing.T) {
	labels := []string{"Params", "Headers", "Body"}
	if tabIndex(labels, 0) != 0 || tabIndex(labels, 5) != 0 {
		t.Fatal("params")
	}
	if tabIndex(labels, 6) != -1 || tabIndex(labels, 8) != -1 {
		t.Fatal("separator")
	}
	if tabIndex(labels, 9) != 1 {
		t.Fatal("headers")
	}
	if tabIndex(labels, 19) != 2 || tabIndex(labels, 22) != 2 {
		t.Fatal("body")
	}
	if tabIndex(labels, 23) != -1 || tabIndex(labels, -1) != -1 {
		t.Fatal("outside")
	}
}

func TestResponseBodyScroll(t *testing.T) {
	rctx := states.NewRequestContext()
	pane := NewResponsePaneModel(rctx)
	pane.SetWidth(40)
	pane.SetHeight(10)
	req := internal.NewRequest("GET", "http://example.com")
	rctx.SetRequest(req)
	rctx.SetResult(internal.NewResponse(200, []byte(strings.Repeat("line\n", 40)), nil), nil, 0)
	pane.Refresh()
	pane.tab = responseBodyTab
	pane.Scroll(3)
	if pane.viewport.YOffset != 3 {
		t.Fatalf("offset %d", pane.viewport.YOffset)
	}
	pane.Scroll(-3)
	if pane.viewport.YOffset != 0 {
		t.Fatalf("offset %d", pane.viewport.YOffset)
	}
}
