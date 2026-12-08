package tui

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/gabrielfu/agora/internal"
	"github.com/gabrielfu/agora/tui/messages"
	"github.com/gabrielfu/agora/tui/views"
)

func historyDir(t *testing.T, model *RootModel, requestID string) string {
	t.Helper()
	return filepath.Join(model.collectionStore.CurrentCollectionHistoryDir(), requestID)
}

func waitMsg(t *testing.T, cmd tea.Cmd) tea.Msg {
	t.Helper()
	if cmd == nil {
		t.Fatal("expected command")
	}
	done := make(chan tea.Msg, 1)
	go func() {
		done <- cmd()
	}()
	select {
	case msg := <-done:
		return msg
	case <-time.After(2 * time.Second):
		t.Fatal("command did not finish")
	}
	return nil
}

func TestExecuteSavesHistoryAndIgnoresStaleResult(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	model := newTestModel(t)
	req := internal.NewRequest(http.MethodPost, server.URL).WithBody(`{"a":1}`)
	if err := model.requestStore.CreateRequest(*req); err != nil {
		t.Fatal(err)
	}
	if err := model.reloadLists(); err != nil {
		t.Fatal(err)
	}
	_, cmd := model.Update(messages.ExecuteRequestMsg{})
	model.Update(waitMsg(t, cmd))
	if model.status != "" {
		t.Fatal(model.status)
	}
	if model.rctx.Response() == nil || model.rctx.Response().StatusCode != http.StatusCreated {
		t.Fatalf("response %+v", model.rctx.Response())
	}
	if model.rctx.History()[0].Method != http.MethodPost || model.rctx.History()[0].URL != server.URL {
		t.Fatalf("attempt %+v", model.rctx.History()[0])
	}
	entries, err := os.ReadDir(historyDir(t, model, req.ID))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("files %+v", entries)
	}

	reloaded := NewRootModel(model.collectionStore, model.requestStore, model.historyStore, WithCollectionPaneWidth(0.33))
	reloaded.Init()
	if reloaded.rctx.Empty() || reloaded.rctx.Request().ID != req.ID {
		t.Fatal("restart did not select the request")
	}
	if reloaded.rctx.Response() == nil || string(reloaded.rctx.Response().Content) != `{"ok":true}` {
		t.Fatalf("reloaded %+v err %v", reloaded.rctx.Response(), reloaded.rctx.Error())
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
		_, _ = io.WriteString(w, "late")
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
	other := internal.NewRequest(http.MethodGet, "http://example.com/other")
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
	entries, err = os.ReadDir(historyDir(t, model, req.ID))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("stale result was stored: %+v", entries)
	}
	if model.selectedID() != other.ID || model.rctx.Response() != nil {
		t.Fatal("stale result was applied")
	}
}

func TestFailedAttemptIsKeptInHistory(t *testing.T) {
	model := newTestModel(t)
	req := internal.NewRequest(http.MethodPost, "http://example.com/items").WithBody("{")
	if err := model.requestStore.CreateRequest(*req); err != nil {
		t.Fatal(err)
	}
	if err := model.reloadLists(); err != nil {
		t.Fatal(err)
	}
	_, cmd := model.Update(messages.ExecuteRequestMsg{})
	model.Update(waitMsg(t, cmd))
	if model.status != "" {
		t.Fatal(model.status)
	}
	if model.rctx.Response() != nil || model.rctx.Error() == nil {
		t.Fatalf("resp %v err %v", model.rctx.Response(), model.rctx.Error())
	}
	if model.rctx.History()[0].Method != http.MethodPost || model.rctx.History()[0].URL != req.URL {
		t.Fatalf("attempt %+v", model.rctx.History()[0])
	}
	entries, err := model.historyStore.List(req.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Error == "" || entries[0].StatusCode != 0 || len(entries[0].Body) != 0 {
		t.Fatalf("%+v", entries)
	}
	model.setFocus(views.ResponsePaneView)
	model.Update(key("]"))
	view := viewContent(model)
	if !strings.Contains(view, "Error") || !strings.Contains(view, "valid json") {
		t.Fatalf("view %q", view)
	}
}

func TestHistoryFollowsTheSelectedRequest(t *testing.T) {
	model := newTestModel(t)
	first := internal.NewRequest(http.MethodGet, "http://example.com/one").WithName("one")
	second := internal.NewRequest(http.MethodPost, "http://example.com/two").WithName("two")
	if err := model.requestStore.CreateRequest(*first); err != nil {
		t.Fatal(err)
	}
	if err := model.requestStore.CreateRequest(*second); err != nil {
		t.Fatal(err)
	}
	firstSaved := internal.NewHistoryEntry("GET", first.URL, internal.NewResponse(200, []byte("from-one"), nil), nil, time.Millisecond)
	secondSaved := internal.NewHistoryEntry("POST", second.URL, internal.NewResponse(201, []byte("from-two"), nil), nil, time.Millisecond)
	if err := model.historyStore.Append(first.ID, firstSaved); err != nil {
		t.Fatal(err)
	}
	if err := model.historyStore.Append(second.ID, secondSaved); err != nil {
		t.Fatal(err)
	}
	if err := model.reloadLists(); err != nil {
		t.Fatal(err)
	}
	if model.rctx.Request().ID != first.ID || string(model.rctx.Response().Content) != "from-one" {
		t.Fatalf("first %v", model.rctx.Response())
	}

	model.setFocus(views.CollectionPaneView)
	model.Update(key("j"))
	if model.rctx.Request().ID != second.ID || string(model.rctx.Response().Content) != "from-two" {
		t.Fatalf("second id %s body %v", model.selectedID(), model.rctx.Response())
	}
	model.Update(key("k"))
	if model.rctx.Request().ID != first.ID || string(model.rctx.Response().Content) != "from-one" {
		t.Fatal("back to first")
	}
}

func TestDeleteRequestRemovesHistoryAndCopyDoesNot(t *testing.T) {
	model := newTestModel(t)
	req := internal.NewRequest(http.MethodGet, "http://example.com").WithName("kept")
	if err := model.requestStore.CreateRequest(*req); err != nil {
		t.Fatal(err)
	}
	entry := internal.NewHistoryEntry("GET", req.URL, internal.NewResponse(200, []byte("kept"), nil), nil, time.Millisecond)
	if err := model.historyStore.Append(req.ID, entry); err != nil {
		t.Fatal(err)
	}
	if err := model.reloadLists(); err != nil {
		t.Fatal(err)
	}

	model.Update(messages.CopyRequestMsg{Req: *model.rctx.Request()})
	if model.status != "" {
		t.Fatal(model.status)
	}
	reqs, err := model.requestStore.ListRequests()
	if err != nil {
		t.Fatal(err)
	}
	var copyID string
	for _, saved := range reqs {
		if saved.ID != req.ID {
			copyID = saved.ID
		}
	}
	if copyID == "" {
		t.Fatal("copy was not saved")
	}
	if _, err := os.Stat(historyDir(t, model, copyID)); !os.IsNotExist(err) {
		t.Fatalf("copy history err %v", err)
	}
	if _, err := os.Stat(filepath.Join(historyDir(t, model, req.ID), entry.ID)); err != nil {
		t.Fatal(err)
	}

	model.Update(messages.DeleteRequestMsg{ID: req.ID})
	if model.status != "" {
		t.Fatal(model.status)
	}
	if _, err := os.Stat(historyDir(t, model, req.ID)); !os.IsNotExist(err) {
		t.Fatalf("deleted history err %v", err)
	}
}

func TestSwitchingCollectionsLoadsThatHistory(t *testing.T) {
	model := newTestModel(t)
	req := internal.NewRequest(http.MethodGet, "http://example.com").WithName("home")
	if err := model.requestStore.CreateRequest(*req); err != nil {
		t.Fatal(err)
	}
	entry := internal.NewHistoryEntry("GET", req.URL, internal.NewResponse(200, []byte("home-body"), nil), nil, time.Millisecond)
	if err := model.historyStore.Append(req.ID, entry); err != nil {
		t.Fatal(err)
	}
	model.Update(messages.SetCollectionMsg{Collection: "other"})
	if model.status != "" {
		t.Fatal(model.status)
	}
	if model.rctx.Response() != nil {
		t.Fatal("other collection showed the previous response")
	}
	model.Update(messages.SetCollectionMsg{Collection: internal.DEFAULT_COLLECTION_NAME})
	if model.status != "" {
		t.Fatal(model.status)
	}
	if model.rctx.Empty() || model.rctx.Request().ID != req.ID {
		t.Fatal("default request was not selected")
	}
	if model.rctx.Response() == nil || string(model.rctx.Response().Content) != "home-body" {
		t.Fatalf("body %v", model.rctx.Response())
	}
}

func TestRenameCollectionKeepsHistory(t *testing.T) {
	model := newTestModel(t)
	req := internal.NewRequest(http.MethodGet, "http://example.com").WithName("kept")
	if err := model.requestStore.CreateRequest(*req); err != nil {
		t.Fatal(err)
	}
	entry := internal.NewHistoryEntry("GET", req.URL, internal.NewResponse(200, []byte("kept-body"), nil), nil, time.Millisecond)
	if err := model.historyStore.Append(req.ID, entry); err != nil {
		t.Fatal(err)
	}
	model.Update(messages.UpdateCollectionMsg{
		OldName: internal.DEFAULT_COLLECTION_NAME,
		NewName: "renamed",
	})
	if model.status != "" {
		t.Fatal(model.status)
	}
	if model.collectionStore.CurrentCollection() != "renamed" {
		t.Fatalf("collection %s", model.collectionStore.CurrentCollection())
	}
	loaded, err := model.historyStore.List(req.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded) != 1 || string(loaded[0].Body) != "kept-body" {
		t.Fatalf("%+v", loaded)
	}
}

func TestSaveStillKeepsAnOlderSelection(t *testing.T) {
	model := newTestModel(t)
	req := internal.NewRequest(http.MethodGet, "http://example.com").WithName("one")
	if err := model.requestStore.CreateRequest(*req); err != nil {
		t.Fatal(err)
	}
	if err := model.reloadLists(); err != nil {
		t.Fatal(err)
	}
	model.rctx.SetResult(internal.NewResponse(200, []byte("older"), nil), nil, time.Millisecond)
	model.rctx.SetResult(internal.NewResponse(201, []byte("newer"), nil), nil, time.Millisecond)
	model.rctx.Select(1)
	fingerprint := model.rctx.Fingerprint()
	model.Update(messages.UpdateRequestMsg{Func: func(r *internal.Request) {
		r.Name = "renamed"
	}})
	if model.status != "" {
		t.Fatal(model.status)
	}
	if model.rctx.Fingerprint() != fingerprint || model.rctx.Selected() != 1 {
		t.Fatal("save reset the selected attempt")
	}
	if model.rctx.Response() == nil || string(model.rctx.Response().Content) != "older" {
		t.Fatal("save cleared the older attempt")
	}
}

func TestResponsePaneShowsHistoryFromTheModel(t *testing.T) {
	model := newTestModel(t)
	req := internal.NewRequest(http.MethodGet, "http://example.com")
	if err := model.requestStore.CreateRequest(*req); err != nil {
		t.Fatal(err)
	}
	older := internal.HistoryEntry{
		ID:         internal.RandomID(),
		At:         time.Date(2020, 3, 4, 5, 6, 0, 0, time.Local),
		Duration:   time.Millisecond,
		Method:     "GET",
		URL:        req.URL,
		StatusCode: 200,
		Body:       []byte("older-body"),
	}
	newer := internal.HistoryEntry{
		ID:         internal.RandomID(),
		At:         time.Now().UTC(),
		Duration:   2 * time.Millisecond,
		Method:     "GET",
		URL:        req.URL,
		StatusCode: 204,
		Body:       []byte("newer-body"),
	}
	if err := model.historyStore.Append(req.ID, older); err != nil {
		t.Fatal(err)
	}
	if err := model.historyStore.Append(req.ID, newer); err != nil {
		t.Fatal(err)
	}
	if err := model.reloadLists(); err != nil {
		t.Fatal(err)
	}
	model.setFocus(views.ResponsePaneView)
	model.Update(key("]"))
	model.Update(key("]"))
	model.Update(key("j"))
	view := viewContent(model)
	if !strings.Contains(view, "2/2") || !strings.Contains(view, "03-04 05:06") || !strings.Contains(view, "older-body") {
		t.Fatalf("history view %q", view)
	}
	if !strings.Contains(model.navigation.View(), "Open body: <enter>") {
		t.Fatalf("hints %q", model.navigation.View())
	}
	model.Update(key("["))
	view = viewContent(model)
	if !strings.Contains(view, "older-body") || !strings.Contains(view, "2/2") {
		t.Fatalf("body view %q", view)
	}
}
