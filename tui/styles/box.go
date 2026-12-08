package styles

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// SizedBorder returns a style whose text box is contentW by contentH.
// Lip Gloss v2 treats Width and Height as the outer size, including the
// border. Callers still pass the content size they used with v1, and the
// border thickness is added back so the rendered box stays the same size.
// Padding applied by the caller sits inside that content box.
func SizedBorder(border lipgloss.Border, color string, contentW, contentH int, withHeight bool) lipgloss.Style {
	s := lipgloss.NewStyle().BorderStyle(border)
	if color != "" {
		s = s.BorderForeground(lipgloss.Color(color))
	}
	width := contentW + s.GetHorizontalBorderSize()
	if width < 0 {
		width = 0
	}
	s = s.Width(width)
	if !withHeight {
		return s
	}
	height := contentH + s.GetVerticalBorderSize()
	if height < 0 {
		height = 0
	}
	return s.Height(height)
}

// RenderIn draws content in a sized border and keeps it inside that box.
// Lip Gloss v2 wraps to the width, and it leaves lines that run past the
// height in place. The extra lines would push the next pane down.
func RenderIn(style lipgloss.Style, content string) string {
	wrapAt := style.GetWidth() - style.GetHorizontalFrameSize()
	if wrapAt > 0 {
		content = lipgloss.NewStyle().Width(wrapAt).Render(content)
	}
	limit := style.GetHeight() - style.GetVerticalFrameSize()
	if limit > 0 {
		lines := strings.Split(content, "\n")
		if len(lines) > limit {
			lines = lines[:limit]
		}
		content = strings.Join(lines, "\n")
	}
	return style.Render(content)
}
