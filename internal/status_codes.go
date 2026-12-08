package internal

import "net/http"

// extraStatusText holds phrases net/http does not know.
// Standard codes come from http.StatusText.
var extraStatusText = map[int]string{
	420: "Enhance Your Calm",
	444: "No Response",
	449: "Retry With",
	450: "Blocked by Windows Parental Controls",
	499: "Client Closed Request",
	509: "Bandwidth Limit Exceeded",
	598: "Network read timeout error",
	599: "Network connect timeout error",
}

// StatusText returns the text for a given status code.
func StatusText(code int) string {
	if text := http.StatusText(code); text != "" {
		return text
	}
	if text, ok := extraStatusText[code]; ok {
		return text
	}
	return "Unknown Code"
}
