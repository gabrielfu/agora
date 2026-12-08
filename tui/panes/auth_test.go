package panes

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/gabrielfu/refire/internal"
	"github.com/gabrielfu/refire/tui/dialogs"
	"github.com/gabrielfu/refire/tui/messages"
	"github.com/gabrielfu/refire/tui/states"
)

func updateFrom(t *testing.T, cmd tea.Cmd) messages.UpdateRequestMsg {
	t.Helper()
	if cmd == nil {
		t.Fatal("expected command")
	}
	msg := cmd()
	if batch, ok := msg.(tea.BatchMsg); ok {
		for _, item := range batch {
			if item == nil {
				continue
			}
			inner := item()
			if upd, ok := inner.(messages.UpdateRequestMsg); ok {
				return upd
			}
		}
		t.Fatalf("batch %#v", batch)
	}
	upd, ok := msg.(messages.UpdateRequestMsg)
	if !ok {
		t.Fatalf("message %T", msg)
	}
	return upd
}

func applyDialog(t *testing.T, dialog dialogs.Dialog, req internal.Request) internal.Request {
	t.Helper()
	_, cmd := dialog.Update(press("enter"))
	upd := updateFrom(t, cmd)
	upd.Func(&req)
	return req
}

func TestAuthTabShowsTheFieldsForTheKind(t *testing.T) {
	rctx := states.NewRequestContext()
	pane := NewRequestPaneModel(rctx, states.NewDialogContext())
	pane.SetWidth(40)
	pane.SetHeight(12)
	req := internal.NewRequest("GET", "http://example.com").WithAuth(internal.Auth{
		Type:     internal.AuthBasic,
		Username: "ada",
		Password: "secret",
	})
	rctx.SetRequest(req)
	pane.tab = requestAuthTab
	pane.Refresh()

	view := ansi.Strip(pane.View())
	for _, text := range []string{"Auth", "Type", "Basic", "Username", "ada", "Password", "secret"} {
		if !strings.Contains(view, text) {
			t.Fatalf("view missing %q:\n%s", text, view)
		}
	}
}

func TestAuthTabEditsKindValueAndClear(t *testing.T) {
	rctx := states.NewRequestContext()
	dctx := states.NewDialogContext()
	pane := NewRequestPaneModel(rctx, dctx)
	pane.SetWidth(40)
	pane.SetHeight(12)
	body := strings.Repeat("line\n", 40)
	req := internal.NewRequest("POST", "http://example.com").
		WithBody(body).
		WithAuth(internal.Auth{})
	rctx.SetRequest(req)
	pane.tab = requestAuthTab
	pane.Refresh()

	pane.Update(press("j"))
	if pane.viewport.YOffset() != 0 {
		t.Fatalf("auth j scrolled body to %d", pane.viewport.YOffset())
	}
	pane.Update(press("k"))
	if pane.table.Cursor() != 0 {
		t.Fatalf("cursor %d", pane.table.Cursor())
	}

	pane.Update(press("n"))
	if !dctx.Empty() {
		t.Fatal("new opened a dialog on the auth tab")
	}

	pane.Update(press("enter"))
	dialog, ok := dctx.Dialog().(*dialogs.SelectListDialog)
	if !ok {
		t.Fatalf("dialog %T", dctx.Dialog())
	}
	dialog.Update(press("j"))
	chosen := applyDialog(t, dialog, req.Copy())
	if chosen.Auth.Type != internal.AuthAPIKey || chosen.Auth.In != internal.AuthInHeader {
		t.Fatalf("kind %+v", chosen.Auth)
	}
	if chosen.Auth.Token != "" || chosen.Auth.Username != "" {
		t.Fatalf("other fields kept: %+v", chosen.Auth)
	}
	dctx.Clear()

	req.Auth = internal.Auth{Type: internal.AuthBearer, Token: "old"}
	rctx.SetRequest(req)
	pane.Refresh()
	pane.Update(press("j"))
	if pane.table.Cursor() != 1 {
		t.Fatalf("token row %d", pane.table.Cursor())
	}
	pane.Update(press("enter"))
	if _, ok := dctx.Dialog().(*dialogs.TextInputDialog); !ok {
		t.Fatalf("dialog %T", dctx.Dialog())
	}
	pane.textInputDialog.SetValue("next")
	edited := applyDialog(t, &pane.textInputDialog, req.Copy())
	if edited.Auth.Type != internal.AuthBearer || edited.Auth.Token != "next" {
		t.Fatalf("token %+v", edited.Auth)
	}
	dctx.Clear()

	pane.table.SetCursor(0)
	cleared := applyUpdate(t, pane.Update(press("d")), edited)
	if cleared.Auth != (internal.Auth{}) {
		t.Fatalf("clear type left %+v", cleared.Auth)
	}
}

func TestLegacyAuthRowClearsToNone(t *testing.T) {
	rctx := states.NewRequestContext()
	pane := NewRequestPaneModel(rctx, states.NewDialogContext())
	pane.SetWidth(48)
	pane.SetHeight(12)
	req := internal.NewRequest("GET", "http://example.com").WithAuth(internal.Auth{Legacy: "Bearer old"})
	rctx.SetRequest(req)
	pane.tab = requestAuthTab
	pane.Refresh()
	view := ansi.Strip(pane.View())
	if !strings.Contains(view, "Authorization") || !strings.Contains(view, "Bearer old") {
		t.Fatalf("view:\n%s", view)
	}
	pane.Update(press("j"))
	cleared := applyUpdate(t, pane.Update(press("d")), req.Copy())
	if cleared.Auth.Legacy != "" || cleared.Auth.Type != "" {
		t.Fatalf("%+v", cleared.Auth)
	}
}

func TestAuthAddToQuery(t *testing.T) {
	rctx := states.NewRequestContext()
	dctx := states.NewDialogContext()
	pane := NewRequestPaneModel(rctx, dctx)
	pane.SetWidth(40)
	pane.SetHeight(12)
	req := internal.NewRequest("GET", "http://example.com").WithAuth(internal.Auth{
		Type:  internal.AuthAPIKey,
		Key:   "X-API-Key",
		Value: "secret",
		In:    internal.AuthInHeader,
	})
	rctx.SetRequest(req)
	pane.tab = requestAuthTab
	pane.Refresh()
	pane.table.SetCursor(3)
	pane.Update(press("enter"))
	dialog, ok := dctx.Dialog().(*dialogs.SelectListDialog)
	if !ok {
		t.Fatalf("dialog %T", dctx.Dialog())
	}
	dialog.Update(press("j"))
	chosen := applyDialog(t, dialog, req.Copy())
	if chosen.Auth.In != internal.AuthInQuery || chosen.Auth.Key != "X-API-Key" {
		t.Fatalf("%+v", chosen.Auth)
	}
}
