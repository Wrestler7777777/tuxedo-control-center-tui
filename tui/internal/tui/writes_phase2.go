package tui

import (
	"encoding/json"
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/tuxedocomputers/tuxedo-control-center/tui/internal/models"
)

// writesAvailable always reports writes as available.
func writesAvailable() bool { return true }

// ensureSensorDataEnabled returns a one-shot cmd that enables sensor data
// collection if the daemon currently reports it off (it is always on).
func ensureSensorDataEnabled(m *Model) tea.Cmd {
	return func() tea.Msg {
		v, err := m.client.GetBool("GetSensorDataCollectionStatus")
		if err != nil {
			return nil
		}
		if v {
			return nil
		}
		if err := m.client.CallOutNoOut("SetSensorDataCollectionStatus", true); err != nil {
			return writeResultMsg{status: fmt.Sprintf("Sensor data collection: failed (%v)", err), ok: false}
		}
		return writeResultMsg{status: "Sensor data collection: enabled", ok: true}
	}
}

// perScreenHints returns the footer hint line for the current screen.
func perScreenHints(screen int) string {
	switch screen {
	case 1:
		return "j/k or ↑/↓ move   Enter apply"
	case 2:
		return ""
	case 3:
		return "d  toggle dGPU D0 metrics"
	case 5:
		return "p charging profile   P charging priority   [/] charge start   </> charge end   c charge type   f Fn Lock"
	case 6:
		return "e  edit keyboard/lightbar states"
	}
	return ""
}

// writeCmd builds a tea.Cmd that runs fn (performing the D-Bus write) and
// returns a writeResultMsg describing the outcome.
func writeCmd(m *Model, what string, fn func() (bool, error)) tea.Cmd {
	return func() tea.Msg {
		ok, err := fn()
		if err != nil {
			return writeResultMsg{status: fmt.Sprintf("%s: failed (%v)", what, err), ok: false}
		}
		if !ok {
			return writeResultMsg{status: fmt.Sprintf("%s: rejected by daemon", what), ok: false}
		}
		return writeResultMsg{status: fmt.Sprintf("%s: OK", what), ok: true}
	}
}

// writeCmdNoOut is writeCmd for void write methods (no out-arg).
func writeCmdNoOut(m *Model, what string, fn func() error) tea.Cmd {
	return func() tea.Msg {
		err := fn()
		if err != nil {
			return writeResultMsg{status: fmt.Sprintf("%s: failed (%v)", what, err), ok: false}
		}
		return writeResultMsg{status: fmt.Sprintf("%s: OK", what), ok: true}
	}
}

func handleWriteKey(m *Model, key string) (tea.Cmd, bool) {
	switch m.screen {
	case 1:
		all := allProfiles(m.snapshot)
		if key == "j" || key == "down" {
			if len(all) > 0 {
				m.profileIndex = (m.profileIndex + 1) % len(all)
			}
			return nil, true
		}
		if key == "k" || key == "up" {
			if len(all) > 0 {
				m.profileIndex = (m.profileIndex - 1 + len(all)) % len(all)
			}
			return nil, true
		}
		if key == "enter" {
			return applyProfileCmd(m), true
		}
	case 3:
		if key == "d" {
			cur := m.snapshot.DGpuD0Metrics
			return writeCmdNoOut(m, "dGPU D0 metrics", func() error {
				return m.client.CallOutNoOut("SetDGpuD0Metrics", !cur)
			}), true
		}
	case 5:
		if key == "p" {
			return cycleChargingCmd(m, true), true
		}
		if key == "P" {
			return cycleChargingCmd(m, false), true
		}
		if key == "[" || key == "]" {
			return cycleChargeThresholdCmd(m, key == "]", true), true
		}
		if key == "<" || key == ">" {
			return cycleChargeThresholdCmd(m, key == ">", false), true
		}
		if key == "c" {
			return cycleChargeTypeCmd(m), true
		}
		if key == "f" && m.snapshot.FnLockSupported {
			cur := m.snapshot.FnLockStatus
			return writeCmdNoOut(m, "Fn Lock", func() error {
				return m.client.CallOutNoOut("SetFnLockStatus", !cur)
			}), true
		}
	case 6:
		if key == "e" {
			startEditMode(m)
			return nil, true
		}
	}
	return nil, false
}

func applyProfileCmd(m *Model) tea.Cmd {
	all := allProfiles(m.snapshot)
	if len(all) == 0 {
		return func() tea.Msg {
			return writeResultMsg{status: "No profiles available", ok: false}
		}
	}
	m.clampProfileIndex()
	next := all[m.profileIndex]
	return func() tea.Msg {
		var ok bool
		var err error
		if next.ID != "" {
			ok, err = m.client.CallOutBool("SetTempProfileById", next.ID)
		} else {
			ok, err = m.client.CallOutBool("SetTempProfile", next.Name)
		}
		w := fmt.Sprintf("Temp profile '%s'", next.Name)
		if err != nil {
			return writeResultMsg{status: fmt.Sprintf("%s: failed (%v)", w, err), ok: false}
		}
		if !ok {
			return writeResultMsg{status: fmt.Sprintf("%s: rejected by daemon", w), ok: false}
		}
		return writeResultMsg{status: fmt.Sprintf("%s: OK", w), ok: true}
	}
}

func cycleChargingCmd(m *Model, isProfile bool) tea.Cmd {
	s := m.snapshot
	var list []string
	var current string
	method := ""
	what := ""
	if isProfile {
		list = s.ChargingProfiles
		current = s.CurrentChargingProf
		method = "SetChargingProfile"
		what = "Charging profile"
	} else {
		list = s.ChargingPriorities
		current = s.CurrentChargingPrio
		method = "SetChargingPriority"
		what = "Charging priority"
	}
	if len(list) == 0 {
		return func() tea.Msg {
			return writeResultMsg{status: fmt.Sprintf("No %s values available", what), ok: false}
		}
	}
	idx := -1
	for i, v := range list {
		if v == current {
			idx = i
			break
		}
	}
	next := list[(idx+1)%len(list)]
	return writeCmd(m, fmt.Sprintf("%s '%s'", what, next), func() (bool, error) {
		return m.client.CallOutBool(method, next)
	})
}

func cycleChargeThresholdCmd(m *Model, increase, isStart bool) tea.Cmd {
	s := m.snapshot
	var list []int32
	var current int32
	method := ""
	what := ""
	if isStart {
		list = s.ChargeStartAvailable
		current = s.ChargeStartThreshold
		method = "SetChargeStartThreshold"
		what = "Charge start threshold"
	} else {
		list = s.ChargeEndAvailable
		current = s.ChargeEndThreshold
		method = "SetChargeEndThreshold"
		what = "Charge end threshold"
	}
	if len(list) == 0 {
		return func() tea.Msg {
			return writeResultMsg{status: fmt.Sprintf("No %s values available", what), ok: false}
		}
	}
	idx := -1
	for i, v := range list {
		if v == current {
			idx = i
			break
		}
	}
	step := 1
	if !increase {
		step = -1
	}
	next := list[(idx+step+len(list))%len(list)]
	return writeCmd(m, fmt.Sprintf("%s %d%%", what, next), func() (bool, error) {
		return m.client.CallOutBool(method, next)
	})
}

func cycleChargeTypeCmd(m *Model) tea.Cmd {
	types := []models.ChargeType{
		models.ChargeTypeStandard,
		models.ChargeTypeFast,
		models.ChargeTypeTrickle,
		models.ChargeTypeAdaptive,
		models.ChargeTypeCustom,
		models.ChargeTypeLongLife,
		models.ChargeTypeBypass,
	}
	current := m.snapshot.ChargeType
	idx := -1
	for i, t := range types {
		if t == current {
			idx = i
			break
		}
	}
	next := types[(idx+1)%len(types)]
	return writeCmd(m, fmt.Sprintf("Charge type %s", next), func() (bool, error) {
		return m.client.CallOutBool("SetChargeType", string(next))
	})
}

func startEditMode(m *Model) {
	if len(m.snapshot.KeyboardStates) > 0 {
		m.editing = true
		m.editLightbar = false
		m.editZone = 0
		m.editKbScratch = make([]models.KeyboardState, len(m.snapshot.KeyboardStates))
		copy(m.editKbScratch, m.snapshot.KeyboardStates)
	} else if m.snapshot.LightbarStates != nil {
		m.editing = true
		m.editLightbar = true
		m.editZone = 0
		m.editLbScratch = &models.LightbarState{
			Brightness: m.snapshot.LightbarStates.Brightness,
			Red:        m.snapshot.LightbarStates.Red,
			Green:      m.snapshot.LightbarStates.Green,
			Blue:       m.snapshot.LightbarStates.Blue,
		}
	} else {
		m.status = "Nothing to edit: no keyboard or lightbar states available"
		m.statusErr = true
	}
}

func commitEditCmd(m *Model) tea.Cmd {
	if m.editLightbar {
		scratch := m.editLbScratch
		raw, err := json.Marshal(scratch)
		if err != nil {
			return func() tea.Msg {
				return writeResultMsg{status: fmt.Sprintf("Encode lightbar state: %v", err), ok: false}
			}
		}
		return writeCmd(m, "Lightbar states", func() (bool, error) {
			return m.client.CallOutBool("SetLightbarStatesJSON", string(raw))
		})
	}
	scratch := m.editKbScratch
	raw, err := json.Marshal(scratch)
	if err != nil {
		return func() tea.Msg {
			return writeResultMsg{status: fmt.Sprintf("Encode keyboard states: %v", err), ok: false}
		}
	}
	return writeCmd(m, "Keyboard states", func() (bool, error) {
		return m.client.CallOutBool("SetKeyboardStatesJSON", string(raw))
	})
}

func handleEditKey(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "q":
		m.editing = false
		m.status = "Edit cancelled"
		m.statusErr = false
		return m, nil
	case "enter":
		m.editing = false
		return m, commitEditCmd(m)
	case "up", "k":
		if !m.editLightbar && m.editZone > 0 {
			m.editZone--
		}
		return m, nil
	case "down", "j":
		if !m.editLightbar && m.editZone < len(m.editKbScratch)-1 {
			m.editZone++
		}
		return m, nil
	case "left", "h":
		adjustBrightness(m, -10)
		return m, nil
	case "right", "l":
		adjustBrightness(m, +10)
		return m, nil
	case "r":
		m.editZone = 0
		return m, nil
	}
	return m, nil
}

func adjustBrightness(m *Model, delta int) {
	if m.editLightbar {
		if m.editLbScratch == nil {
			return
		}
		v := int(m.editLbScratch.Brightness + float64(delta))
		if v < 0 { v = 0 }
		if v > 100 { v = 100 }
		m.editLbScratch.Brightness = float64(v)
		return
	}
	if m.editZone < 0 || m.editZone >= len(m.editKbScratch) {
		return
	}
	k := &m.editKbScratch[m.editZone]
	v := int(k.Brightness + float64(delta))
	if v < 0 { v = 0 }
	if v > 100 { v = 100 }
	k.Brightness = float64(v)
}

// editHints returns the status line shown in the footer while in edit mode.
func editHints(m *Model) string {
	if m.editLightbar {
		b := m.editLbScratch
		return fmt.Sprintf("Editing lightbar — brightness %.0f%%   ←/→ adjust   Enter save   Esc cancel", b.Brightness)
	}
	k := &m.editKbScratch[m.editZone]
	return fmt.Sprintf("Editing keyboard zone %d/%d — brightness %.0f%%   ↑/↓ zone   ←/→ brightness   Enter save   Esc cancel",
		m.editZone+1, len(m.editKbScratch), k.Brightness)
}

