// Manages the current selected request
package states

import (
	"errors"
	"time"

	"github.com/gabrielfu/refire/internal"
)

// HistoryLoader reads the saved attempts for a request, newest first.
type HistoryLoader func(requestID string) []internal.HistoryEntry

type RequestContext struct {
	req         *internal.Request
	history     []internal.HistoryEntry
	selected    int
	fingerprint string // changes only when the shown response changes
	load        HistoryLoader
}

func NewRequestContext() *RequestContext {
	return &RequestContext{}
}

func (c *RequestContext) SetHistoryLoader(load HistoryLoader) {
	c.load = load
}

func (c *RequestContext) Fingerprint() string {
	return c.fingerprint
}

func (c *RequestContext) newFingerprint() {
	c.fingerprint = internal.RandomID()
}

func (c *RequestContext) Empty() bool {
	return c.req == nil
}

func (c *RequestContext) Request() *internal.Request {
	return c.req
}

// SetRequest selects req. The same id keeps the current history and
// fingerprint so a list reload does not reset the response viewport.
// A different id loads that request's history and selects the newest entry.
func (c *RequestContext) SetRequest(req *internal.Request) {
	if req == nil {
		c.Clear()
		return
	}
	if c.req != nil && c.req.ID == req.ID {
		c.req = req
		return
	}
	c.req = req
	c.history = nil
	c.selected = 0
	if c.load != nil {
		c.history = c.load(req.ID)
	}
	c.newFingerprint()
}

func (c *RequestContext) selectedEntry() (internal.HistoryEntry, bool) {
	if c.selected < 0 || c.selected >= len(c.history) {
		return internal.HistoryEntry{}, false
	}
	return c.history[c.selected], true
}

// SelectedEntry is the attempt the response pane is showing.
func (c *RequestContext) SelectedEntry() (internal.HistoryEntry, bool) {
	return c.selectedEntry()
}

// History is the newest-first list of attempts for the selected request.
func (c *RequestContext) History() []internal.HistoryEntry {
	if len(c.history) == 0 {
		return nil
	}
	out := make([]internal.HistoryEntry, len(c.history))
	copy(out, c.history)
	return out
}

// Selected is the index Response, Error, and Duration read. The newest is 0.
func (c *RequestContext) Selected() int {
	return c.selected
}

// Select shows the history entry at index.
// The current index leaves the fingerprint unchanged.
func (c *RequestContext) Select(index int) {
	if index < 0 || index >= len(c.history) || index == c.selected {
		return
	}
	c.selected = index
	c.newFingerprint()
}

func (c *RequestContext) Response() *internal.Response {
	entry, ok := c.selectedEntry()
	if !ok || entry.Error != "" {
		return nil
	}
	if entry.StatusCode == 0 && len(entry.Body) == 0 && len(entry.Headers) == 0 {
		return nil
	}
	return internal.NewResponse(entry.StatusCode, entry.Body, entry.Headers)
}

func (c *RequestContext) Error() error {
	entry, ok := c.selectedEntry()
	if !ok || entry.Error == "" {
		return nil
	}
	return errors.New(entry.Error)
}

func (c *RequestContext) Duration() time.Duration {
	entry, ok := c.selectedEntry()
	if !ok {
		return 0
	}
	return entry.Duration
}

// SetResult records one execute attempt and bumps the response fingerprint once.
// Method and URL come from the selected request.
func (c *RequestContext) SetResult(resp *internal.Response, err error, d time.Duration) {
	method, url := "", ""
	if c.req != nil {
		method = c.req.Method
		url = c.req.URL
	}
	c.Record(internal.NewHistoryEntry(method, url, resp, err, d))
}

// Record prepends entry, keeps the newest MaxHistoryEntries, and selects it.
func (c *RequestContext) Record(entry internal.HistoryEntry) {
	if entry.ID == "" {
		entry.ID = internal.RandomID()
	}
	if entry.At.IsZero() {
		entry.At = time.Now().UTC()
	}
	c.history = append([]internal.HistoryEntry{entry}, c.history...)
	if len(c.history) > internal.MaxHistoryEntries {
		c.history = c.history[:internal.MaxHistoryEntries]
	}
	c.selected = 0
	c.newFingerprint()
}

func (c *RequestContext) Clear() {
	c.req = nil
	c.history = nil
	c.selected = 0
	c.fingerprint = ""
}
