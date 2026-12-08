package states

import (
	"errors"
	"testing"
	"time"

	"github.com/gabrielfu/refire/internal"
)

func TestSetResultSelectsNewestAndKeepsSameRequest(t *testing.T) {
	ctx := NewRequestContext()
	req := internal.NewRequest("GET", "http://example.com/first")
	ctx.SetRequest(req)
	ctx.SetResult(internal.NewResponse(200, []byte("one"), nil), nil, time.Millisecond)
	ctx.SetResult(internal.NewResponse(404, []byte("two"), nil), errors.New("dial tcp"), 2*time.Millisecond)
	if ctx.Selected() != 0 || len(ctx.History()) != 2 {
		t.Fatalf("selected %d len %d", ctx.Selected(), len(ctx.History()))
	}
	if ctx.Response() != nil || ctx.Error() == nil || ctx.Error().Error() != "dial tcp" {
		t.Fatalf("resp %v err %v", ctx.Response(), ctx.Error())
	}
	if ctx.Duration() != 2*time.Millisecond {
		t.Fatalf("duration %s", ctx.Duration())
	}
	if ctx.History()[0].Method != "GET" || ctx.History()[0].URL != req.URL {
		t.Fatalf("attempt %+v", ctx.History()[0])
	}

	fingerprint := ctx.Fingerprint()
	ctx.Select(1)
	if ctx.Fingerprint() == fingerprint {
		t.Fatal("select kept the fingerprint")
	}
	if ctx.Selected() != 1 || ctx.Response() == nil || string(ctx.Response().Content) != "one" {
		t.Fatalf("selected body %v", ctx.Response())
	}
	fingerprint = ctx.Fingerprint()
	ctx.Select(1)
	if ctx.Fingerprint() != fingerprint {
		t.Fatal("same index changed the fingerprint")
	}
	ctx.Select(-1)
	ctx.Select(9)
	if ctx.Selected() != 1 || ctx.Fingerprint() != fingerprint {
		t.Fatal("out of range select moved")
	}

	same := req.Copy()
	same.URL = "http://example.com/edited"
	ctx.SetRequest(&same)
	if ctx.Fingerprint() != fingerprint || ctx.Selected() != 1 || string(ctx.Response().Content) != "one" {
		t.Fatal("same id reloaded history")
	}
	if ctx.Request().URL != same.URL {
		t.Fatal("request was not replaced")
	}
}

func TestDifferentRequestLoadsHistory(t *testing.T) {
	saved := internal.HistoryEntry{
		ID:         "savedentry00000000000001",
		At:         time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC),
		Method:     "POST",
		URL:        "http://example.com/saved",
		StatusCode: 201,
		Body:       []byte("saved"),
		Duration:   5 * time.Millisecond,
	}
	req := internal.NewRequest("GET", "http://example.com")
	other := internal.NewRequest("PUT", "http://example.com/other")
	ctx := NewRequestContext()
	ctx.SetHistoryLoader(func(id string) []internal.HistoryEntry {
		if id == req.ID {
			return []internal.HistoryEntry{saved}
		}
		return nil
	})
	ctx.SetRequest(req)
	ctx.SetResult(internal.NewResponse(200, []byte("live"), nil), nil, time.Millisecond)
	ctx.SetRequest(other)
	if ctx.Response() != nil || ctx.Error() != nil || len(ctx.History()) != 0 {
		t.Fatal("other request kept history")
	}
	ctx.SetRequest(req)
	if ctx.Selected() != 0 || ctx.Response() == nil || string(ctx.Response().Content) != "saved" {
		t.Fatalf("loaded %+v", ctx.Response())
	}
	if ctx.Duration() != saved.Duration || ctx.History()[0].URL != saved.URL {
		t.Fatalf("entry %+v", ctx.History()[0])
	}
}

func TestRecordTrimsToMax(t *testing.T) {
	ctx := NewRequestContext()
	ctx.SetRequest(internal.NewRequest("GET", "http://example.com"))
	var newest string
	for i := 0; i < internal.MaxHistoryEntries+1; i++ {
		entry := internal.HistoryEntry{
			ID:         internal.RandomID(),
			At:         time.Now().UTC(),
			StatusCode: 200,
			Body:       []byte("x"),
		}
		ctx.Record(entry)
		newest = entry.ID
	}
	history := ctx.History()
	if len(history) != internal.MaxHistoryEntries || history[0].ID != newest || ctx.Selected() != 0 {
		t.Fatalf("len %d selected %d id %s", len(history), ctx.Selected(), history[0].ID)
	}
}

func TestClearDropsHistory(t *testing.T) {
	ctx := NewRequestContext()
	ctx.SetRequest(internal.NewRequest("GET", "http://example.com"))
	ctx.SetResult(internal.NewResponse(200, []byte("ok"), nil), nil, time.Millisecond)
	ctx.Clear()
	if !ctx.Empty() || ctx.Response() != nil || ctx.Error() != nil || len(ctx.History()) != 0 || ctx.Fingerprint() != "" {
		t.Fatal("clear left state")
	}
	if ctx.Duration() != 0 || ctx.Selected() != 0 {
		t.Fatal("clear left selection")
	}
}
