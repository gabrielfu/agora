package dialogs

import "github.com/charmbracelet/x/ansi"

// fieldWidth is the text-input width that fits in a dialog content box.
// The dialog pads one column on each side, and the input draws one extra
// column for the cursor at the end of the value.
func fieldWidth(contentWidth int, prompt string) int {
	inner := contentWidth - 2 - ansi.StringWidth(prompt) - 1
	if inner < 1 {
		return 1
	}
	return inner
}
