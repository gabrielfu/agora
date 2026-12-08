package tui

import (
	"context"
	"path/filepath"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/gabrielfu/agora/internal"
	"github.com/gabrielfu/agora/tui/dialogs"
	"github.com/gabrielfu/agora/tui/messages"
	"github.com/gabrielfu/agora/tui/panes"
	"github.com/gabrielfu/agora/tui/states"
	"github.com/gabrielfu/agora/tui/styles"
	"github.com/gabrielfu/agora/tui/views"
)

// RootModel implements tea.Model.
type RootModel struct {
	collectionStore *internal.CollectionStore
	requestStore    *internal.RequestFileStore

	collectionListPane panes.CollectionListPaneModel
	collectionPane     panes.CollectionPaneModel
	urlPane            panes.UrlPaneModel
	requestPane        panes.RequestPaneModel
	responsePane       panes.ResponsePaneModel
	navigation         NagivationModel

	focus views.View
	rctx  *states.RequestContext
	dctx  *states.DialogContext

	width               int
	height              int
	collectionPaneWidth float32
	enoughSpace         bool

	execGen    uint64
	execCancel context.CancelFunc
	status     string
}

type requestResultMsg struct {
	id       string
	gen      uint64
	resp     *internal.Response
	err      error
	duration time.Duration
}

type Options func(*RootModel)

func WithCollectionPaneWidth(width float32) Options {
	return func(m *RootModel) {
		m.collectionPaneWidth = width
	}
}

func NewRootModel(
	collectionStore *internal.CollectionStore,
	requestStore *internal.RequestFileStore,
	opts ...Options,
) *RootModel {
	rctx := states.NewRequestContext()
	dctx := states.NewDialogContext()
	m := &RootModel{
		collectionStore:    collectionStore,
		requestStore:       requestStore,
		collectionListPane: panes.NewCollectionListPaneModel(dctx),
		collectionPane:     panes.NewCollectionPaneModel(rctx, dctx, collectionStore.CurrentCollection()),
		urlPane:            panes.NewUrlPaneModel(rctx, dctx),
		requestPane:        panes.NewRequestPaneModel(rctx, dctx),
		responsePane:       panes.NewResponsePaneModel(rctx),
		navigation:         NagivationModel{},
		focus:              views.CollectionPaneView,
		rctx:               rctx,
		dctx:               dctx,
		enoughSpace:        true,
	}
	for _, opt := range opts {
		opt(m)
	}
	return m
}

func (m *RootModel) Init() tea.Cmd {
	if err := m.reloadLists(); err != nil {
		m.status = err.Error()
	}
	return tea.Batch(
		textinput.Blink,
		messages.SetFocusCmd(views.CollectionPaneView),
	)
}

func (m *RootModel) selectedID() string {
	if m.rctx.Empty() {
		return ""
	}
	return m.rctx.Request().ID
}

func (m *RootModel) cancelExec() {
	m.execGen++
	if m.execCancel != nil {
		m.execCancel()
		m.execCancel = nil
	}
}

func (m *RootModel) beginExec() tea.Cmd {
	if m.rctx.Empty() {
		return nil
	}
	m.cancelExec()
	ctx, cancel := context.WithCancel(context.Background())
	m.execCancel = cancel
	gen := m.execGen
	req := m.rctx.Request().Copy()
	return func() tea.Msg {
		start := time.Now()
		resp, err := req.Execute(ctx)
		return requestResultMsg{
			id:       req.ID,
			gen:      gen,
			resp:     resp,
			err:      err,
			duration: time.Since(start),
		}
	}
}

func (m *RootModel) noteSelection(prev string) {
	if m.selectedID() == prev {
		return
	}
	m.cancelExec()
	m.requestPane.Refresh()
}

func (m *RootModel) reloadLists() error {
	collections, err := m.collectionStore.ListCollections()
	if err != nil {
		return err
	}
	reqs, err := m.requestStore.ListRequests()
	if err != nil {
		return err
	}
	m.collectionListPane.SetCollections(collections)
	m.collectionPane.SetRequests(reqs)
	m.requestPane.Refresh()
	return nil
}

func (m *RootModel) useCollection(name string) error {
	if !m.collectionStore.CollectionExists(name) {
		if err := m.collectionStore.CreateCollection(name); err != nil {
			return err
		}
	}
	dir := filepath.Join(m.collectionStore.CollectionDir(name), "requests")
	requestStore, err := internal.NewRequestFileStore(dir)
	if err != nil {
		return err
	}
	m.collectionStore.SetCurrentCollection(name)
	m.requestStore = requestStore
	m.collectionPane.SetCollection(name)
	m.cancelExec()
	m.rctx.Clear()
	return m.reloadLists()
}

func (m *RootModel) fail(err error) (tea.Model, tea.Cmd) {
	m.status = err.Error()
	return m, nil
}

func (m *RootModel) afterWrite(err error) (tea.Model, tea.Cmd) {
	if err != nil {
		return m.fail(err)
	}
	m.status = ""
	if err := m.reloadLists(); err != nil {
		return m.fail(err)
	}
	return m.finish()
}

func (m *RootModel) setFocus(v views.View) {
	m.focus = v
	m.collectionPane.SetBorderColor(styles.DefaultBorderColor)
	m.collectionListPane.SetBorderColor(styles.DefaultBorderColor)
	m.urlPane.SetBorderColor(styles.DefaultBorderColor)
	m.requestPane.SetBorderColor(styles.DefaultBorderColor)
	m.responsePane.SetBorderColor(styles.DefaultBorderColor)
	m.requestPane.Blur()
	m.responsePane.Blur()
	m.collectionPane.Blur()
	m.collectionListPane.Blur()

	switch v {
	case views.CollectionPaneView:
		m.collectionPane.SetBorderColor(styles.FocusBorderColor)
		m.collectionPane.Focus()
	case views.CollectionListPaneView:
		m.collectionListPane.SetBorderColor(styles.FocusBorderColor)
		m.collectionListPane.Focus()
	case views.UrlPaneView:
		m.urlPane.SetBorderColor(styles.FocusBorderColor)
	case views.RequestPaneView:
		m.requestPane.SetBorderColor(styles.FocusBorderColor)
		m.requestPane.Focus()
	case views.ResponsePaneView:
		m.responsePane.SetBorderColor(styles.FocusBorderColor)
		m.responsePane.Focus()
	}
	m.navigation.SetFocus(v)
}

func (m *RootModel) updatePanes(msg tea.Msg) tea.Cmd {
	return tea.Batch(
		m.collectionListPane.Update(msg),
		m.collectionPane.Update(msg),
		m.urlPane.Update(msg),
		m.requestPane.Update(msg),
		m.responsePane.Update(msg),
	)
}

func (m *RootModel) updateDialogFocus() {
	if m.dctx.Empty() {
		return
	}
	switch m.dctx.Dialog().(type) {
	case *dialogs.SelectMethodDialog:
		m.setFocus(views.SelectMethodDialogView)
	case *dialogs.TextInputDialog, *dialogs.DoubleTextInputDialog:
		m.setFocus(views.TextInputDialogView)
	case *dialogs.TextAreaDialog:
		m.setFocus(views.TextAreaDialogView)
	}
}

func (m *RootModel) forwardDialog(msg tea.Msg) (tea.Model, tea.Cmd) {
	dialog, cmd := m.dctx.Dialog().Update(msg)
	next, ok := dialog.(dialogs.Dialog)
	if !ok || next == nil {
		m.dctx.Clear()
		m.setFocus(views.CollectionPaneView)
		return m, cmd
	}
	m.dctx.SetDialog(next)
	return m, cmd
}

func (m *RootModel) handlePaneNumber(msg tea.KeyMsg) bool {
	if !views.IsPaneView(m.focus) {
		return false
	}
	switch msg.String() {
	case "1":
		m.setFocus(views.CollectionPaneView)
	case "2":
		m.setFocus(views.CollectionListPaneView)
	case "3":
		m.setFocus(views.UrlPaneView)
	case "4":
		m.setFocus(views.RequestPaneView)
	case "5":
		m.setFocus(views.ResponsePaneView)
	default:
		return false
	}
	return true
}

func (m *RootModel) updateFocusedPane(msg tea.Msg) tea.Cmd {
	prev := m.selectedID()
	dialogWasOpen := !m.dctx.Empty()
	var cmd tea.Cmd
	switch m.focus {
	case views.CollectionListPaneView:
		cmd = m.collectionListPane.Update(msg)
	case views.CollectionPaneView:
		cmd = m.collectionPane.Update(msg)
	case views.UrlPaneView:
		cmd = m.urlPane.Update(msg)
	case views.RequestPaneView:
		cmd = m.requestPane.Update(msg)
	case views.ResponsePaneView:
		cmd = m.responsePane.Update(msg)
	}
	if !dialogWasOpen && !m.dctx.Empty() {
		m.updateDialogFocus()
	}
	m.noteSelection(prev)
	return cmd
}

func (m *RootModel) finish(cmds ...tea.Cmd) (tea.Model, tea.Cmd) {
	m.responsePane.Refresh()
	return m, tea.Batch(cmds...)
}

func (m *RootModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case messages.SetFocusMsg:
		m.setFocus(msg.View)
		return m, nil
	case messages.ExitDialogMsg:
		m.dctx.Clear()
		m.setFocus(msg.Dest)
		return m, nil
	case messages.ExecuteRequestMsg:
		return m, m.beginExec()
	case requestResultMsg:
		if msg.gen != m.execGen {
			return m, nil
		}
		if m.execCancel != nil {
			m.execCancel()
			m.execCancel = nil
		}
		if m.rctx.Empty() || m.rctx.Request().ID != msg.id {
			return m, nil
		}
		m.rctx.SetResult(msg.resp, msg.err, msg.duration)
		return m.finish()
	case messages.UpdateRequestMsg:
		if m.rctx.Empty() {
			return m, nil
		}
		req := m.rctx.Request().Copy()
		msg.Func(&req)
		return m.afterWrite(m.requestStore.UpdateRequest(req))
	case messages.CreateRequestMsg:
		return m.afterWrite(m.requestStore.CreateRequest(msg.Req))
	case messages.DeleteRequestMsg:
		if err := m.requestStore.DeleteRequest(msg.ID); err != nil {
			return m.fail(err)
		}
		m.cancelExec()
		m.rctx.Clear()
		m.status = ""
		if err := m.reloadLists(); err != nil {
			return m.fail(err)
		}
		return m.finish()
	case messages.CopyRequestMsg:
		return m.afterWrite(m.requestStore.CreateRequest(msg.Req.CopyWithNewID()))
	case messages.SetCollectionMsg, messages.CreateCollectionMsg:
		name := collectionName(msg)
		if err := m.useCollection(name); err != nil {
			return m.fail(err)
		}
		m.status = ""
		return m.finish()
	case messages.UpdateCollectionMsg:
		if err := m.collectionStore.RenameCollection(msg.OldName, msg.NewName); err != nil {
			return m.fail(err)
		}
		if m.collectionStore.CurrentCollection() == msg.OldName {
			dir := filepath.Join(m.collectionStore.CollectionDir(msg.NewName), "requests")
			requestStore, err := internal.NewRequestFileStore(dir)
			if err != nil {
				return m.fail(err)
			}
			m.collectionStore.SetCurrentCollection(msg.NewName)
			m.requestStore = requestStore
			m.collectionPane.SetCollection(msg.NewName)
		}
		m.status = ""
		if err := m.reloadLists(); err != nil {
			return m.fail(err)
		}
		return m.finish()
	case messages.DeleteCollectionMsg:
		collections, err := m.collectionStore.ListCollections()
		if err != nil {
			return m.fail(err)
		}
		if len(collections) <= 1 {
			return m, nil
		}
		if err := m.collectionStore.DeleteCollection(msg.Collection); err != nil {
			return m.fail(err)
		}
		if m.collectionStore.CurrentCollection() == msg.Collection {
			next, err := m.collectionStore.GetFirstCollection()
			if err != nil {
				return m.fail(err)
			}
			if err := m.useCollection(next); err != nil {
				return m.fail(err)
			}
			m.status = ""
			return m.finish()
		}
		m.status = ""
		if err := m.reloadLists(); err != nil {
			return m.fail(err)
		}
		return m.finish()
	case tea.KeyMsg:
		if m.dctx.Empty() && (msg.String() == "ctrl+c" || msg.String() == "q") {
			m.cancelExec()
			return m, tea.Quit
		}
		if !m.enoughSpace {
			return m, nil
		}
		if !m.dctx.Empty() {
			return m.forwardDialog(msg)
		}
		if m.handlePaneNumber(msg) {
			return m, nil
		}
		return m.finish(m.updateFocusedPane(msg))
	case tea.WindowSizeMsg:
		m.width = msg.Width - 2
		m.height = msg.Height - 3
		m.enoughSpace = m.width >= 78 && m.height >= 12

		collectionPaneWidth := int(float32(m.width) * m.collectionPaneWidth)
		m.collectionPane.SetWidth(collectionPaneWidth)
		m.collectionPane.SetHeight(m.height - 8)

		m.collectionListPane.SetWidth(collectionPaneWidth)
		m.collectionListPane.SetHeight(6)

		urlPaneWidth := m.width - collectionPaneWidth - 2
		m.urlPane.SetWidth(urlPaneWidth)

		requestPaneHeight := (m.height - 5) / 2
		m.requestPane.SetWidth(urlPaneWidth)
		m.requestPane.SetHeight(requestPaneHeight)

		responsePaneHeight := m.height - 5 - requestPaneHeight
		m.responsePane.SetWidth(urlPaneWidth)
		m.responsePane.SetHeight(responsePaneHeight)
		m.responsePane.Invalidate()

		m.dctx.SetDialogWidth(m.width)
		m.dctx.SetDialogHeight(m.height)

		return m.finish(m.updatePanes(msg))
	default:
		// Cursor blink messages are unexported outside bubbles. Forward any
		// message we do not handle so an open dialog can blink.
		if m.dctx.Empty() {
			return m, nil
		}
		return m.forwardDialog(msg)
	}
}

func collectionName(msg tea.Msg) string {
	switch msg := msg.(type) {
	case messages.SetCollectionMsg:
		return msg.Collection
	case messages.CreateCollectionMsg:
		return msg.Collection
	default:
		return ""
	}
}

func (m RootModel) View() string {
	if !m.enoughSpace {
		return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Render(
			lipgloss.Place(
				m.width, m.height,
				lipgloss.Center, lipgloss.Center,
				"Not enough space to render panels",
			),
		)
	}
	var content string
	if !m.dctx.Empty() {
		content = lipgloss.Place(
			m.width+2, m.height+3,
			lipgloss.Center, lipgloss.Center,
			m.dctx.View(),
		)
	} else {
		content = lipgloss.JoinHorizontal(
			lipgloss.Top,
			lipgloss.JoinVertical(
				lipgloss.Left,
				m.collectionPane.View(),
				m.collectionListPane.View(),
			),
			lipgloss.JoinVertical(
				lipgloss.Left,
				m.urlPane.View(),
				lipgloss.JoinVertical(
					lipgloss.Left,
					m.requestPane.View(),
					m.responsePane.View(),
				),
			),
		)
	}
	return lipgloss.JoinVertical(
		lipgloss.Left,
		content,
		m.bottomLine(),
	)
}

func (m RootModel) bottomLine() string {
	if m.status == "" {
		return m.navigation.View()
	}
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color(styles.StatusErrorColor)).
		MaxWidth(max(m.width, 1)).
		Render(m.status)
}
