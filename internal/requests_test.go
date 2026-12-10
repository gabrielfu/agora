package internal

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

type closeTracker struct {
	io.Reader
	closed bool
}

func (c *closeTracker) Close() error {
	c.closed = true
	return nil
}

func TestExecuteJSONBody(t *testing.T) {
	var got struct {
		method, body, contentType, query, auth string
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		got.method = r.Method
		got.body = string(data)
		got.contentType = r.Header.Get("Content-Type")
		got.query = r.URL.RawQuery
		got.auth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	req := NewRequest(http.MethodPost, server.URL+"/items?a=1").
		WithBody("{\n  \"a\": 1\n}").
		WithParam("b", "2").
		WithParam("a", "9").
		WithHeader("Content-Type", "application/json").
		WithHeader("Authorization", "should-be-replaced").
		WithAuth(Auth{Type: AuthBearer, Token: "token"})

	resp, err := req.Execute(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status %d", resp.StatusCode)
	}
	if string(resp.Content) != `{"ok":true}` {
		t.Fatalf("content %s", resp.Content)
	}
	if got.method != http.MethodPost {
		t.Fatalf("method %s", got.method)
	}
	if got.body != `{"a":1}` {
		t.Fatalf("body %q", got.body)
	}
	if got.contentType != "application/json" {
		t.Fatalf("content type %s", got.contentType)
	}
	if got.auth != "Bearer token" {
		t.Fatalf("auth %s", got.auth)
	}
	if got.query != "a=1&a=9&b=2" {
		t.Fatalf("query %s", got.query)
	}
	if req.URL != server.URL+"/items?a=1" {
		t.Fatalf("url changed: %s", req.URL)
	}
}

func TestExecuteEmptyBodySendsNothing(t *testing.T) {
	for _, body := range []string{"", " \n\t"} {
		var gotLen int
		var contentType string
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			data, _ := io.ReadAll(r.Body)
			gotLen = len(data)
			contentType = r.Header.Get("Content-Type")
			w.WriteHeader(http.StatusNoContent)
		}))
		req := NewRequest(http.MethodGet, server.URL).WithBody(body)
		resp, err := req.Execute(context.Background())
		server.Close()
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusNoContent {
			t.Fatalf("status %d", resp.StatusCode)
		}
		if gotLen != 0 {
			t.Fatalf("body %q sent %d bytes", body, gotLen)
		}
		if contentType != "" {
			t.Fatalf("content type %q", contentType)
		}
	}
}

func TestExecuteKeepsExplicitContentType(t *testing.T) {
	var contentType string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		contentType = r.Header.Get("Content-Type")
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	req := NewRequest(http.MethodPost, server.URL).
		WithBody(`{"a":1}`).
		WithHeader("Content-Type", "text/plain")
	if _, err := req.Execute(context.Background()); err != nil {
		t.Fatal(err)
	}
	if contentType != "text/plain" {
		t.Fatalf("content type %s", contentType)
	}
}

func TestExecuteTextAndXMLBodies(t *testing.T) {
	tests := []struct {
		name, kind, body, contentType string
	}{
		{name: "text", kind: BodyText, body: "  hello\n", contentType: "text/plain; charset=utf-8"},
		{name: "xml", kind: BodyXML, body: "<a></a>", contentType: "application/xml"},
		{name: "text that is not json", kind: BodyText, body: "not json", contentType: "text/plain; charset=utf-8"},
		{name: "spaces", kind: BodyText, body: " \n\t", contentType: "text/plain; charset=utf-8"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var got, contentType string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				data, _ := io.ReadAll(r.Body)
				got = string(data)
				contentType = r.Header.Get("Content-Type")
				w.WriteHeader(http.StatusOK)
			}))
			defer server.Close()
			req := NewRequest(http.MethodPost, server.URL).
				WithBody(test.body).
				WithBodyType(test.kind).
				WithFormPair("kept", "1")
			if _, err := req.Execute(context.Background()); err != nil {
				t.Fatal(err)
			}
			if got != test.body {
				t.Fatalf("body %q", got)
			}
			if contentType != test.contentType {
				t.Fatalf("content type %s", contentType)
			}
			if req.Body != test.body || len(req.Form) != 1 {
				t.Fatalf("stored body %q form %+v", req.Body, req.Form)
			}
		})
	}
}

func TestExecuteTextKeepsExplicitContentType(t *testing.T) {
	var contentType string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		contentType = r.Header.Get("Content-Type")
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	req := NewRequest(http.MethodPost, server.URL).
		WithBody("hello").
		WithBodyType(BodyText).
		WithHeader("Content-Type", "text/csv")
	if _, err := req.Execute(context.Background()); err != nil {
		t.Fatal(err)
	}
	if contentType != "text/csv" {
		t.Fatalf("content type %s", contentType)
	}
}

func TestExecuteEmptyTextSendsNothing(t *testing.T) {
	var gotLen int
	var contentType string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		gotLen = len(data)
		contentType = r.Header.Get("Content-Type")
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	req := NewRequest(http.MethodPost, server.URL).WithBody("").WithBodyType(BodyXML)
	if _, err := req.Execute(context.Background()); err != nil {
		t.Fatal(err)
	}
	if gotLen != 0 || contentType != "" {
		t.Fatalf("len %d content type %q", gotLen, contentType)
	}
}

func TestExecuteFormBody(t *testing.T) {
	var got, contentType string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		got = string(data)
		contentType = r.Header.Get("Content-Type")
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	req := NewRequest(http.MethodPost, server.URL).
		WithBody("kept text").
		WithBodyType(BodyForm).
		WithFormPair("b", "1").
		WithFormPair("a", "2").
		WithFormPair("b", "3 x").
		WithFormPair("", "")
	if _, err := req.Execute(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got != "b=1&a=2&b=3+x&=" {
		t.Fatalf("body %q", got)
	}
	if contentType != "application/x-www-form-urlencoded" {
		t.Fatalf("content type %s", contentType)
	}
	if req.Body != "kept text" {
		t.Fatalf("stored text %q", req.Body)
	}
}

func TestExecuteEmptyFormSendsNothing(t *testing.T) {
	var gotLen int
	var contentType string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		gotLen = len(data)
		contentType = r.Header.Get("Content-Type")
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	req := NewRequest(http.MethodPost, server.URL).WithBody("unused").WithBodyType(BodyForm)
	if _, err := req.Execute(context.Background()); err != nil {
		t.Fatal(err)
	}
	if gotLen != 0 || contentType != "" {
		t.Fatalf("len %d content type %q", gotLen, contentType)
	}
}

func TestExecuteRejectsInvalidJSON(t *testing.T) {
	called := false
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		called = true
		return nil, nil
	})}
	req := NewRequest(http.MethodPost, "http://example.com").WithBody("not json")
	_, err := req.execute(context.Background(), client)
	if err == nil {
		t.Fatal("expected invalid json error")
	}
	if called {
		t.Fatal("invalid json was sent")
	}
}

func TestExecuteNon2xxIsSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusNotFound)
	}))
	defer server.Close()

	resp, err := NewRequest(http.MethodGet, server.URL).Execute(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status %d", resp.StatusCode)
	}
	if !strings.Contains(string(resp.Content), "nope") {
		t.Fatalf("content %q", resp.Content)
	}
}

func TestExecuteTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
	}))
	defer server.Close()

	client := &http.Client{Timeout: 20 * time.Millisecond}
	_, err := NewRequest(http.MethodGet, server.URL).execute(context.Background(), client)
	if err == nil {
		t.Fatal("expected timeout")
	}
}

func TestExecuteCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := NewRequest(http.MethodGet, "http://127.0.0.1:1").execute(ctx, &http.Client{})
	if err == nil {
		t.Fatal("expected cancel")
	}
}

func TestExecuteClosesResponseBody(t *testing.T) {
	body := &closeTracker{Reader: strings.NewReader("ok")}
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       body,
			Request:    r,
		}, nil
	})}
	resp, err := NewRequest(http.MethodGet, "http://example.com").execute(context.Background(), client)
	if err != nil {
		t.Fatal(err)
	}
	if string(resp.Content) != "ok" {
		t.Fatalf("content %q", resp.Content)
	}
	if !body.closed {
		t.Fatal("response body was not closed")
	}
}

func TestCopyDoesNotShareParamsOrHeaders(t *testing.T) {
	req := NewRequest(http.MethodGet, "http://example.com").
		WithParam("a", "1").
		WithHeader("Accept", "application/json").
		WithBody(`{"a":1}`).
		WithFormPair("a", "1").
		WithAuth(Auth{Type: AuthBearer, Token: "secret"})
	copied := req.Copy()
	copied.UpdateParam(0, "b", "2")
	copied.UpdateHeader(0, "Accept", "text/plain")
	copied.Body = "changed"
	copied.Auth.Token = "other"
	copied.Form[0].Value = "9"
	copied.SetBodyType(BodyText)
	if req.Params[0].Key != "a" || req.Params[0].Value != "1" {
		t.Fatalf("params changed: %+v", req.Params)
	}
	if req.Headers[0].Value != "application/json" {
		t.Fatalf("headers changed: %+v", req.Headers)
	}
	if req.Body != `{"a":1}` {
		t.Fatalf("body changed: %s", req.Body)
	}
	if req.Auth.Token != "secret" {
		t.Fatalf("auth changed: %+v", req.Auth)
	}
	if req.Form[0].Value != "1" || req.EffectiveBodyType() != BodyJSON {
		t.Fatalf("form %+v type %s", req.Form, req.BodyType)
	}
	if req.URL != "http://example.com" {
		t.Fatalf("url changed: %s", req.URL)
	}
}
