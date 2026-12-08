package internal

import "testing"

func TestStatusTextUsesNetHTTPAndOverlay(t *testing.T) {
	cases := []struct {
		code int
		text string
	}{
		{200, "OK"},
		{414, "Request URI Too Long"},
		{421, "Misdirected Request"},
		{499, "Client Closed Request"},
		{306, "Unknown Code"},
		{999, "Unknown Code"},
	}
	for _, tc := range cases {
		if got := StatusText(tc.code); got != tc.text {
			t.Fatalf("code %d: got %q want %q", tc.code, got, tc.text)
		}
	}
}
