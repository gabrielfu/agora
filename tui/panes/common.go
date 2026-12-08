package panes

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/gabrielfu/refire/tui/styles"
)

type simpleItem struct {
	value string
}

func (i simpleItem) Title() string       { return i.value }
func (i simpleItem) Description() string { return i.value }
func (i simpleItem) FilterValue() string { return i.value }

var (
	simpleItemStyle         = lipgloss.NewStyle().PaddingLeft(2)
	selectedSimpleItemStyle = lipgloss.NewStyle().
				PaddingLeft(2).
				Foreground(lipgloss.Color("#FFFFFF")).
				Background(lipgloss.Color(styles.SelectedBackgroundColor))
)

type simpleItemDelegate struct {
	Width         int
	SelectedStyle lipgloss.Style
}

func (d simpleItemDelegate) Height() int                             { return 1 }
func (d simpleItemDelegate) Spacing() int                            { return 0 }
func (d simpleItemDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }
func (d simpleItemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	i, ok := listItem.(simpleItem)
	if !ok {
		return
	}
	fn := simpleItemStyle.Render
	if index == m.Index() {
		fn = func(s ...string) string {
			str := strings.Join(s, " ")
			// pad the item to the right
			if len(str) < d.Width {
				str = str + strings.Repeat(" ", d.Width-len(str))
			}
			return d.SelectedStyle.Render(str)
		}
	}
	fmt.Fprint(w, fn(i.value))
}

var (
	tableSelectedStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FFFFFF")).
				Background(lipgloss.Color(styles.SelectedBackgroundColor))
	tableBlurSelectedStyle = lipgloss.NewStyle()
)

func keyColumnStyle(_, col int, _ string) lipgloss.Style {
	if col == 0 {
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color(styles.KeyColor)).
			Bold(true)
	}
	return lipgloss.NewStyle()
}

func tableStyles() tableStyleSet {
	return tableStyleSet{
		Selected: tableSelectedStyle,
		Cell:     lipgloss.NewStyle(),
	}
}

func tableBlurStyles() tableStyleSet {
	return tableStyleSet{
		Selected: tableBlurSelectedStyle,
		Cell:     lipgloss.NewStyle(),
	}
}

func makeKeyValueColumns(width int) []column {
	keyWidth := int(float64(width) * 0.4)
	return []column{
		{Title: "Key", Width: keyWidth},
		{Title: "Value", Width: width - keyWidth},
	}
}

func getKeyValueFromTableCursor(table *selectableTable) (
	cursor int, key string, value string, err error,
) {
	cursor = table.Cursor()
	rows := table.Rows()
	if cursor < 0 || cursor >= len(rows) {
		err = errors.New("cursor out of bounds")
		return
	}
	row := rows[cursor]
	if len(row) != 2 {
		err = errors.New("invalid row")
		return
	}
	key = row[0]
	value = row[1]
	return
}

// visibleTableRow maps a line in the rendered table body to a row index.
// line 0 is the first data row on screen.
func visibleTableRow(t selectableTable, line int) int {
	return t.visibleRow(line)
}

// tabIndex returns the tab under a content x, or -1 when x is on a separator
// or past the labels. Labels are joined with " - ".
func tabIndex(labels []string, x int) int {
	if x < 0 {
		return -1
	}
	pos := 0
	for i, label := range labels {
		width := lipgloss.Width(label)
		if x < pos+width {
			return i
		}
		pos += width
		if i == len(labels)-1 {
			break
		}
		const separator = 3
		if x < pos+separator {
			return -1
		}
		pos += separator
	}
	return -1
}

func tableFooter(table *selectableTable) string {
	cursor := table.Cursor() + 1
	total := len(table.Rows())
	cursorString := " -"
	if cursor <= total {
		cursorString = strconv.Itoa(cursor)
	}
	return cursorString + " / " + strconv.Itoa(total)
}
