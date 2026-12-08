package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/gabrielfu/refire/internal"
	"github.com/gabrielfu/refire/tui/views"
)

func applyReturned(t *testing.T, model *RootModel, cmd tea.Cmd) {
	t.Helper()
	if cmd == nil {
		t.Fatal("expected command")
	}
	msg := cmd()
	batch, ok := msg.(tea.BatchMsg)
	if !ok {
		model.Update(msg)
		return
	}
	for _, item := range batch {
		if item == nil {
			continue
		}
		model.Update(item())
	}
}

func TestAuthTabHintsAndSave(t *testing.T) {
	model := newTestModel(t)
	req := internal.NewRequest("GET", "http://example.com").WithName("one")
	if err := model.requestStore.CreateRequest(*req); err != nil {
		t.Fatal(err)
	}
	if err := model.reloadLists(); err != nil {
		t.Fatal(err)
	}
	model.setFocus(views.RequestPaneView)
	model.Update(key("]"))
	model.Update(key("]"))
	model.Update(key("]"))
	hints := model.navigation.View()
	if !strings.Contains(hints, "Clear: d") || strings.Contains(hints, "New: n") {
		t.Fatalf("hints %q", hints)
	}

	model.Update(key("enter"))
	if model.focus != views.SelectMethodDialogView {
		t.Fatalf("focus %v", model.focus)
	}
	model.Update(key("j"))
	_, cmd := model.Update(key("enter"))
	applyReturned(t, model, cmd)
	if model.focus != views.RequestPaneView {
		t.Fatalf("focus %v", model.focus)
	}
	if model.rctx.Request().Auth.Type != internal.AuthAPIKey || model.rctx.Request().Auth.In != internal.AuthInHeader {
		t.Fatalf("saved %+v", model.rctx.Request().Auth)
	}
	text, err := os.ReadFile(filepath.Join(model.collectionStore.CurrentCollectionRequestDir(), req.ID))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(text), "type: apikey") || !strings.Contains(string(text), "in: header") {
		t.Fatalf("file:\n%s", text)
	}
	if strings.Contains(model.navigation.View(), "New: n") {
		t.Fatalf("hints %q", model.navigation.View())
	}
	model.Update(key("]"))
	if !strings.Contains(model.navigation.View(), "New: n") {
		t.Fatalf("hints %q", model.navigation.View())
	}
}
