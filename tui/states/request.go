// Manages the current selected request
package states

import (
	"time"

	"github.com/gabrielfu/agora/internal"
)

type RequestContext struct {
	req         *internal.Request
	resp        *internal.Response
	err         error
	fingerprint string // changes only when the response result changes
	duration    time.Duration
}

func NewRequestContext() *RequestContext {
	return &RequestContext{}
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

// SetRequest selects req. The same id keeps the current response and
// fingerprint so a list reload does not reset the response viewport.
// A different id clears the response.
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
	c.resp = nil
	c.err = nil
	c.duration = 0
	c.newFingerprint()
}

func (c *RequestContext) Response() *internal.Response {
	return c.resp
}

func (c *RequestContext) Error() error {
	return c.err
}

func (c *RequestContext) Duration() time.Duration {
	return c.duration
}

// SetResult records one execute attempt and bumps the response fingerprint once.
func (c *RequestContext) SetResult(resp *internal.Response, err error, d time.Duration) {
	c.resp = resp
	c.err = err
	c.duration = d
	c.newFingerprint()
}

func (c *RequestContext) Clear() {
	c.req = nil
	c.resp = nil
	c.err = nil
	c.fingerprint = ""
	c.duration = 0
}
