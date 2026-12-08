package internal

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestHistoryRoundTrip(t *testing.T) {
	store, err := NewHistoryFileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	reqID := RandomID()
	at := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	entry := HistoryEntry{
		ID:         RandomID(),
		At:         at,
		Duration:   1500 * time.Millisecond,
		Method:     "POST",
		URL:        "http://example.com/items?q=1",
		StatusCode: 201,
		Headers:    KVPairs{{Key: "Content-Type", Value: "application/json"}},
		Body:       []byte("{\n  \"a\": 1\n}"),
	}
	if err := store.Append(reqID, entry); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(store.requestDir(reqID), entry.ID))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.Contains(text, "2024-01-02T03:04:05Z") {
		t.Fatalf("timestamp missing:\n%s", text)
	}
	if !strings.Contains(text, "duration: 1.5s") {
		t.Fatalf("duration missing:\n%s", text)
	}
	loaded, err := store.List(reqID)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded) != 1 {
		t.Fatalf("len %d", len(loaded))
	}
	got := loaded[0]
	if !got.At.Equal(at) || got.Duration != entry.Duration || got.Method != entry.Method || got.URL != entry.URL {
		t.Fatalf("meta %+v", got)
	}
	if got.StatusCode != 201 || got.Error != "" || got.Truncated {
		t.Fatalf("result %+v", got)
	}
	if len(got.Headers) != 1 || got.Headers[0].Key != "Content-Type" || got.Headers[0].Value != "application/json" {
		t.Fatalf("headers %+v", got.Headers)
	}
	if string(got.Body) != string(entry.Body) || got.ID != entry.ID {
		t.Fatalf("body %q id %s", got.Body, got.ID)
	}
}

func TestHistoryErrorOmitsStatusAndBody(t *testing.T) {
	store, err := NewHistoryFileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	reqID := RandomID()
	entry := NewHistoryEntry("GET", "http://example.com", NewResponse(200, []byte("hidden"), KVPairs{{Key: "A", Value: "1"}}), errors.New("dial tcp"), time.Second)
	if err := store.Append(reqID, entry); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(store.requestDir(reqID), entry.ID))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if strings.Contains(text, "status:") || strings.Contains(text, "hidden") || strings.Contains(text, "key:") {
		t.Fatalf("error file kept the response:\n%s", text)
	}
	loaded, err := store.List(reqID)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded) != 1 || loaded[0].Error != "dial tcp" || loaded[0].StatusCode != 0 || len(loaded[0].Body) != 0 {
		t.Fatalf("%+v", loaded)
	}
	if loaded[0].Method != "GET" || loaded[0].URL != "http://example.com" || loaded[0].Duration != time.Second {
		t.Fatalf("attempt %+v", loaded[0])
	}
}

func TestNewHistoryEntryTruncatesAndCopies(t *testing.T) {
	body := bytes.Repeat([]byte("a"), maxHistoryBody+10)
	headers := KVPairs{{Key: "A", Value: "1"}}
	resp := NewResponse(200, body, headers)
	entry := NewHistoryEntry("GET", "http://example.com", resp, nil, time.Millisecond)
	if !entry.Truncated || len(entry.Body) != maxHistoryBody {
		t.Fatalf("truncated %v len %d", entry.Truncated, len(entry.Body))
	}
	if len(resp.Content) != maxHistoryBody+10 {
		t.Fatal("response body was mutated")
	}
	headers[0].Value = "changed"
	if entry.Headers[0].Value != "1" {
		t.Fatal("headers were not copied")
	}
	exact := NewHistoryEntry("GET", "http://example.com", NewResponse(204, bytes.Repeat([]byte("b"), maxHistoryBody), nil), nil, 0)
	if exact.Truncated || len(exact.Body) != maxHistoryBody {
		t.Fatalf("exact cap truncated %v len %d", exact.Truncated, len(exact.Body))
	}
}

func TestHistoryOrderCapAndSkippedFile(t *testing.T) {
	root := t.TempDir()
	store, err := NewHistoryFileStore(root)
	if err != nil {
		t.Fatal(err)
	}
	reqID := RandomID()
	if entries, err := store.List(reqID); err != nil || len(entries) != 0 {
		t.Fatalf("missing list %+v %v", entries, err)
	}
	if err := store.DeleteRequest(reqID); err != nil {
		t.Fatal(err)
	}

	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	var oldestID, newestID string
	for i := 0; i < MaxHistoryEntries+1; i++ {
		entry := HistoryEntry{
			ID:         RandomID(),
			At:         base.Add(time.Duration(i) * time.Hour),
			Method:     "GET",
			URL:        "http://example.com",
			StatusCode: 200,
			Body:       []byte(strconv.Itoa(i)),
		}
		if err := store.Append(reqID, entry); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			oldestID = entry.ID
		}
		newestID = entry.ID
	}
	bad := filepath.Join(store.requestDir(reqID), RandomID())
	if err := os.WriteFile(bad, []byte("body: ["), 0644); err != nil {
		t.Fatal(err)
	}
	ignored := filepath.Join(store.requestDir(reqID), "has.dot")
	if err := os.WriteFile(ignored, []byte("id: nope\n"), 0644); err != nil {
		t.Fatal(err)
	}

	entries, err := store.List(reqID)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != MaxHistoryEntries {
		t.Fatalf("len %d", len(entries))
	}
	if entries[0].ID != newestID || string(entries[0].Body) != strconv.Itoa(MaxHistoryEntries) {
		t.Fatalf("newest %+v", entries[0])
	}
	if string(entries[len(entries)-1].Body) != "1" {
		t.Fatalf("oldest kept %q", entries[len(entries)-1].Body)
	}
	if _, err := os.Stat(filepath.Join(store.requestDir(reqID), oldestID)); !os.IsNotExist(err) {
		t.Fatalf("oldest file err %v", err)
	}
	if _, err := os.Stat(bad); err != nil {
		t.Fatal(err)
	}
	all, err := store.readAll(reqID)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != MaxHistoryEntries {
		t.Fatalf("unreadable file was listed: %d", len(all))
	}
}

func TestHistoryMissingAtSortsLast(t *testing.T) {
	store, err := NewHistoryFileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	reqID := RandomID()
	dated := HistoryEntry{
		ID:         RandomID(),
		At:         time.Date(2024, 5, 6, 7, 8, 9, 0, time.UTC),
		StatusCode: 200,
		Body:       []byte("dated"),
	}
	missing := HistoryEntry{ID: RandomID(), StatusCode: 200, Body: []byte("none")}
	if err := store.Append(reqID, dated); err != nil {
		t.Fatal(err)
	}
	if err := store.Append(reqID, missing); err != nil {
		t.Fatal(err)
	}
	entries, err := store.List(reqID)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[0].ID != dated.ID || entries[1].ID != missing.ID {
		t.Fatalf("%+v", entries)
	}
}

func TestHistoryRejectsBadIDs(t *testing.T) {
	store, err := NewHistoryFileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	entry := HistoryEntry{ID: RandomID(), StatusCode: 200}
	for _, id := range []string{"", "../x", "a/b", "has.dot"} {
		if err := store.Append(id, entry); err == nil {
			t.Fatalf("append request %q", id)
		}
		if _, err := store.List(id); err == nil {
			t.Fatalf("list request %q", id)
		}
		if err := store.DeleteRequest(id); err == nil {
			t.Fatalf("delete request %q", id)
		}
	}
	if err := store.Append(RandomID(), HistoryEntry{ID: "../x"}); err == nil {
		t.Fatal("append entry")
	}
}

func TestHistoryDeleteRequestRemovesDirectory(t *testing.T) {
	store, err := NewHistoryFileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	reqID := RandomID()
	entry := NewHistoryEntry("GET", "http://example.com", NewResponse(200, []byte("ok"), nil), nil, time.Millisecond)
	if err := store.Append(reqID, entry); err != nil {
		t.Fatal(err)
	}
	if err := store.DeleteRequest(reqID); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(store.requestDir(reqID)); !os.IsNotExist(err) {
		t.Fatalf("dir err %v", err)
	}
}
