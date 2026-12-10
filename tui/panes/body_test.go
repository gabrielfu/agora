package panes

import (
	"strings"
	"testing"

	"github.com/gabrielfu/refire/internal"
	"github.com/gabrielfu/refire/tui/dialogs"
	"github.com/gabrielfu/refire/tui/states"
)

func TestBodyTabShowsTheTypeAndColorsJSONOnly(t *testing.T) {
	rctx := states.NewRequestContext()
	pane := NewRequestPaneModel(rctx, states.NewDialogContext())
	pane.SetWidth(40)
	pane.SetHeight(12)
	req := internal.NewRequest("POST", "http://example.com").WithBody(`{"a":1}`)
	rctx.SetRequest(req)
	pane.tab = requestBodyTab
	pane.Refresh()

	view := pane.View()
	if !strings.Contains(view, "Type") || !strings.Contains(view, "JSON") {
		t.Fatalf("view %q", view)
	}
	if strings.Contains(view, `{"a":1}`) {
		t.Fatal("json body was not colored")
	}

	req.SetBodyType(internal.BodyText)
	rctx.SetRequest(req)
	pane.Refresh()
	view = pane.View()
	if !strings.Contains(view, "Text") || !strings.Contains(view, `{"a":1}`) {
		t.Fatalf("text view %q", view)
	}
}

func TestBodyTypeDialogKeepsTheOtherRepresentation(t *testing.T) {
	rctx := states.NewRequestContext()
	dctx := states.NewDialogContext()
	pane := NewRequestPaneModel(rctx, dctx)
	pane.SetWidth(40)
	pane.SetHeight(12)
	req := internal.NewRequest("POST", "http://example.com").
		WithBody("hello").
		WithFormPair("a", "1")
	rctx.SetRequest(req)
	pane.tab = requestBodyTab
	pane.Refresh()

	pane.Update(press("t"))
	dialog, ok := dctx.Dialog().(*dialogs.SelectListDialog)
	if !ok {
		t.Fatalf("dialog %T", dctx.Dialog())
	}
	dialog.Update(press("j"))
	chosen := applyDialog(t, dialog, req.Copy())
	if chosen.BodyType != internal.BodyText || chosen.Body != "hello" || chosen.Form[0].Value != "1" {
		t.Fatalf("%+v", chosen)
	}
}

func TestTextBodyClearLeavesFormPairs(t *testing.T) {
	rctx := states.NewRequestContext()
	pane := NewRequestPaneModel(rctx, states.NewDialogContext())
	req := internal.NewRequest("POST", "http://example.com").
		WithBody("hello").
		WithBodyType(internal.BodyText).
		WithFormPair("a", "1")
	rctx.SetRequest(req)
	pane.tab = requestBodyTab

	updated := applyUpdate(t, pane.Update(press("d")), req.Copy())
	if updated.Body != "" || updated.BodyType != internal.BodyText || updated.Form[0].Value != "1" {
		t.Fatalf("%+v", updated)
	}
}

func TestFormBodyEditsPairs(t *testing.T) {
	rctx := states.NewRequestContext()
	dctx := states.NewDialogContext()
	pane := NewRequestPaneModel(rctx, dctx)
	pane.SetWidth(40)
	pane.SetHeight(12)
	req := internal.NewRequest("POST", "http://example.com").
		WithBody(strings.Repeat("line\n", 40)).
		WithBodyType(internal.BodyForm).
		WithFormPair("grant_type", "password").
		WithFormPair("username", "ada")
	rctx.SetRequest(req)
	pane.tab = requestBodyTab
	pane.Refresh()

	view := pane.View()
	if !strings.Contains(view, "Form") || !strings.Contains(view, "grant_type") || !strings.Contains(view, "1 / 2") {
		t.Fatalf("view %q", view)
	}
	if pane.HintKind() != "form" {
		t.Fatalf("hints %s", pane.HintKind())
	}

	pane.Update(press("j"))
	if pane.table.Cursor() != 1 {
		t.Fatalf("cursor %d", pane.table.Cursor())
	}
	if pane.viewport.YOffset() != 0 {
		t.Fatalf("form j scrolled the text to %d", pane.viewport.YOffset())
	}

	pane.Click(0, 3)
	if pane.table.Cursor() != 0 {
		t.Fatalf("click cursor %d", pane.table.Cursor())
	}

	updated := applyUpdate(t, pane.Update(press("d")), req.Copy())
	if len(updated.Form) != 1 || updated.Form[0].Key != "username" || updated.Body == "" {
		t.Fatalf("%+v", updated)
	}

	pane.Update(press("n"))
	pane.doubleTextInputDialog.SetUpperValue("scope")
	pane.doubleTextInputDialog.SetLowerValue("read")
	pane.doubleTextInputDialog.FocusLower()
	added := applyDialog(t, &pane.doubleTextInputDialog, req.Copy())
	if len(added.Form) != 3 || added.Form[2].Key != "scope" || added.Form[2].Value != "read" {
		t.Fatalf("%+v", added.Form)
	}
}
