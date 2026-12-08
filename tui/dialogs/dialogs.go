package dialogs

import (
	tea "charm.land/bubbletea/v2"
)

type Dialog interface {
	SetWidth(int)
	SetHeight(int)
	Update(tea.Msg) (any, tea.Cmd)
	View() string
}
