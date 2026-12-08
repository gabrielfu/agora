package internal

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestAuthExecute(t *testing.T) {
	tests := []struct {
		name       string
		auth       Auth
		header     string
		queryKey   string
		wantHeader string
		wantQuery  string
		wantValues string
	}{
		{
			name:       "bearer replaces authorization",
			auth:       Auth{Type: AuthBearer, Token: "token"},
			header:     "Authorization",
			wantHeader: "Bearer token",
		},
		{
			name:       "basic encodes username and password",
			auth:       Auth{Type: AuthBasic, Username: "user", Password: "pass"},
			wantHeader: "Basic " + base64.StdEncoding.EncodeToString([]byte("user:pass")),
		},
		{
			name:       "empty basic is still sent",
			auth:       Auth{Type: AuthBasic},
			wantHeader: "Basic " + base64.StdEncoding.EncodeToString([]byte(":")),
		},
		{
			name: "empty bearer is still sent",
			auth: Auth{Type: AuthBearer},
			// net/http trims the trailing space while reading the request.
			// The value set on the header is "Bearer ".
			wantHeader: "Bearer",
		},
		{
			name:       "api key header replaces that name",
			auth:       Auth{Type: AuthAPIKey, Key: "X-API-Key", Value: "secret", In: AuthInHeader},
			header:     "X-API-Key",
			wantHeader: "secret",
		},
		{
			name:      "api key query replaces that key",
			auth:      Auth{Type: AuthAPIKey, Key: "a", Value: "secret", In: AuthInQuery},
			queryKey:  "a",
			wantQuery: "a=secret&b=2&token=keep",
		},
		{
			name:       "empty api key name adds nothing",
			auth:       Auth{Type: AuthAPIKey, Value: "secret", In: AuthInHeader},
			header:     "Authorization",
			wantHeader: "keep-me",
		},
		{
			name:       "none keeps a typed authorization header",
			header:     "Authorization",
			wantHeader: "keep-me",
		},
		{
			name:       "legacy string replaces authorization",
			auth:       Auth{Legacy: "Bearer token"},
			header:     "Authorization",
			wantHeader: "Bearer token",
		},
		{
			name:       "unknown kind sends nothing",
			auth:       Auth{Type: "oauth", Token: "token"},
			header:     "Authorization",
			wantHeader: "keep-me",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var gotHeader, gotQuery string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotQuery = r.URL.RawQuery
				if test.header != "" {
					gotHeader = r.Header.Get(test.header)
				} else {
					gotHeader = r.Header.Get("Authorization")
				}
				w.WriteHeader(http.StatusNoContent)
			}))
			defer server.Close()

			req := NewRequest(http.MethodGet, server.URL+"/items?a=1&token=keep").
				WithParam("b", "2").
				WithParam("a", "9").
				WithAuth(test.auth)
			if test.header != "" {
				req.WithHeader(test.header, "keep-me")
			}
			resp, err := req.Execute(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if resp.StatusCode != http.StatusNoContent {
				t.Fatalf("status %d", resp.StatusCode)
			}
			if test.wantQuery != "" && gotQuery != test.wantQuery {
				t.Fatalf("query %s", gotQuery)
			}
			if test.wantQuery == "" && gotQuery != "a=1&a=9&b=2&token=keep" {
				t.Fatalf("query changed: %s", gotQuery)
			}
			if gotHeader != test.wantHeader {
				t.Fatalf("header %q", gotHeader)
			}
			if req.URL != server.URL+"/items?a=1&token=keep" {
				t.Fatalf("url changed: %s", req.URL)
			}
			if len(req.Params) != 2 || req.Params[1].Value != "9" {
				t.Fatalf("params changed: %+v", req.Params)
			}
		})
	}
}

func TestAuthYAML(t *testing.T) {
	t.Run("legacy scalar round trip", func(t *testing.T) {
		text := "id: a\nname: n\nmethod: GET\nurl: http://example.com\nauth: \"Bearer token\"\n"
		var req Request
		if err := yaml.Unmarshal([]byte(text), &req); err != nil {
			t.Fatal(err)
		}
		if req.Auth.Legacy != "Bearer token" || req.Auth.Type != "" {
			t.Fatalf("%+v", req.Auth)
		}
		out, err := yaml.Marshal(req)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(out), "type:") {
			t.Fatalf("rewritten as a mapping:\n%s", out)
		}
		if !strings.Contains(string(out), "Bearer token") {
			t.Fatalf("scalar dropped:\n%s", out)
		}
		var again Request
		if err := yaml.Unmarshal(out, &again); err != nil {
			t.Fatal(err)
		}
		if again.Auth.Legacy != "Bearer token" {
			t.Fatalf("reloaded %+v", again.Auth)
		}
	})

	t.Run("structured round trip", func(t *testing.T) {
		req := NewRequest(http.MethodPost, "http://example.com").
			WithName("named").
			WithAuth(Auth{
				Type:     AuthAPIKey,
				Key:      "X-API-Key",
				Value:    "p@ss:word",
				In:       AuthInQuery,
				Username: "nope",
				Token:    "nope",
			})
		out, err := yaml.Marshal(req)
		if err != nil {
			t.Fatal(err)
		}
		saved := string(out)
		if !strings.Contains(saved, "type: apikey") || !strings.Contains(saved, "in: query") {
			t.Fatalf("mapping:\n%s", saved)
		}
		if strings.Contains(saved, "username:") || strings.Contains(saved, "token:") {
			t.Fatalf("other kind fields were written:\n%s", saved)
		}
		var again Request
		if err := yaml.Unmarshal(out, &again); err != nil {
			t.Fatal(err)
		}
		if again.Auth.Type != AuthAPIKey || again.Auth.Key != "X-API-Key" || again.Auth.Value != "p@ss:word" || again.Auth.In != AuthInQuery {
			t.Fatalf("reloaded %+v", again.Auth)
		}
		if again.Auth.Legacy != "" {
			t.Fatalf("legacy %+v", again.Auth)
		}
	})

	t.Run("empty auth is omitted", func(t *testing.T) {
		out, err := yaml.Marshal(NewRequest(http.MethodGet, "http://example.com"))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(out), "auth:") {
			t.Fatalf("empty auth was written:\n%s", out)
		}
	})

	t.Run("a list is rejected", func(t *testing.T) {
		text := "id: a\nmethod: GET\nurl: http://example.com\nauth:\n  - nope\n"
		var req Request
		if err := yaml.Unmarshal([]byte(text), &req); err == nil {
			t.Fatal("expected an auth shape error")
		}
	})
}

func TestSetKindDropsTheOtherKind(t *testing.T) {
	auth := Auth{Type: AuthBearer, Token: "token"}
	auth.SetKind(AuthBearer)
	if auth.Token != "token" {
		t.Fatalf("same kind cleared the token: %+v", auth)
	}
	auth.SetKind(AuthAPIKey)
	if auth.Type != AuthAPIKey || auth.Token != "" || auth.In != AuthInHeader {
		t.Fatalf("%+v", auth)
	}
	auth.Key = "K"
	auth.Value = "V"
	auth.In = AuthInQuery
	auth.SetKind(AuthNone)
	if auth != (Auth{}) {
		t.Fatalf("none left %+v", auth)
	}
	auth = Auth{Legacy: "Bearer token"}
	auth.SetKind(AuthBasic)
	if auth.Legacy != "" || auth.Type != AuthBasic {
		t.Fatalf("legacy stayed: %+v", auth)
	}
}

func TestEmptyBearerKeepsThePrefix(t *testing.T) {
	header := make(http.Header)
	Auth{Type: AuthBearer}.apply(header, url.Values{})
	got := header["Authorization"]
	if len(got) != 1 || got[0] != "Bearer " {
		t.Fatalf("%q", got)
	}
}
