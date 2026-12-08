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

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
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
	historyStore, err := internal.NewHistoryFileStore(collectionStore.CurrentCollectionHistoryDir())
	if err != nil {
		t.Fatal(err)
	}
	model := NewRootModel(collectionStore, requestStore, historyStore, WithCollectionPaneWidth(0.33))
	model.Init()
	model.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	return model
}

func key(s string) tea.KeyPressMsg {
	msg := tea.KeyPressMsg{Text: s}
	if r := []rune(s); len(r) == 1 {
		msg.Code = r[0]
	}
	return msg
}

func viewContent(model *RootModel) string {
	return model.View().Content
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
	model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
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

func TestNavigationHintsFollowFocus(t *testing.T) {
	model := newTestModel(t)
	model.setFocus(views.CollectionPaneView)
	if !strings.Contains(model.navigation.View(), "Select: <enter> | Execute: x | New: n | Rename: r | Delete: d | Copy: c") {
		t.Fatalf("collection hints %q", model.navigation.View())
	}
	model.setFocus(views.UrlPaneView)
	view := model.navigation.View()
	if !strings.Contains(view, "Execute: x | Select method: m | Edit: <enter> | Rename: r | Back: <esc>") {
		t.Fatalf("url hints %q", view)
	}
	if strings.Contains(view, "Delete: d") {
		t.Fatalf("url hints include delete: %q", view)
	}
}

func TestMouseClickFocusesPaneAndSelectsRow(t *testing.T) {
	model := newTestModel(t)
	var ids []string
	for _, name := range []string{"one", "two", "three"} {
		req := internal.NewRequest(http.MethodGet, "http://example.com/"+name).WithName(name)
		if err := model.requestStore.CreateRequest(*req); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, req.ID)
	}
	if err := model.reloadLists(); err != nil {
		t.Fatal(err)
	}
	collection := paneRectFor(t, model, views.CollectionPaneView)
	model.Update(leftClick(collection.x+2, collection.y+2))
	if model.focus != views.CollectionPaneView {
		t.Fatalf("focus %v", model.focus)
	}
	if model.rctx.Empty() || model.rctx.Request().ID != ids[1] {
		t.Fatalf("selected %v", model.rctx.Request())
	}

	urlPane := paneRectFor(t, model, views.UrlPaneView)
	model.Update(leftClick(urlPane.x+2, urlPane.y+1))
	if model.focus != views.UrlPaneView {
		t.Fatalf("focus %v", model.focus)
	}
	if model.rctx.Request().ID != ids[1] {
		t.Fatal("url click changed the selection")
	}

	req := model.rctx.Request().Copy()
	req.Body = "UNIQUE_BODY_MARKER"
	if err := model.requestStore.UpdateRequest(req); err != nil {
		t.Fatal(err)
	}
	if err := model.reloadLists(); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(viewContent(model), "UNIQUE_BODY_MARKER") {
		t.Fatal("body is visible before the tab click")
	}
	request := paneRectFor(t, model, views.RequestPaneView)
	model.Update(leftClick(request.x+1+19, request.y+1))
	if model.focus != views.RequestPaneView {
		t.Fatalf("focus %v", model.focus)
	}
	if !strings.Contains(viewContent(model), "UNIQUE_BODY_MARKER") {
		t.Fatal("body tab did not show the body")
	}
}

func TestMouseMotionDoesNotReloadOrMoveFocus(t *testing.T) {
	model := newTestModel(t)
	req := internal.NewRequest(http.MethodGet, "http://example.com").WithName("one")
	if err := model.requestStore.CreateRequest(*req); err != nil {
		t.Fatal(err)
	}
	if err := model.reloadLists(); err != nil {
		t.Fatal(err)
	}
	model.setFocus(views.UrlPaneView)
	if err := os.Remove(filepath.Join(model.collectionStore.CurrentCollectionRequestDir(), req.ID)); err != nil {
		t.Fatal(err)
	}
	model.Update(tea.MouseMotionMsg{X: 2, Y: 2, Button: tea.MouseLeft})
	if model.focus != views.UrlPaneView {
		t.Fatalf("focus %v", model.focus)
	}
	if model.rctx.Empty() || model.rctx.Request().ID != req.ID {
		t.Fatal("motion reloaded the collection")
	}
}

func TestMouseIgnoredWhileDialogIsOpen(t *testing.T) {
	model := newTestModel(t)
	req := internal.NewRequest(http.MethodGet, "http://example.com")
	if err := model.requestStore.CreateRequest(*req); err != nil {
		t.Fatal(err)
	}
	if err := model.reloadLists(); err != nil {
		t.Fatal(err)
	}
	model.setFocus(views.UrlPaneView)
	model.Update(key("m"))
	if model.focus != views.SelectMethodDialogView {
		t.Fatalf("focus %v", model.focus)
	}
	collection := paneRectFor(t, model, views.CollectionPaneView)
	model.Update(leftClick(collection.x+2, collection.y+2))
	if model.focus != views.SelectMethodDialogView {
		t.Fatalf("click changed focus to %v", model.focus)
	}
}

func TestMouseWheelScrollsResponseWithoutFocus(t *testing.T) {
	model := newTestModel(t)
	req := internal.NewRequest(http.MethodGet, "http://example.com")
	if err := model.requestStore.CreateRequest(*req); err != nil {
		t.Fatal(err)
	}
	if err := model.reloadLists(); err != nil {
		t.Fatal(err)
	}
	model.rctx.SetResult(internal.NewResponse(200, []byte(strings.Repeat("line\n", 80)), nil), nil, time.Millisecond)
	model.responsePane.Refresh()
	model.setFocus(views.ResponsePaneView)
	model.Update(key("]"))
	model.setFocus(views.CollectionPaneView)
	before := viewContent(model)
	rect := paneRectFor(t, model, views.ResponsePaneView)
	model.Update(tea.MouseWheelMsg{
		X:      rect.x + 3,
		Y:      rect.y + 4,
		Button: tea.MouseWheelDown,
	})
	if model.focus != views.CollectionPaneView {
		t.Fatalf("wheel moved focus to %v", model.focus)
	}
	if viewContent(model) == before {
		t.Fatal("wheel did not scroll the response body")
	}
}

func TestRenderedPanesMatchHitRects(t *testing.T) {
	model := newTestModel(t)
	lines := strings.Split(viewContent(model), "\n")
	checks := []struct {
		marker string
		view   views.View
	}{
		{marker: "[2]", view: views.CollectionListPaneView},
		{marker: "[4]", view: views.RequestPaneView},
		{marker: "[5]", view: views.ResponsePaneView},
	}
	for _, check := range checks {
		found := -1
		for i, line := range lines {
			if strings.Contains(line, check.marker) {
				found = i
				break
			}
		}
		rect := paneRectFor(t, model, check.view)
		if found != rect.y {
			t.Fatalf("%s rendered on line %d, hit rect y %d", check.marker, found, rect.y)
		}
	}
}

func paneRectFor(t *testing.T, model *RootModel, view views.View) paneRect {
	t.Helper()
	for _, rect := range model.paneRects() {
		if rect.view == view {
			return rect
		}
	}
	t.Fatalf("missing rect %v", view)
	return paneRect{}
}

func leftClick(x, y int) tea.MouseClickMsg {
	return tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft}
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

func TestViewKeepsAltScreenAndMouse(t *testing.T) {
	model := newTestModel(t)
	view := model.View()
	if !view.AltScreen || view.MouseMode != tea.MouseModeCellMotion {
		t.Fatalf("alt %v mouse %v", view.AltScreen, view.MouseMode)
	}
	model.Update(tea.WindowSizeMsg{Width: 20, Height: 5})
	view = model.View()
	if !view.AltScreen || view.MouseMode != tea.MouseModeCellMotion {
		t.Fatal("small terminal dropped alt screen or mouse")
	}
	if !strings.Contains(view.Content, "Not enough space") {
		t.Fatalf("content %q", view.Content)
	}
}

func TestLayoutFitsWindow(t *testing.T) {
	model := newTestModel(t)
	req := internal.NewRequest(http.MethodPost, "http://example.com/"+strings.Repeat("segment/", 30)).
		WithName(strings.Repeat("long-name-", 20))
	if err := model.requestStore.CreateRequest(*req); err != nil {
		t.Fatal(err)
	}
	if err := model.reloadLists(); err != nil {
		t.Fatal(err)
	}
	model.rctx.SetResult(internal.NewResponse(200, []byte(strings.Repeat("response body text ", 40)), nil), nil, time.Millisecond)
	model.responsePane.Refresh()
	model.setFocus(views.ResponsePaneView)
	model.Update(key("]"))
	lines := strings.Split(viewContent(model), "\n")
	if len(lines) > 40 {
		t.Fatalf("%d lines", len(lines))
	}
	for i, line := range lines {
		if width := ansi.StringWidth(line); width > 120 {
			t.Fatalf("line %d is %d columns", i, width)
		}
	}
}
