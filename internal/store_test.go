package internal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewCollectionStoreCreatesDefault(t *testing.T) {
	store, err := NewCollectionStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if store.CurrentCollection() != DEFAULT_COLLECTION_NAME {
		t.Fatalf("current %q", store.CurrentCollection())
	}
	info, err := os.Stat(store.CollectionDir(DEFAULT_COLLECTION_NAME))
	if err != nil {
		t.Fatal(err)
	}
	if !info.IsDir() {
		t.Fatal("default collection is not a directory")
	}
	entries, err := os.ReadDir(filepath.Join(store.Root(), "collections"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != DEFAULT_COLLECTION_NAME {
		t.Fatalf("collections %+v", entries)
	}
}

func TestCollectionNameValidation(t *testing.T) {
	store, err := NewCollectionStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"", ".", "..", " ", `a/b`, `a\b`} {
		if err := store.CreateCollection(name); err == nil {
			t.Fatalf("created %q", name)
		}
		if err := store.RenameCollection(DEFAULT_COLLECTION_NAME, name); err == nil {
			t.Fatalf("renamed to %q", name)
		}
		if err := store.DeleteCollection(name); err == nil {
			t.Fatalf("deleted %q", name)
		}
	}
	if err := store.CreateCollection("my collection"); err != nil {
		t.Fatal(err)
	}
}

func TestRequestYAMLBodyRoundTripAndLegacyList(t *testing.T) {
	dir := t.TempDir()
	store, err := NewRequestFileStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	req := NewRequest(httpMethod(), "http://example.com").
		WithName("saved").
		WithBody("{\n  \"a\": 1\n}")
	if err := store.CreateRequest(*req); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, req.ID))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if strings.Contains(text, "\n- 123\n") || strings.Contains(text, "\n    - 123\n") {
		t.Fatalf("body stored as byte list:\n%s", text)
	}
	if !strings.Contains(text, `"a": 1`) && !strings.Contains(text, `"a":1`) {
		t.Fatalf("yaml missing json text:\n%s", text)
	}
	loaded, err := store.GetRequest(req.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Body != req.Body {
		t.Fatalf("body %q", loaded.Body)
	}

	legacy := "id: legacyid\nname: old\nmethod: POST\nurl: http://example.com\nbody:\n  - 123\n  - 34\n  - 97\n  - 34\n  - 58\n  - 49\n  - 125\n"
	if err := os.WriteFile(filepath.Join(dir, "legacyid"), []byte(legacy), 0644); err != nil {
		t.Fatal(err)
	}
	old, err := store.GetRequest("legacyid")
	if err != nil {
		t.Fatal(err)
	}
	if old.Body != `{"a":1}` {
		t.Fatalf("legacy body %q", old.Body)
	}
}

func TestLegacyParamsFoldIntoURLOnce(t *testing.T) {
	dir := t.TempDir()
	store, err := NewRequestFileStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	legacy := "" +
		"id: legacyparams\n" +
		"name: q\n" +
		"method: GET\n" +
		"url: http://example.com/items?a=1\n" +
		"params:\n" +
		"    - key: b\n" +
		"      value: \"2\"\n" +
		"    - key: a\n" +
		"      value: \"9\"\n"
	if err := os.WriteFile(filepath.Join(dir, "legacyparams"), []byte(legacy), 0644); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.GetRequest("legacyparams")
	if err != nil {
		t.Fatal(err)
	}
	if loaded.URL != "http://example.com/items?a=1&b=2&a=9" {
		t.Fatalf("url %s", loaded.URL)
	}
	if len(loaded.Params) != 3 || loaded.Params[2].Key != "a" || loaded.Params[2].Value != "9" {
		t.Fatalf("params %+v", loaded.Params)
	}
	if err := store.UpdateRequest(loaded); err != nil {
		t.Fatal(err)
	}
	text, err := os.ReadFile(filepath.Join(dir, "legacyparams"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(text), "params:") {
		t.Fatalf("params written back:\n%s", text)
	}
	if !strings.Contains(string(text), "url: http://example.com/items?a=1&b=2&a=9") {
		t.Fatalf("saved url:\n%s", text)
	}
	again, err := store.GetRequest("legacyparams")
	if err != nil {
		t.Fatal(err)
	}
	if again.URL != loaded.URL {
		t.Fatalf("reloaded url %s", again.URL)
	}
	if len(again.Params) != 3 {
		t.Fatalf("reloaded params %+v", again.Params)
	}
}

func TestListRequestsRepairsCatalogWithoutPanicking(t *testing.T) {
	dir := t.TempDir()
	store, err := NewRequestFileStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	first := NewRequest(httpMethod(), "http://example.com/1").WithName("first")
	second := NewRequest(httpMethod(), "http://example.com/2").WithName("second")
	third := NewRequest(httpMethod(), "http://example.com/3").WithName("third")
	for _, req := range []*Request{first, second, third} {
		if err := store.CreateRequest(*req); err != nil {
			t.Fatal(err)
		}
	}
	catalog := []string{second.ID, "missing-id", first.ID, second.ID}
	if err := store.WriteCatalog(catalog); err != nil {
		t.Fatal(err)
	}
	listed, err := store.ListRequests()
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 3 {
		t.Fatalf("len %d", len(listed))
	}
	if listed[0].ID != second.ID || listed[1].ID != first.ID || listed[2].ID != third.ID {
		t.Fatalf("order %s %s %s", listed[0].ID, listed[1].ID, listed[2].ID)
	}
}

func TestCreateRequestRejectsPathID(t *testing.T) {
	store, err := NewRequestFileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	req := NewRequest(httpMethod(), "http://example.com")
	req.ID = "../escape"
	if err := store.CreateRequest(*req); err == nil {
		t.Fatal("expected invalid id error")
	}
}

func httpMethod() string {
	return "GET"
}
