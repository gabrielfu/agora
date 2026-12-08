package tui

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/gabrielfu/agora/internal"
	"github.com/gabrielfu/agora/tui/messages"
	"github.com/gabrielfu/agora/tui/views"
)

func newTestModel(t *testing.T) *RootModel {
	t.Helper()
	collectionStore, err := internal.NewCollectionStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	requestStore, err := internal.NewRequestFileStore(collectionStore.CurrentCollectionRequestDir())
	if err != nil {
		t.Fatal(err)
	}
	model := NewRootModel(collectionStore, requestStore, WithCollectionPaneWidth(0.33))
	model.Init()
	model.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	return model
}

func key(s string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

func TestFocusKeyDoesNotReloadOrResetResponse(t *testing.T) {
	model := newTestModel(t)
	req := internal.NewRequest(http.MethodGet, "http://example.com").WithName("one")
	if err := model.requestStore.CreateRequest(*req); err != nil {
		t.Fatal(err)
	}
	if err := model.reloadLists(); err != nil {
		t.Fatal(err)
	}
	if model.rctx.Empty() || model.rctx.Request().ID != req.ID {
		t.Fatal("request was not selected")
	}
	model.rctx.SetResult(internal.NewResponse(200, []byte("hello"), nil), nil, time.Millisecond)
	fingerprint := model.rctx.Fingerprint()

	if err := os.Remove(filepath.Join(model.collectionStore.CurrentCollectionRequestDir(), req.ID)); err != nil {
		t.Fatal(err)
	}
	model.setFocus(views.UrlPaneView)
	model.Update(key("1"))

	if model.focus != views.CollectionPaneView {
		t.Fatalf("focus %v", model.focus)
	}
	if model.rctx.Empty() || model.rctx.Request().ID != req.ID {
		t.Fatal("focus key reloaded the collection from disk")
	}
	if model.rctx.Fingerprint() != fingerprint {
		t.Fatal("focus key changed the response fingerprint")
	}
	if model.rctx.Response() == nil || string(model.rctx.Response().Content) != "hello" {
		t.Fatal("response was cleared")
	}
}

func TestSaveKeepsTheResponse(t *testing.T) {
	model := newTestModel(t)
	req := internal.NewRequest(http.MethodGet, "http://example.com").WithName("one")
	if err := model.requestStore.CreateRequest(*req); err != nil {
		t.Fatal(err)
	}
	if err := model.reloadLists(); err != nil {
		t.Fatal(err)
	}
	model.rctx.SetResult(internal.NewResponse(200, []byte("hello"), nil), nil, time.Millisecond)
	fingerprint := model.rctx.Fingerprint()

	model.Update(messages.UpdateRequestMsg{Func: func(r *internal.Request) {
		r.Name = "renamed"
	}})

	if model.status != "" {
		t.Fatal(model.status)
	}
	if model.rctx.Empty() || model.rctx.Request().Name != "renamed" {
		t.Fatalf("name %v", model.rctx.Request())
	}
	if model.rctx.Fingerprint() != fingerprint {
		t.Fatal("save reset the response fingerprint")
	}
	if model.rctx.Response() == nil || string(model.rctx.Response().Content) != "hello" {
		t.Fatal("save cleared the response")
	}
	loaded, err := model.requestStore.GetRequest(req.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Name != "renamed" {
		t.Fatalf("stored name %q", loaded.Name)
	}
}

func TestNumberKeyIsNotDeliveredToDestinationPane(t *testing.T) {
	model := newTestModel(t)
	req := internal.NewRequest(http.MethodGet, "http://example.com")
	if err := model.requestStore.CreateRequest(*req); err != nil {
		t.Fatal(err)
	}
	if err := model.reloadLists(); err != nil {
		t.Fatal(err)
	}
	model.setFocus(views.CollectionPaneView)
	model.Update(key("4"))
	if model.focus != views.RequestPaneView {
		t.Fatalf("focus %v", model.focus)
	}
	if model.rctx.Empty() || model.rctx.Request().ID != req.ID {
		t.Fatal("selection changed while switching panes")
	}
}

func TestEmptyExecuteAndEmptyCollectionDoNotPanic(t *testing.T) {
	model := newTestModel(t)
	model.rctx.Clear()
	model.collectionPane.SetRequests(nil)
	model.setFocus(views.CollectionPaneView)
	model.Update(key("x"))

	model.collectionListPane.SetCollections(nil)
	model.setFocus(views.CollectionListPaneView)
	model.Update(tea.KeyMsg{Type: tea.KeyEnter})
}

func TestInvalidCollectionNameSetsStatus(t *testing.T) {
	model := newTestModel(t)
	model.Update(messages.CreateCollectionMsg{Collection: "../x"})
	if model.status == "" {
		t.Fatal("expected status")
	}
	if model.collectionStore.CollectionExists("../x") {
		t.Fatal("invalid collection was created")
	}
	outside := filepath.Join(model.collectionStore.Root(), "x")
	if model.collectionStore.CollectionExists(outside) {
		t.Fatal("collection escaped the store")
	}
}

func TestExecuteCommandSendsJSONAndIgnoresStaleResult(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	var gotBody string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		gotBody = string(data)
		close(started)
		<-release
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	model := newTestModel(t)
	req := internal.NewRequest(http.MethodPost, server.URL).WithBody("{\n  \"a\": 1\n}")
	if err := model.requestStore.CreateRequest(*req); err != nil {
		t.Fatal(err)
	}
	if err := model.reloadLists(); err != nil {
		t.Fatal(err)
	}

	_, cmd := model.Update(messages.ExecuteRequestMsg{})
	if cmd == nil {
		t.Fatal("expected execute command")
	}
	done := make(chan tea.Msg, 1)
	go func() {
		done <- cmd()
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("request did not start")
	}
	close(release)
	var result tea.Msg
	select {
	case result = <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("request did not finish")
	}
	model.Update(result)
	if gotBody != `{"a":1}` {
		t.Fatalf("body %q", gotBody)
	}
	if model.rctx.Response() == nil || string(model.rctx.Response().Content) != `{"ok":true}` {
		t.Fatalf("response %+v err %v", model.rctx.Response(), model.rctx.Error())
	}

	blocked := make(chan struct{})
	hold := make(chan struct{})
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(blocked)
		select {
		case <-r.Context().Done():
		case <-hold:
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("late"))
	}))
	defer slow.Close()
	model.rctx.Request().URL = slow.URL
	_, cmd = model.Update(messages.ExecuteRequestMsg{})
	finished := make(chan tea.Msg, 1)
	go func() {
		finished <- cmd()
	}()
	select {
	case <-blocked:
	case <-time.After(2 * time.Second):
		t.Fatal("second request did not start")
	}
	other := internal.NewRequest(http.MethodGet, "http://example.com")
	model.rctx.SetRequest(other)
	model.cancelExec()
	close(hold)
	var stale tea.Msg
	select {
	case stale = <-finished:
	case <-time.After(2 * time.Second):
		t.Fatal("canceled request did not finish")
	}
	model.Update(stale)
	if model.selectedID() != other.ID {
		t.Fatalf("selection %s", model.selectedID())
	}
	if model.rctx.Response() != nil || model.rctx.Error() != nil {
		t.Fatal("stale result was applied")
	}
}

func TestBlinkReachesOpenDialog(t *testing.T) {
	model := newTestModel(t)
	model.setFocus(views.CollectionListPaneView)
	model.Update(key("n"))
	if model.dctx.Empty() {
		t.Fatal("dialog did not open")
	}
	_, cmd := model.Update(textinput.Blink())
	if cmd == nil {
		t.Fatal("blink was not forwarded to the dialog")
	}
}
