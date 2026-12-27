package tui

import (
	"encoding/json"
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/tuxedocomputers/tuxedo-control-center/tui/internal/models"
)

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
		return "j/k or ↑/↓ move   Enter apply   a add   e edit   d delete"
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
func writeCmd(what string, fn func() (bool, error)) tea.Cmd {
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
func writeCmdNoOut(what string, fn func() error) tea.Cmd {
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
	case profilesScreen:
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
		if key == "a" {
			openAddPopup(m)
			return nil, true
		}
		if key == "e" {
			openEditPopup(m)
			return nil, true
		}
		if key == "d" {
			openDeletePopup(m)
			return nil, true
		}
		if key == "enter" {
			return applyProfileCmd(m), true
		}
	case gpuScreen:
		if key == "d" {
			cur := m.snapshot.DGpuD0Metrics
			return writeCmdNoOut("dGPU D0 metrics", func() error {
				return m.client.CallOutNoOut("SetDGpuD0Metrics", !cur)
			}), true
		}
	case settingsScreen:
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
			return writeCmdNoOut("Fn Lock", func() error {
				return m.client.CallOutNoOut("SetFnLockStatus", !cur)
			}), true
		}
	case keyboardScreen:
		if key == "e" {
			startEditMode(m)
			return nil, true
		}
	}
	return nil, false
}

func profileApplyTarget(p models.Profile) (method, value string) {
	if p.ID != "" {
		return "SetTempProfileById", p.ID
	}
	return "SetTempProfile", p.Name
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
	method, value := profileApplyTarget(next)
	return func() tea.Msg {
		ok, err := m.client.CallOutBool(method, value)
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

func cycleChargingCmd(m *Model, profile bool) tea.Cmd {
	s := m.snapshot
	var list []string
	var current string
	method := ""
	what := ""
	if profile {
		list = s.ChargingProfiles
		current = s.CurrentChargingProfile
		method = "SetChargingProfile"
		what = "Charging profile"
	} else {
		list = s.ChargingPriorities
		current = s.CurrentChargingPriority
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
	return writeCmd(fmt.Sprintf("%s '%s'", what, next), func() (bool, error) {
		return m.client.CallOutBool(method, next)
	})
}

func nextChargeThreshold(list []int32, current int32, increase bool) (int32, bool) {
	if len(list) == 0 {
		return 0, false
	}
	idx := -1
	for i, v := range list {
		if v == current {
			idx = i
			break
		}
	}
	if idx < 0 {
		if increase {
			return list[0], true
		}
		return list[len(list)-1], true
	}
	step := 1
	if !increase {
		step = -1
	}
	return list[(idx+step+len(list))%len(list)], true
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
	next, ok := nextChargeThreshold(list, current, increase)
	if !ok {
		return func() tea.Msg {
			return writeResultMsg{status: fmt.Sprintf("No %s values available", what), ok: false}
		}
	}
	return writeCmd(fmt.Sprintf("%s %d%%", what, next), func() (bool, error) {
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
	return writeCmd(fmt.Sprintf("Charge type %s", next), func() (bool, error) {
		return m.client.CallOutBool("SetChargeType", string(next))
	})
}

func startEditMode(m *Model) {
	m.editField = 0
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
		return writeCmd("Lightbar states", func() (bool, error) {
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
	return writeCmd("Keyboard states", func() (bool, error) {
		return m.client.CallOutBool("SetKeyboardStatesJSON", string(raw))
	})
}

func handleEditKey(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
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
	case "tab":
		m.cycleEditField()
		return m, nil
	case "left", "h":
		adjustField(m, -1)
		return m, nil
	case "right", "l":
		adjustField(m, +1)
		return m, nil
	case "r":
		m.editZone = 0
		return m, nil
	}
	return m, nil
}

// fieldMax returns the maximum value for the given edit field and whether that
// field is available. A colour channel is unavailable when its cap is unset or
// non-positive (monochrome device).
func (m *Model) fieldMax(field int) (float64, bool) {
	if m.editLightbar {
		c := m.snapshot.LightbarCaps
		switch field {
		case 0:
			return c.MaxBrightness, c.MaxBrightness > 0
		case 1:
			return c.MaxRed, c.MaxRed > 0
		case 2:
			return c.MaxGreen, c.MaxGreen > 0
		case 3:
			return c.MaxBlue, c.MaxBlue > 0
		}
		return 0, false
	}
	c := m.snapshot.KeyboardCaps
	switch field {
	case 0:
		return c.MaxBrightness, c.MaxBrightness > 0
	case 1:
		if c.MaxRed == nil {
			return 0, false
		}
		return *c.MaxRed, *c.MaxRed > 0
	case 2:
		if c.MaxGreen == nil {
			return 0, false
		}
		return *c.MaxGreen, *c.MaxGreen > 0
	case 3:
		if c.MaxBlue == nil {
			return 0, false
		}
		return *c.MaxBlue, *c.MaxBlue > 0
	}
	return 0, false
}

// cycleEditField advances the selected edit field, skipping fields whose cap is
// unavailable (monochrome channels).
func (m *Model) cycleEditField() {
	for range 4 {
		m.editField = (m.editField + 1) % 4
		if _, ok := m.fieldMax(m.editField); ok {
			return
		}
	}
	m.editField = 0
}

// adjustField nudges the currently selected edit field by a tenth of its cap
// maximum in the given direction, clamped to [0, max]. A proportional step keeps
// the adjustment sensible across fields with different scales (brightness 0..2
// versus a colour channel 0..255). It is a no-op when the field is unavailable.
func adjustField(m *Model, dir int) {
	max, ok := m.fieldMax(m.editField)
	if !ok {
		return
	}
	step := max / 10
	var cur float64
	var set func(float64)
	if m.editLightbar {
		if m.editLbScratch == nil {
			return
		}
		s := m.editLbScratch
		switch m.editField {
		case 0:
			cur, set = s.Brightness, func(v float64) { s.Brightness = v }
		case 1:
			cur, set = s.Red, func(v float64) { s.Red = v }
		case 2:
			cur, set = s.Green, func(v float64) { s.Green = v }
		case 3:
			cur, set = s.Blue, func(v float64) { s.Blue = v }
		default:
			return
		}
	} else {
		if m.editZone < 0 || m.editZone >= len(m.editKbScratch) {
			return
		}
		k := &m.editKbScratch[m.editZone]
		switch m.editField {
		case 0:
			cur, set = k.Brightness, func(v float64) { k.Brightness = v }
		case 1:
			cur, set = k.Red, func(v float64) { k.Red = v }
		case 2:
			cur, set = k.Green, func(v float64) { k.Green = v }
		case 3:
			cur, set = k.Blue, func(v float64) { k.Blue = v }
		default:
			return
		}
	}
	v := cur + float64(dir)*step
	if v < 0 {
		v = 0
	}
	if v > max {
		v = max
	}
	set(v)
}

// editHints returns the status line shown in the footer while in edit mode.
func editHints(m *Model) string {
	fields := []string{"brightness", "red", "green", "blue"}
	name := "brightness"
	if m.editField >= 0 && m.editField < len(fields) {
		name = fields[m.editField]
	}
	if m.editLightbar {
		return fmt.Sprintf("Editing lightbar — field: %s   Tab cycle   ←/→ adjust   Enter save   Esc cancel", name)
	}
	return fmt.Sprintf("Editing keyboard zone %d/%d — field: %s   Tab cycle field   ↑/↓ zone   ←/→ adjust   Enter save   Esc cancel",
		m.editZone+1, len(m.editKbScratch), name)
}
