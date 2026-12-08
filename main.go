package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/gabrielfu/refire/internal"
	"github.com/gabrielfu/refire/tui"
)

func Run() error {
	// Collections are stored under $REFIRE_HOME (default $HOME/.refire), one
	// subdirectory per workspace. A directory argument selects which
	// workspace to open. Refire does not write into that directory.
	project := ""
	if len(os.Args) > 1 {
		project = os.Args[1]
	}
	collectionStore, err := internal.OpenWorkspace(project)
	if err != nil {
		return fmt.Errorf("error initializing collection store: %v", err)
	}

	collectionRequestDir := collectionStore.CurrentCollectionRequestDir()
	requestStore, err := internal.NewRequestFileStore(collectionRequestDir)
	if err != nil {
		return fmt.Errorf("error initializing request store: %v", err)
	}
	historyStore, err := internal.NewHistoryFileStore(collectionStore.CurrentCollectionHistoryDir())
	if err != nil {
		return fmt.Errorf("error initializing history store: %v", err)
	}
	model := tui.NewRootModel(collectionStore, requestStore, historyStore, tui.WithCollectionPaneWidth(0.33))
	program := tea.NewProgram(model)
	_, err = program.Run()
	return err
}

func main() {
	if err := Run(); err != nil {
		fmt.Printf("%v\n", err)
		os.Exit(1)
	}
}
