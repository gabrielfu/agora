package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gabrielfu/refire/internal"
	"github.com/gabrielfu/refire/tui/views"
)

func TestBodyTypeHintsAndSave(t *testing.T) {
	model := newTestModel(t)
	req := internal.NewRequest("POST", "http://example.com/items").
		WithName("Create item").
		WithBody("hello")
	if err := model.requestStore.CreateRequest(*req); err != nil {
		t.Fatal(err)
	}
	if err := model.reloadLists(); err != nil {
		t.Fatal(err)
	}
	model.setFocus(views.RequestPaneView)
	model.Update(key("]"))

	hints := model.navigation.View()
	if !strings.Contains(hints, "Type: t") || !strings.Contains(hints, "Clear: d") || strings.Contains(hints, "New: n") {
		t.Fatalf("hints %q", hints)
	}
	view := viewContent(model)
	if !strings.Contains(view, "Type") || !strings.Contains(view, "JSON") || !strings.Contains(view, "hello") {
		t.Fatalf("view %q", view)
	}

	model.Update(key("t"))
	model.Update(key("j"))
	_, cmd := model.Update(key("enter"))
	applyReturned(t, model, cmd)
	if model.rctx.Request().BodyType != internal.BodyText || model.rctx.Request().Body != "hello" {
		t.Fatalf("%+v", model.rctx.Request())
	}
	text, err := os.ReadFile(filepath.Join(model.collectionStore.CurrentCollectionRequestDir(), req.ID))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(text), "body_type: text") || !strings.Contains(string(text), "hello") {
		t.Fatalf("file:\n%s", text)
	}
	if strings.Contains(model.navigation.View(), "New: n") {
		t.Fatalf("hints %q", model.navigation.View())
	}

	model.Update(key("t"))
	model.Update(key("j"))
	model.Update(key("j"))
	_, cmd = model.Update(key("enter"))
	applyReturned(t, model, cmd)
	if model.rctx.Request().EffectiveBodyType() != internal.BodyForm || model.rctx.Request().Body != "hello" {
		t.Fatalf("%+v", model.rctx.Request())
	}
	hints = model.navigation.View()
	if !strings.Contains(hints, "Type: t") || !strings.Contains(hints, "New: n") || !strings.Contains(hints, "Delete: d") || strings.Contains(hints, "Clear: d") {
		t.Fatalf("form hints %q", hints)
	}
	if !strings.Contains(viewContent(model), "Form") {
		t.Fatal("form type was not shown")
	}

	model.Update(key("]"))
	if !strings.Contains(model.navigation.View(), "New: n") || strings.Contains(model.navigation.View(), "Type: t") {
		t.Fatalf("header hints %q", model.navigation.View())
	}
}
