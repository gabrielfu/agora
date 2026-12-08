package panes

import (
	"strings"
	"testing"

	"github.com/gabrielfu/refire/internal"
	"github.com/gabrielfu/refire/tui/states"
)

func TestVisibleTableRowFollowsScroll(t *testing.T) {
	rows := make([]row, 30)
	for i := range rows {
		rows[i] = row{"GET", "row"}
	}
	tbl := newSelectableTable(
		[]column{{Title: "M", Width: 6}, {Title: "U", Width: 10}},
		tableStyles(),
		nil,
	)
	tbl.SetRows(rows)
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

func TestEmptyTableFooterStaysZero(t *testing.T) {
	tbl := newSelectableTable(nil, tableStyles(), nil)
	tbl.SetRows(nil)
	tbl.SetCursor(0)
	if tbl.Cursor() != -1 {
		t.Fatalf("cursor %d", tbl.Cursor())
	}
	if got := tableFooter(&tbl); got != "0 / 0" {
		t.Fatalf("footer %q", got)
	}
}

func TestTabIndex(t *testing.T) {
	labels := requestTabLabels()
	if tabIndex(labels, 0) != 0 || tabIndex(labels, 5) != 0 {
		t.Fatal("params")
	}
	if tabIndex(labels, 6) != -1 || tabIndex(labels, 8) != -1 {
		t.Fatal("separator")
	}
	if tabIndex(labels, 9) != 1 || tabIndex(labels, 12) != 1 {
		t.Fatal("body")
	}
	if tabIndex(labels, 13) != -1 || tabIndex(labels, 15) != -1 {
		t.Fatal("separator")
	}
	if tabIndex(labels, 16) != 2 || tabIndex(labels, 22) != 2 {
		t.Fatal("headers")
	}
	if tabIndex(labels, 23) != -1 || tabIndex(labels, 25) != -1 {
		t.Fatal("separator")
	}
	if tabIndex(labels, 26) != 3 || tabIndex(labels, 29) != 3 {
		t.Fatal("auth")
	}
	if tabIndex(labels, 30) != -1 || tabIndex(labels, -1) != -1 {
		t.Fatal("outside")
	}
}

func TestBodyTabPrecedesHeaders(t *testing.T) {
	req := requestTabLabels()
	if len(req) != 4 || req[0] != "Params" || req[1] != "Body" || req[2] != "Headers" || req[3] != "Auth" {
		t.Fatalf("request tabs %v", req)
	}
	if requestParamsTab != 0 || requestBodyTab != 1 || requestHeadersTab != 2 || requestAuthTab != 3 {
		t.Fatal("request tab indexes")
	}
	res := responseTabLabels()
	if len(res) != 3 || res[0] != "Body" || res[1] != "Headers" || res[2] != "History" {
		t.Fatalf("response tabs %v", res)
	}
	if responseBodyTab != 0 || responseHeadersTab != 1 || responseHistoryTab != 2 {
		t.Fatal("response tab indexes")
	}
	pane := NewResponsePaneModel(states.NewRequestContext())
	if pane.tab != responseBodyTab {
		t.Fatalf("response opens on tab %d", pane.tab)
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
	if pane.viewport.YOffset() != 3 {
		t.Fatalf("offset %d", pane.viewport.YOffset())
	}
	pane.Scroll(-3)
	if pane.viewport.YOffset() != 0 {
		t.Fatalf("offset %d", pane.viewport.YOffset())
	}
}
