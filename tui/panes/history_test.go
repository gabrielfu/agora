package panes

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/gabrielfu/refire/internal"
	"github.com/gabrielfu/refire/tui/states"
)

func TestHistoryKeysStayOnTheVisibleTab(t *testing.T) {
	rctx := states.NewRequestContext()
	pane := NewResponsePaneModel(rctx)
	pane.SetWidth(40)
	pane.SetHeight(12)
	rctx.SetRequest(internal.NewRequest("GET", "http://example.com"))
	rctx.SetResult(internal.NewResponse(200, []byte(strings.Repeat("line\n", 40)), internal.KVPairs{
		{Key: "A", Value: "1"},
	}), nil, time.Millisecond)
	rctx.SetResult(internal.NewResponse(404, []byte("second"), nil), nil, 2*time.Millisecond)
	pane.Refresh()

	pane.tab = responseHistoryTab
	pane.Update(press("j"))
	if pane.historyTable.Cursor() != 1 || rctx.Selected() != 1 {
		t.Fatalf("cursor %d selected %d", pane.historyTable.Cursor(), rctx.Selected())
	}
	if pane.table.Cursor() != -1 {
		t.Fatalf("history j moved headers cursor to %d", pane.table.Cursor())
	}
	if pane.viewport.YOffset() != 0 {
		t.Fatalf("history j scrolled body to %d", pane.viewport.YOffset())
	}
	pane.Refresh()
	if pane.historyTable.Cursor() != 1 {
		t.Fatalf("refresh reset history cursor to %d", pane.historyTable.Cursor())
	}
	if rctx.Response() == nil || string(rctx.Response().Content) != strings.Repeat("line\n", 40) {
		t.Fatal("selected body")
	}
	if len(pane.table.Rows()) != 1 || pane.table.Rows()[0][0] != "A" || pane.table.Rows()[0][1] != "1" {
		t.Fatalf("headers %+v", pane.table.Rows())
	}

	pane.tab = responseBodyTab
	pane.Update(press("j"))
	if pane.viewport.YOffset() != 1 {
		t.Fatalf("body offset %d", pane.viewport.YOffset())
	}
	if pane.historyTable.Cursor() != 1 || rctx.Selected() != 1 {
		t.Fatal("body j changed history")
	}

	pane.tab = responseHistoryTab
	pane.Update(press("d"))
	if pane.historyTable.Cursor() != 1 {
		t.Fatalf("history d moved cursor to %d", pane.historyTable.Cursor())
	}
	if pane.viewport.YOffset() != 1 {
		t.Fatalf("history d scrolled body to %d", pane.viewport.YOffset())
	}
}

func TestHistoryTabShowsOlderAttempt(t *testing.T) {
	rctx := states.NewRequestContext()
	pane := NewResponsePaneModel(rctx)
	pane.SetWidth(60)
	pane.SetHeight(16)
	rctx.SetRequest(internal.NewRequest("GET", "http://example.com"))
	old := time.Date(2020, 3, 4, 5, 6, 7, 0, time.Local)
	rctx.Record(internal.HistoryEntry{
		ID:         "old",
		At:         old,
		Duration:   3 * time.Millisecond,
		StatusCode: 200,
		Body:       []byte("older-body"),
	})
	rctx.Record(internal.HistoryEntry{
		ID:         "new",
		At:         time.Now(),
		Duration:   4 * time.Millisecond,
		StatusCode: 201,
		Body:       []byte("newer-body"),
		Error:      "",
	})
	pane.Refresh()

	pane.Update(press("]"))
	pane.Update(press("]"))
	if pane.tab != responseHistoryTab {
		t.Fatalf("tab %d", pane.tab)
	}
	view := pane.View()
	if !strings.Contains(view, "History") || !strings.Contains(view, "201") || !strings.Contains(view, "03-04 05:06") {
		t.Fatalf("history view %q", view)
	}
	pane.Update(press("j"))
	pane.Refresh()
	if rctx.Selected() != 1 || string(rctx.Response().Content) != "older-body" {
		t.Fatal("older attempt was not selected")
	}
	view = pane.View()
	if !strings.Contains(view, "2/2") || !strings.Contains(view, "older-body") || !strings.Contains(view, "response") {
		t.Fatalf("selected attempt missing from history view %q", view)
	}
	pane.tab = responseBodyTab
	pane.Refresh()
	if !strings.Contains(pane.View(), "older-body") || !strings.Contains(pane.View(), "2/2") {
		t.Fatal("body tab lost the older attempt")
	}
}

func TestHistorySelectionShowsHeadersAndEnterOpensBody(t *testing.T) {
	rctx := states.NewRequestContext()
	pane := NewResponsePaneModel(rctx)
	pane.SetWidth(60)
	pane.SetHeight(20)
	rctx.SetRequest(internal.NewRequest("GET", "http://example.com"))
	rctx.Record(internal.HistoryEntry{
		ID:         "chosen",
		At:         time.Now(),
		StatusCode: 200,
		Headers: internal.KVPairs{
			{Key: "Content-Type", Value: "application/json"},
			{Key: "X-Request-Id", Value: "abc"},
		},
		Body: []byte(`{"ok":true}`),
	})
	pane.tab = responseHistoryTab
	pane.Refresh()
	view := pane.View()
	if !strings.Contains(view, "Content-Type: application/json") || !strings.Contains(view, "X-Request-Id: abc") {
		t.Fatalf("headers missing from %q", view)
	}
	if !strings.Contains(view, "ok") || !strings.Contains(view, "response") {
		t.Fatalf("body missing from %q", view)
	}
	pane.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if pane.tab != responseBodyTab {
		t.Fatalf("tab %d", pane.tab)
	}
	if !strings.Contains(pane.View(), "ok") {
		t.Fatal("enter did not open the body")
	}
}

func TestHistoryClickSelectsRow(t *testing.T) {
	rctx := states.NewRequestContext()
	pane := NewResponsePaneModel(rctx)
	pane.SetWidth(40)
	pane.SetHeight(12)
	rctx.SetRequest(internal.NewRequest("GET", "http://example.com"))
	rctx.SetResult(internal.NewResponse(200, []byte("one"), nil), nil, time.Millisecond)
	rctx.SetResult(internal.NewResponse(500, []byte("two"), nil), nil, time.Millisecond)
	pane.Refresh()

	labels := responseTabLabels()
	x := 0
	for i, label := range labels {
		if i > 0 {
			x += 3
		}
		if label == "History" {
			break
		}
		x += len(label)
	}
	pane.Click(x, 0)
	if pane.tab != responseHistoryTab {
		t.Fatalf("tab %d", pane.tab)
	}
	pane.Click(0, 4)
	if pane.historyTable.Cursor() != 1 || rctx.Selected() != 1 {
		t.Fatalf("cursor %d selected %d", pane.historyTable.Cursor(), rctx.Selected())
	}
	if string(rctx.Response().Content) != "one" {
		t.Fatalf("body %q", rctx.Response().Content)
	}
}

func TestTruncatedBodyNote(t *testing.T) {
	rctx := states.NewRequestContext()
	pane := NewResponsePaneModel(rctx)
	pane.SetWidth(40)
	pane.SetHeight(12)
	rctx.SetRequest(internal.NewRequest("GET", "http://example.com"))
	body := strings.Repeat("a", 32)
	rctx.Record(internal.HistoryEntry{
		ID:         "cut",
		At:         time.Now(),
		StatusCode: 200,
		Body:       []byte(body),
		Truncated:  true,
	})
	pane.Refresh()
	pane.tab = responseBodyTab
	view := pane.View()
	if !strings.Contains(view, body) || !strings.Contains(view, "body truncated") {
		t.Fatalf("view %q", view)
	}
}

func TestHistoryScrollSelects(t *testing.T) {
	rctx := states.NewRequestContext()
	pane := NewResponsePaneModel(rctx)
	pane.SetWidth(40)
	pane.SetHeight(12)
	rctx.SetRequest(internal.NewRequest("GET", "http://example.com"))
	rctx.Record(internal.HistoryEntry{ID: "a", At: time.Now(), StatusCode: 200, Body: []byte("a")})
	rctx.Record(internal.HistoryEntry{ID: "b", At: time.Now(), StatusCode: 201, Body: []byte("b")})
	pane.Refresh()
	pane.tab = responseHistoryTab
	pane.Scroll(1)
	if rctx.Selected() != 1 || string(rctx.Response().Content) != "a" {
		t.Fatalf("selected %d body %v", rctx.Selected(), rctx.Response())
	}
	headerCursor := pane.table.Cursor()
	pane.tab = responseHeadersTab
	pane.Scroll(1)
	if rctx.Selected() != 1 {
		t.Fatal("header scroll changed history")
	}
	if pane.table.Cursor() != headerCursor {
		t.Fatalf("header cursor %d", pane.table.Cursor())
	}
}
