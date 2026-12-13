package tui

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/tuxedocomputers/tuxedo-control-center/tui/internal/models"
)

// tccdExec is the privileged daemon binary that persists profile changes. It
// mirrors TccPaths.TCCD_EXEC_FILE on the GUI side. The daemon exposes no D-Bus
// create/edit-profile method, so the TUI shells out to it via pkexec, exactly
// like the GUI's pkexecWriteCustomProfilesAsync.
const tccdExec = "/opt/tuxedo-control-center/resources/dist/tuxedo-control-center/data/service/tccd"

// popupKind distinguishes the Profiles-screen popups.
type popupKind int

const (
	popupNone popupKind = iota
	popupAdd
	popupEdit
	popupDelete
)

// popupBox frames a modal popup.
var popupBox = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(lipgloss.Color("#87CEFA")).
	Padding(0, 2)

// generateProfileID mirrors TccProfile.generateProfileId(): a random base-36
// string concatenated with the current time in base-36. Uniqueness is all the
// daemon requires.
func generateProfileID() string {
	var n int64
	b := make([]byte, 8)
	if _, err := rand.Read(b); err == nil {
		n = int64(binary.BigEndian.Uint64(b))
	}
	if n < 0 {
		n = -n
	}
	return strconv.FormatInt(n, 36) + strconv.FormatInt(time.Now().UnixNano(), 36)
}

// deepCopyProfile returns a Profile whose pointer sub-structs and slice fields
// (ODM TDP values, the fan's custom-curve tables) are freshly allocated, so
// editing the copy never mutates the snapshot's profile.
func deepCopyProfile(p models.Profile) models.Profile {
	c := p
	if p.Display != nil {
		d := *p.Display
		c.Display = &d
	}
	if p.CPU != nil {
		cpu := *p.CPU
		if p.CPU.ScalingMaxFrequency != nil {
			f := *p.CPU.ScalingMaxFrequency
			cpu.ScalingMaxFrequency = &f
		}
		c.CPU = &cpu
	}
	if p.Webcam != nil {
		w := *p.Webcam
		c.Webcam = &w
	}
	if p.Fan != nil {
		f := *p.Fan
		if p.Fan.CustomFanCurve.TableCPU != nil {
			f.CustomFanCurve.TableCPU = append([]models.FanTableEntry(nil), p.Fan.CustomFanCurve.TableCPU...)
		}
		if p.Fan.CustomFanCurve.TableGPU != nil {
			f.CustomFanCurve.TableGPU = append([]models.FanTableEntry(nil), p.Fan.CustomFanCurve.TableGPU...)
		}
		c.Fan = &f
	}
	if p.ODMProfile != nil {
		o := *p.ODMProfile
		c.ODMProfile = &o
	}
	if p.ODMPowerLimits != nil {
		ol := models.ODMPowerLimits{}
		if p.ODMPowerLimits.TdpValues != nil {
			ol.TdpValues = append([]float64(nil), p.ODMPowerLimits.TdpValues...)
		}
		c.ODMPowerLimits = &ol
	}
	if p.NvidiaPowerCtrl != nil {
		n := *p.NvidiaPowerCtrl
		c.NvidiaPowerCtrl = &n
	}
	return c
}

// persistProfilesCmd marshals the custom-profiles list to a temp file and runs
// "pkexec tccd --new_profiles <tmp>", which the daemon writes into
// /etc/tcc/profiles and reloads via SIGHUP. pkexec keeps the tty so a polkit
// agent or password prompt can appear; note that with a terminal-only polkit
// setup the prompt interleaves with the TUI's redraws.
func persistProfilesCmd(profiles []models.Profile, what string) tea.Cmd {
	return func() tea.Msg {
		raw, err := json.Marshal(profiles)
		if err != nil {
			return writeResultMsg{status: fmt.Sprintf("encode profiles: %v", err), ok: false}
		}
		tmp := filepath.Join(os.TempDir(), "tcc-tui-profiles.json")
		if err := os.WriteFile(tmp, raw, 0o600); err != nil {
			return writeResultMsg{status: fmt.Sprintf("write temp profiles: %v", err), ok: false}
		}
		defer os.Remove(tmp)

		if _, err := os.Stat(tccdExec); err != nil {
			return writeResultMsg{status: fmt.Sprintf("tccd not found at %s", tccdExec), ok: false}
		}

		cmd := exec.Command("pkexec", tccdExec, "--new_profiles", tmp)
		cmd.Stdin = os.Stdin
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return writeResultMsg{status: fmt.Sprintf("%s: pkexec failed: %v", what, err), ok: false}
		}
		return writeResultMsg{status: fmt.Sprintf("%s: OK", what), ok: true}
	}
}

// popupField is one editable attribute in the edit popup. Numeric/bool/enum
// fields adjust with ←/→ (h/l); text fields are edited by typing.
type popupField struct {
	label   string
	display func() string
	adjust  func(delta int)
	text    bool
	get     func() string
	set     func(string)
}

func clampFloat(v, min, max float64) float64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func clampInt(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func floatField(label string, get func() float64, set func(float64), step, min, max float64) popupField {
	return popupField{
		label:   label,
		display: func() string { return fmt.Sprintf("%g", get()) },
		adjust:  func(d int) { set(clampFloat(get()+float64(d)*step, min, max)) },
	}
}

// floatFieldUnit is floatField with a unit suffix appended to the displayed
// value, for fields whose unit the GUI shows (percent, hertz, watts).
func floatFieldUnit(label string, get func() float64, set func(float64), step, min, max float64, unit string) popupField {
	return popupField{
		label:   label,
		display: func() string { return fmt.Sprintf("%g%s", get(), unit) },
		adjust:  func(d int) { set(clampFloat(get()+float64(d)*step, min, max)) },
	}
}

// freqField renders a CPU scaling frequency (stored in kHz) in GHz, mirroring
// the GUI's formatCpuFrequency: value/1e6, "<0.1" below 0.1 GHz, and the
// FrequencyConfig.ReducedFrequency sentinel (-1) shown as "reduced".
func freqField(label string, get func() float64, set func(float64), step, min, max float64) popupField {
	return popupField{
		label: label,
		display: func() string {
			return formatFreqGHz(get())
		},
		adjust: func(d int) { set(clampFloat(get()+float64(d)*step, min, max)) },
	}
}

func intField(label string, get func() int, set func(int), step, min, max int) popupField {
	return popupField{
		label:   label,
		display: func() string { return strconv.Itoa(get()) },
		adjust:  func(d int) { set(clampInt(get()+d*step, min, max)) },
	}
}

func boolField(label string, get func() bool, set func(bool)) popupField {
	return popupField{
		label:   label,
		display: func() string { return boolStr(get()) },
		adjust:  func(int) { set(!get()) },
	}
}

func enumField(label string, get func() string, set func(string), options []string) popupField {
	return popupField{
		label:   label,
		display: func() string { return get() },
		adjust: func(d int) {
			i := 0
			for j, o := range options {
				if o == get() {
					i = j
					break
				}
			}
			set(options[(i+d+len(options))%len(options)])
		},
	}
}

func textField(label string, get func() string, set func(string)) popupField {
	return popupField{
		label:   label,
		display: func() string { return get() },
		text:    true,
		get:     get,
		set:     set,
	}
}

// Best-guess value sets. These are device-dependent (the GUI reads them from
// sysfs / the fan table); the daemon validates on write, so a wrong pick is a
// graceful rejection rather than corruption.
var eppOptions = []string{"power", "balance_performance", "performance"}
var fanOptions = []string{"Silent", "Quiet", "Balanced", "Performance"}

// popupFields builds the editable field list for a profile, including only the
// groups the profile actually carries. tdpValues (an array) is shown but not
// adjusted here.
func popupFields(p *models.Profile) []popupField {
	var f []popupField
	if p.Display != nil {
		f = append(f,
			floatFieldUnit("display brightness", func() float64 { return p.Display.Brightness }, func(v float64) { p.Display.Brightness = v }, 1, 0, 100, "%"),
			floatFieldUnit("display refresh rate", func() float64 { return p.Display.RefreshRate }, func(v float64) { p.Display.RefreshRate = v }, 1, 0, 1000, " Hz"),
		)
	}
	if p.CPU != nil {
		f = append(f,
			intField("cpu online cores", func() int { return p.CPU.OnlineCores }, func(v int) { p.CPU.OnlineCores = v }, 1, 0, 1024),
			freqField("cpu scaling min freq", func() float64 { return p.CPU.ScalingMinFrequency }, func(v float64) { p.CPU.ScalingMinFrequency = v }, 100000, 0, 1e7), // 0.1 GHz step
			enumField("cpu energy preference", func() string { return p.CPU.EnergyPerformancePreference }, func(v string) { p.CPU.EnergyPerformancePreference = v }, eppOptions),
			boolField("cpu no turbo", func() bool { return p.CPU.NoTurbo }, func(v bool) { p.CPU.NoTurbo = v }),
		)
		if p.CPU.ScalingMaxFrequency != nil {
			f = append(f, freqField("cpu scaling max freq",
				func() float64 { return *p.CPU.ScalingMaxFrequency },
				func(v float64) { fv := v; p.CPU.ScalingMaxFrequency = &fv },
				100000, -1, 1e7)) // 0.1 GHz step
		}
	}
	if p.Webcam != nil {
		f = append(f, boolField("webcam status", func() bool { return p.Webcam.Status }, func(v bool) { p.Webcam.Status = v }))
	}
	if p.Fan != nil {
		f = append(f,
			enumField("fan profile", func() string { return p.Fan.FanProfile }, func(v string) { p.Fan.FanProfile = v }, fanOptions),
			floatFieldUnit("fan min speed", func() float64 { return p.Fan.MinimumFanspeed }, func(v float64) { p.Fan.MinimumFanspeed = v }, 1, 0, 100, "%"),
			floatFieldUnit("fan max speed", func() float64 { return p.Fan.MaximumFanspeed }, func(v float64) { p.Fan.MaximumFanspeed = v }, 1, 0, 100, "%"),
			floatFieldUnit("fan offset speed", func() float64 { return p.Fan.OffsetFanspeed }, func(v float64) { p.Fan.OffsetFanspeed = v }, 1, -100, 100, "%"),
		)
	}
	if p.ODMProfile != nil {
		f = append(f, textField("odm profile name", func() string { return p.ODMProfile.Name }, func(v string) { p.ODMProfile.Name = v }))
	}
	if p.NvidiaPowerCtrl != nil {
		f = append(f, floatFieldUnit("nvidia CTGP offset", func() float64 { return p.NvidiaPowerCtrl.CTGPOffset }, func(v float64) { p.NvidiaPowerCtrl.CTGPOffset = v }, 1, -100, 100, " W"))
	}
	return f
}

// openAddPopup starts the add-profile popup.
func openAddPopup(m *Model) {
	m.popup = popupAdd
	m.popupName = ""
	m.popupErr = ""
}

// openEditPopup starts the edit-profile popup over the selected profile. Only
// custom profiles are editable (system/default profiles are built-in).
func openEditPopup(m *Model) {
	all := allProfiles(m.snapshot)
	if m.profileIndex < 0 || m.profileIndex >= len(all) {
		m.status = "no profile selected"
		m.statusErr = true
		return
	}
	sel := all[m.profileIndex]
	isCustom := false
	for _, p := range m.snapshot.CustomProfiles {
		if p.ID == sel.ID {
			isCustom = true
			break
		}
	}
	if !isCustom {
		m.status = "only custom profiles are editable"
		m.statusErr = true
		return
	}
	m.popup = popupEdit
	m.popupEdit = deepCopyProfile(sel)
	m.popupField = 0
	m.popupErr = ""
}

// openDeletePopup starts the delete-confirmation popup over the selected
// profile. Only custom profiles are deletable (system/default are built-in).
func openDeletePopup(m *Model) {
	all := allProfiles(m.snapshot)
	if m.profileIndex < 0 || m.profileIndex >= len(all) {
		m.status = "no profile selected"
		m.statusErr = true
		return
	}
	sel := all[m.profileIndex]
	isCustom := false
	for _, p := range m.snapshot.CustomProfiles {
		if p.ID == sel.ID {
			isCustom = true
			break
		}
	}
	if !isCustom {
		m.status = "only custom profiles are deletable"
		m.statusErr = true
		return
	}
	m.popup = popupDelete
	m.popupEdit = deepCopyProfile(sel)
	m.popupErr = ""
}

// handlePopupKey dispatches keys while a Profiles popup is open.
func handlePopupKey(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.popup {
	case popupAdd:
		return addPopupKey(m, msg)
	case popupEdit:
		return editPopupKey(m, msg)
	case popupDelete:
		return deletePopupKey(m, msg)
	}
	return m, nil
}

func addPopupKey(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEsc:
		m.popup = popupNone
		m.popupName = ""
		m.popupErr = ""
		return m, nil
	case tea.KeyEnter:
		name := strings.TrimSpace(m.popupName)
		if name == "" {
			m.popupErr = "name is required"
			return m, nil
		}
		np := deepCopyProfile(m.snapshot.DefaultValuesProfile)
		np.ID = generateProfileID()
		np.Name = name
		np.Description = ""
		list := append(append([]models.Profile(nil), m.snapshot.CustomProfiles...), np)
		m.popup = popupNone
		m.popupName = ""
		m.popupErr = ""
		return m, persistProfilesCmd(list, "add profile")
	case tea.KeyBackspace:
		r := []rune(m.popupName)
		if len(r) > 0 {
			m.popupName = string(r[:len(r)-1])
		}
		m.popupErr = ""
		return m, nil
	default:
		if len(msg.Runes) > 0 {
			m.popupName += string(msg.Runes)
			m.popupErr = ""
		}
		return m, nil
	}
}

func editPopupKey(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	fields := popupFields(&m.popupEdit)
	if len(fields) == 0 {
		m.popup = popupNone
		m.popupEdit = models.Profile{}
		return m, nil
	}
	if m.popupField >= len(fields) {
		m.popupField = len(fields) - 1
	}
	foc := fields[m.popupField]

	switch msg.Type {
	case tea.KeyEsc:
		m.popup = popupNone
		m.popupEdit = models.Profile{}
		m.popupErr = ""
		return m, nil
	case tea.KeyEnter:
		id := m.popupEdit.ID
		list := append([]models.Profile(nil), m.snapshot.CustomProfiles...)
		replaced := false
		for i, p := range list {
			if p.ID == id {
				list[i] = m.popupEdit
				replaced = true
				break
			}
		}
		if !replaced {
			m.popupErr = "profile not found in custom list"
			return m, nil
		}
		m.popup = popupNone
		m.popupEdit = models.Profile{}
		m.popupErr = ""
		return m, persistProfilesCmd(list, "edit profile")
	case tea.KeyTab, tea.KeyDown:
		m.popupField = (m.popupField + 1) % len(fields)
		m.popupErr = ""
		return m, nil
	case tea.KeyUp:
		m.popupField = (m.popupField - 1 + len(fields)) % len(fields)
		m.popupErr = ""
		return m, nil
	}

	if foc.text {
		switch {
		case msg.Type == tea.KeyBackspace:
			r := []rune(foc.get())
			if len(r) > 0 {
				foc.set(string(r[:len(r)-1]))
			}
		case len(msg.Runes) > 0:
			foc.set(foc.get() + string(msg.Runes))
		}
		m.popupErr = ""
		return m, nil
	}

	switch msg.String() {
	case "left", "h":
		foc.adjust(-1)
	case "right", "l":
		foc.adjust(1)
	case "j":
		m.popupField = (m.popupField + 1) % len(fields)
	case "k":
		m.popupField = (m.popupField - 1 + len(fields)) % len(fields)
	}
	m.popupErr = ""
	return m, nil
}

// deletePopupKey handles the delete-confirmation popup: y/Enter removes the
// selected custom profile from the custom list and persists it via pkexec;
// n/Esc cancels without changes.
func deletePopupKey(m *Model, msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y", "Y", "enter":
		id := m.popupEdit.ID
		list := []models.Profile{}
		found := false
		for _, p := range m.snapshot.CustomProfiles {
			if p.ID == id {
				found = true
				continue
			}
			list = append(list, p)
		}
		if !found {
			m.popupErr = "profile not found in custom list"
			return m, nil
		}
		m.popup = popupNone
		m.popupEdit = models.Profile{}
		m.popupErr = ""
		return m, persistProfilesCmd(list, "delete profile")
	case "n", "N", "esc":
		m.popup = popupNone
		m.popupEdit = models.Profile{}
		m.popupErr = ""
		return m, nil
	}
	return m, nil
}

// renderProfilePopup renders the active Profiles popup as a modal box.
func renderProfilePopup(m *Model) string {
	var b strings.Builder
	if m.popup == popupAdd {
		b.WriteString(styleHead.Render("Add profile"))
		b.WriteString("\n\n")
		b.WriteString(styleKey.Render("name") + "  " + styleVal.Render(m.popupName) + styleFocus.Render("▏"))
		b.WriteString("\n")
		if m.popupErr != "" {
			b.WriteString(styleErr.Render(m.popupErr))
			b.WriteString("\n")
		}
	} else if m.popup == popupDelete {
		b.WriteString(styleHead.Render("Delete profile: " + m.popupEdit.Name))
		b.WriteString("\n\n")
		b.WriteString("Really delete this profile?")
		b.WriteString("\n")
		if m.popupErr != "" {
			b.WriteString(styleErr.Render(m.popupErr))
			b.WriteString("\n")
		}
	} else {
		b.WriteString(styleHead.Render("Edit profile: " + m.popupEdit.Name))
		b.WriteString("\n\n")
		fields := popupFields(&m.popupEdit)
		for i, f := range fields {
			if i == m.popupField {
				b.WriteString(styleGood.Render("▸ ") +
					styleKey.Render(fmt.Sprintf("%-24s", f.label)) + " " +
					styleFocus.Render(f.display()))
			} else {
				b.WriteString("  " +
					styleKey.Render(fmt.Sprintf("%-24s", f.label)) + " " +
					styleVal.Render(f.display()))
			}
			b.WriteString("\n")
		}
		if m.popupErr != "" {
			b.WriteString(styleErr.Render(m.popupErr))
			b.WriteString("\n")
		}
	}
	return popupBox.Render(b.String())
}

// popupHints returns the footer hint line while a Profiles popup is open.
func popupHints(m *Model) string {
	if m.popup == popupAdd {
		return "type name   Enter OK   Esc cancel"
	}
	if m.popup == popupDelete {
		return "y/Enter delete   n/Esc cancel"
	}
	return "j/k or ↑/↓ move   ←/→ adjust   Enter save   Esc cancel"
}
