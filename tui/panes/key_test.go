package panes

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/gabrielfu/refire/internal"
	"github.com/gabrielfu/refire/tui/messages"
	"github.com/gabrielfu/refire/tui/states"
)

func press(s string) tea.KeyPressMsg {
	msg := tea.KeyPressMsg{Text: s}
	if r := []rune(s); len(r) == 1 {
		msg.Code = r[0]
	}
	return msg
}

func applyUpdate(t *testing.T, cmd tea.Cmd, req internal.Request) internal.Request {
	t.Helper()
	if cmd == nil {
		t.Fatal("expected command")
	}
	msg := cmd()
	upd, ok := msg.(messages.UpdateRequestMsg)
	if !ok {
		t.Fatalf("message %T", msg)
	}
	upd.Func(&req)
	return req
}

func TestRequestKeysStayOnTheVisibleTab(t *testing.T) {
	rctx := states.NewRequestContext()
	pane := NewRequestPaneModel(rctx, states.NewDialogContext())
	pane.SetWidth(40)
	pane.SetHeight(12)
	body := strings.Repeat("line\n", 40)
	req := internal.NewRequest("POST", "http://example.com").
		WithParam("a", "1").
		WithParam("b", "2").
		WithParam("c", "3").
		WithHeader("H", "1").
		WithHeader("I", "2").
		WithBody(body)
	rctx.SetRequest(req)
	pane.tab = requestBodyTab
	pane.Refresh()
	pane.tab = requestParamsTab
	pane.Refresh()

	pane.Update(press("j"))
	if pane.table.Cursor() != 1 {
		t.Fatalf("params cursor %d", pane.table.Cursor())
	}
	if pane.viewport.YOffset() != 0 {
		t.Fatalf("params j scrolled body to %d", pane.viewport.YOffset())
	}
	pane.Update(press("k"))
	if pane.table.Cursor() != 0 {
		t.Fatalf("params cursor %d", pane.table.Cursor())
	}
	if pane.viewport.YOffset() != 0 {
		t.Fatalf("params k scrolled body to %d", pane.viewport.YOffset())
	}

	updated := applyUpdate(t, pane.Update(press("d")), req.Copy())
	if len(updated.Params) != 2 || updated.Params[0].Key != "b" {
		t.Fatalf("params %+v", updated.Params)
	}
	if pane.viewport.YOffset() != 0 {
		t.Fatalf("params d scrolled body to %d", pane.viewport.YOffset())
	}

	pane.tab = requestHeadersTab
	pane.Refresh()
	pane.Update(press("j"))
	if pane.table.Cursor() != 1 {
		t.Fatalf("headers cursor %d", pane.table.Cursor())
	}
	if pane.viewport.YOffset() != 0 {
		t.Fatalf("headers j scrolled body to %d", pane.viewport.YOffset())
	}

	pane.tab = requestBodyTab
	cursor := pane.table.Cursor()
	pane.Update(press("j"))
	if pane.viewport.YOffset() != 1 {
		t.Fatalf("body offset %d", pane.viewport.YOffset())
	}
	if pane.table.Cursor() != cursor {
		t.Fatalf("body j moved headers cursor to %d", pane.table.Cursor())
	}
	pane.Update(press("k"))
	if pane.viewport.YOffset() != 0 {
		t.Fatalf("body offset %d", pane.viewport.YOffset())
	}
	if pane.table.Cursor() != cursor {
		t.Fatalf("body k moved headers cursor to %d", pane.table.Cursor())
	}

	offset := pane.viewport.YOffset()
	updated = applyUpdate(t, pane.Update(press("d")), req.Copy())
	if updated.Body != "" {
		t.Fatalf("body %q", updated.Body)
	}
	if pane.viewport.YOffset() != offset {
		t.Fatalf("body d scrolled to %d", pane.viewport.YOffset())
	}
}

func TestResponseKeysStayOnTheVisibleTab(t *testing.T) {
	rctx := states.NewRequestContext()
	pane := NewResponsePaneModel(rctx)
	pane.SetWidth(40)
	pane.SetHeight(12)
	rctx.SetRequest(internal.NewRequest("GET", "http://example.com"))
	rctx.SetResult(internal.NewResponse(200, []byte(strings.Repeat("line\n", 40)), internal.KVPairs{
		{Key: "A", Value: "1"},
		{Key: "B", Value: "2"},
		{Key: "C", Value: "3"},
	}), nil, 0)
	pane.Refresh()
	pane.tab = responseHeadersTab

	pane.Update(press("j"))
	if pane.table.Cursor() != 1 {
		t.Fatalf("headers cursor %d", pane.table.Cursor())
	}
	if pane.viewport.YOffset() != 0 {
		t.Fatalf("headers j scrolled body to %d", pane.viewport.YOffset())
	}
	pane.Update(press("k"))
	if pane.table.Cursor() != 0 {
		t.Fatalf("headers cursor %d", pane.table.Cursor())
	}
	pane.Update(press("d"))
	if pane.table.Cursor() != 0 {
		t.Fatalf("headers d moved cursor to %d", pane.table.Cursor())
	}
	if pane.viewport.YOffset() != 0 {
		t.Fatalf("headers d scrolled body to %d", pane.viewport.YOffset())
	}

	pane.tab = responseBodyTab
	pane.Update(press("j"))
	if pane.viewport.YOffset() != 1 {
		t.Fatalf("body offset %d", pane.viewport.YOffset())
	}
	if pane.table.Cursor() != 0 {
		t.Fatalf("body j moved headers cursor to %d", pane.table.Cursor())
	}
	before := pane.viewport.YOffset()
	pane.Update(press("d"))
	if pane.viewport.YOffset() <= before {
		t.Fatalf("body d offset %d", pane.viewport.YOffset())
	}
	if pane.table.Cursor() != 0 {
		t.Fatalf("body d moved headers cursor to %d", pane.table.Cursor())
	}
}
