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
		sig, ok := <-ch
		if !ok {
			return nil
		}
		if sig == nil || len(sig.Body) != 1 {
			return modeSignalMsg{pending: true}
		}
		pending, ok := sig.Body[0].(bool)
		if !ok {
			return modeSignalMsg{pending: true}
		}
		return modeSignalMsg{pending: pending}
	}
}
