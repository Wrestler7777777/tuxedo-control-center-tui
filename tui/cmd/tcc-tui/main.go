package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/tuxedocomputers/tuxedo-control-center/tui/internal/dbus"
	"github.com/tuxedocomputers/tuxedo-control-center/tui/internal/tui"
)

func main() {
	client, err := dbus.Connect()
	if err != nil {
		// Not a fatal error: the TUI shows a banner and retries on each tick.
		fmt.Fprintf(os.Stderr, "tcc-tui: dbus connect: %v\n", err)
		client = nil
	}
	if client == nil {
		client = &dbus.Client{}
	}

	model := tui.NewModel(client)

	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "tcc-tui: %v\n", err)
		os.Exit(1)
	}
}
