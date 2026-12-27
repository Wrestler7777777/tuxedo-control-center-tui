package tui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/tuxedocomputers/tuxedo-control-center/tui/internal/dbus"
	"github.com/tuxedocomputers/tuxedo-control-center/tui/internal/models"
)

// Msg types.
type fastTickMsg struct{}
type slowTickMsg struct{}
type fastRefreshMsg struct{ s *Snapshot }
type slowRefreshMsg struct{ s *Snapshot }
type writeResultMsg struct {
	status string
	ok     bool
}
type profilesPersistResultMsg struct {
	status         string
	ok             bool
	profileList    []models.Profile
	profileListSet bool
}
type modeSignalMsg struct{ pending bool }
type consumeResultMsg struct{ pending bool }
type clearPendingMsg struct{}
type reconnectTickMsg struct{}
type reconnectResultMsg struct {
	c   *dbus.Client
	err error
}

var screens = []string{
	"Dashboard",
	"Profiles",
	"Fans & Sensors",
	"GPU & Power",
	"Displays",
	"Settings & Charging",
	"Keyboard & Lightbar",
}

// Screen indices mirror the order of the screens slice above.
const (
	dashboardScreen = iota // Dashboard
	profilesScreen         // Profiles
	fansScreen             // Fans & Sensors
	gpuScreen              // GPU & Power
	displaysScreen         // Displays
	settingsScreen         // Settings & Charging
	keyboardScreen         // Keyboard & Lightbar
)

const (
	initialReconnectBackoff = time.Second
	maxReconnectBackoff     = 30 * time.Second
)

// Model is the root Bubble Tea model.
type Model struct {
	client   *dbus.Client
	snapshot *Snapshot
	screen   int
	width    int
	height   int

	// Selection cursor over the combined custom+default profile list (Profiles
	// screen).
	profileIndex int
	// Edit mode for the Keyboard & Lightbar screen: navigate zones, adjust
	// brightness/color channels, commit with Enter, cancel with Esc.
	editing      bool
	editLightbar bool
	editZone     int
	// editField: value adjusted with ←/→ (0=brightness, 1=red, 2=green, 3=blue).
	// Tab cycles among the available fields.
	editField     int
	editKbScratch []models.KeyboardState
	editLbScratch *models.LightbarState

	// Profiles-screen popups: add (a) and edit (e). popupEdit is a deep copy
	// of the selected custom profile so field adjustments never mutate the
	// snapshot.
	popup      popupKind
	popupName  string
	popupEdit  models.Profile
	popupField int
	popupErr   string
	// Last write feedback, rendered under the footer.
	status    string
	statusErr bool
	// Pending reapply banner: set when the daemon reports a pending mode
	// re-apply; auto-clears after a short timeout.
	pendingReapply bool
	// Channel for the daemon's ModeReapplyPendingChanged signal.
	signalCh chan *dbus.Signal
	// Reconnect backoff state: while not healthy we stop issuing fast/slow
	// refreshes and retry the connection instead, with exponential backoff.
	reconnecting bool
	backoff      time.Duration
}

func NewModel(c *dbus.Client) *Model {
	return &Model{
		client:   c,
		snapshot: &Snapshot{},
		screen:   0,
	}
}

// allProfiles returns the daemon's canonical profile list (system + custom +
// default; GetProfilesJSON = defaultProfiles.concat(customProfiles)). Falls
// back to custom+default when the combined list is empty.
func allProfiles(s *Snapshot) []models.Profile {
	if len(s.Profiles) > 0 {
		return s.Profiles
	}
	all := make([]models.Profile, 0, len(s.CustomProfiles)+len(s.DefaultProfiles))
	all = append(all, s.CustomProfiles...)
	all = append(all, s.DefaultProfiles...)
	return all
}

// clampProfileIndex keeps the selection cursor within the current list.
func (m *Model) clampProfileIndex() {
	all := allProfiles(m.snapshot)
	if len(all) == 0 {
		m.profileIndex = 0
		return
	}
	if m.profileIndex < 0 {
		m.profileIndex = 0
	}
	if m.profileIndex >= len(all) {
		m.profileIndex = len(all) - 1
	}
}

func (m *Model) Init() tea.Cmd {
	cmds := []tea.Cmd{fastRefresh(m.client, m.snapshot), fastTick(), slowTick(), consumeReapplyPending(m.client)}
	cmds = append(cmds, ensureSensorDataEnabled(m))
	if err := m.setupSignalChannel(); err == nil {
		cmds = append(cmds, signalCmd(m.signalCh))
	}
	return tea.Batch(cmds...)
}

func (m *Model) setupSignalChannel() error {
	ch := make(chan *dbus.Signal, 1)
	if err := m.client.SubscribeModeReapplyPending(ch); err != nil {
		return err
	}
	m.signalCh = ch
	return nil
}

func reconnectTick(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(time.Time) tea.Msg {
		return reconnectTickMsg{}
	})
}

func tryReconnect() tea.Cmd {
	return func() tea.Msg {
		c, err := dbus.Connect()
		return reconnectResultMsg{c, err}
	}
}

// consumeReapplyPending asks the daemon to read and clear its pending
// mode-reapply flag. It is idempotent and side-effecting only on that flag.
func consumeReapplyPending(c *dbus.Client) tea.Cmd {
	return func() tea.Msg {
		if c == nil {
			return consumeResultMsg{}
		}
		pending, err := c.ConsumeModeReapplyPending()
		if err != nil {
			return consumeResultMsg{}
		}
		return consumeResultMsg{pending}
	}
}

func clearPending() tea.Cmd {
	return tea.Tick(5*time.Second, func(time.Time) tea.Msg {
		return clearPendingMsg{}
	})
}

func fastTick() tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg {
		return fastTickMsg{}
	})
}

func slowTick() tea.Cmd {
	return tea.Tick(5*time.Second, func(time.Time) tea.Msg {
		return slowTickMsg{}
	})
}

func fastRefresh(c *dbus.Client, s *Snapshot) tea.Cmd {
	return func() tea.Msg {
		_ = Refresh(c, s, false)
		return fastRefreshMsg{s}
	}
}

func slowRefresh(c *dbus.Client, s *Snapshot) tea.Cmd {
	return func() tea.Msg {
		_ = Refresh(c, s, true)
		return slowRefreshMsg{s}
	}
}

func (m *Model) onReconnectSuccess(newC *dbus.Client) tea.Cmd {
	old := m.client
	m.client = newC
	if old != nil && old != newC {
		_ = old.Close()
	}
	// Release any signalCmd goroutine blocked on the old channel before
	// setupSignalChannel reassigns m.signalCh.
	if m.signalCh != nil {
		close(m.signalCh)
		m.signalCh = nil
	}
	m.reconnecting = false
	m.backoff = initialReconnectBackoff
	cmds := []tea.Cmd{fastRefresh(m.client, m.snapshot)}
	if err := m.setupSignalChannel(); err == nil {
		cmds = append(cmds, signalCmd(m.signalCh))
	}
	return tea.Batch(cmds...)
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	m.snapshot.mu.Lock()
	defer m.snapshot.mu.Unlock()
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case fastTickMsg:
		if !m.snapshot.Healthy {
			// Skip refresh while the daemon is unreachable; the reconnect
			// timer owns retries.
			return m, fastTick()
		}
		return m, tea.Batch(fastRefresh(m.client, m.snapshot), fastTick())
	case slowTickMsg:
		if !m.snapshot.Healthy {
			return m, slowTick()
		}
		return m, tea.Batch(slowRefresh(m.client, m.snapshot), slowTick())
	case fastRefreshMsg:
		m.snapshot = msg.s
		m.clampProfileIndex()
		if !m.snapshot.Healthy && !m.reconnecting {
			m.reconnecting = true
			m.backoff = initialReconnectBackoff
			return m, reconnectTick(m.backoff)
		}
		return m, nil
	case slowRefreshMsg:
		m.snapshot = msg.s
		m.clampProfileIndex()
		if !m.snapshot.Healthy && !m.reconnecting {
			m.reconnecting = true
			m.backoff = initialReconnectBackoff
			return m, reconnectTick(m.backoff)
		}
		return m, nil
	case reconnectTickMsg:
		return m, tryReconnect()
	case reconnectResultMsg:
		if msg.err != nil {
			m.backoff = min(m.backoff*2, maxReconnectBackoff)
			return m, reconnectTick(m.backoff)
		}
		return m, m.onReconnectSuccess(msg.c)
	case writeResultMsg:
		m.status = msg.status
		m.statusErr = !msg.ok
		return m, nil
	case profilesPersistResultMsg:
		m.status = msg.status
		m.statusErr = !msg.ok
		if msg.ok && msg.profileListSet {
			// The next slow refresh restores the canonical combined list. Until
			// then, use the custom+default fallback so the edit is visible.
			m.snapshot.CustomProfiles = msg.profileList
			m.snapshot.Profiles = nil
			m.clampProfileIndex()
			return m, slowRefresh(m.client, m.snapshot)
		}
		return m, nil
	case modeSignalMsg:
		// A mode-reapply signal requires the slow profile/mode refresh, not just
		// the fast fan/status refresh. Always re-arm the subscription.
		m.pendingReapply = msg.pending
		cmds := []tea.Cmd{
			slowRefresh(m.client, m.snapshot),
			consumeReapplyPending(m.client),
			signalCmd(m.signalCh),
		}
		if msg.pending {
			cmds = append(cmds, clearPending())
		}
		return m, tea.Batch(cmds...)
	case consumeResultMsg:
		m.pendingReapply = msg.pending
		if msg.pending {
			return m, clearPending()
		}
		return m, nil
	case clearPendingMsg:
		m.pendingReapply = false
		return m, nil
	case tea.KeyMsg:
		if msg.String() == "q" || msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		if m.popup != popupNone {
			return handlePopupKey(m, msg)
		}
		if m.editing {
			return handleEditKey(m, msg)
		}
		if cmd, ok := handleWriteKey(m, msg.String()); ok {
			return m, cmd
		}
		switch msg.String() {
		case "left", "h":
			m.screen = (m.screen - 1 + len(screens)) % len(screens)
			return m, nil
		case "right", "l":
			m.screen = (m.screen + 1) % len(screens)
			return m, nil
		case "tab":
			m.screen = (m.screen + 1) % len(screens)
			return m, nil
		}
		if len(msg.String()) == 1 {
			if n := msg.String()[0] - '0'; n >= 1 && n <= 7 {
				m.screen = int(n - 1)
				return m, nil
			}
		}
	}
	return m, nil
}

func (m *Model) View() string {
	return render(m)
}
