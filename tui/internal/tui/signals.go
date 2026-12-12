package tui

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/tuxedocomputers/tuxedo-control-center/tui/internal/dbus"
)

// signalCmd waits for the next ModeReapplyPendingChanged signal and returns a
// modeSignalMsg. It re-arms by being returned from Update each time. The
// channel is created once in NewModel/setupSignalChannel and outlives single
// subscriptions (the daemon emits at most one signal at a time).
func signalCmd(ch chan *dbus.Signal) tea.Cmd {
	if ch == nil {
		return nil
	}
	return func() tea.Msg {
		if _, ok := <-ch; !ok {
			return nil
		}
		return modeSignalMsg{}
	}
}
