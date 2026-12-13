package tui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/tuxedocomputers/tuxedo-control-center/tui/internal/models"
)

var (
	styleTitle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFD700"))
	styleHead    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#87CEFA"))
	styleKey     = lipgloss.NewStyle().Foreground(lipgloss.Color("#AAAAAA"))
	styleVal     = lipgloss.NewStyle().Foreground(lipgloss.Color("#EAEAEA"))
	styleDim     = lipgloss.NewStyle().Foreground(lipgloss.Color("#666666"))
	styleErr     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF5555"))
	styleGood    = lipgloss.NewStyle().Foreground(lipgloss.Color("#55DD55"))
	styleTab     = lipgloss.NewStyle().Padding(0, 1).Foreground(lipgloss.Color("#AAAAAA"))
	styleTabOn   = lipgloss.NewStyle().Bold(true).Padding(0, 1).Background(lipgloss.Color("#1F3A5F")).Foreground(lipgloss.Color("#FFFFFF"))
	styleBanner  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#111111")).Background(lipgloss.Color("#EE9900")).Padding(0, 1)
	stylePending = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#111111")).Background(lipgloss.Color("#FFC300")).Padding(0, 1)
	styleFocus   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#111111")).Background(lipgloss.Color("#7FD7FF"))
)

func render(m *Model) string {
	m.snapshot.mu.Lock()
	defer m.snapshot.mu.Unlock()
	var b strings.Builder

	parts := []string{}
	for i, name := range screens {
		s := styleTab.Render(name)
		if i == m.screen {
			s = styleTabOn.Render(name)
		}
		parts = append(parts, s)
	}
	b.WriteString(strings.Join(parts, ""))
	b.WriteString("\n\n")

	if !m.snapshot.Healthy {
		msg := "Daemon unreachable"
		if m.snapshot.Error != "" {
			msg = fmt.Sprintf("Daemon unreachable: %s", m.snapshot.Error)
		}
		b.WriteString(styleBanner.Render(msg))
		b.WriteString("\n\n")
	}
	if m.pendingReapply {
		b.WriteString(stylePending.Render("Mode reapply pending — refreshed from daemon"))
		b.WriteString("\n\n")
	}
	var degraded []string
	for method, n := range m.snapshot.Failures {
		if n >= 2 {
			degraded = append(degraded, fmt.Sprintf("%s x%d", method, n))
		}
	}
	if len(degraded) > 0 {
		sort.Strings(degraded)
		b.WriteString(styleErr.Render("Degraded: " + strings.Join(degraded, ", ")))
		b.WriteString("\n\n")
	}

	body := renderBody(m)
	if !m.snapshot.Healthy {
		// Stale data: never render it as fresh.
		body = styleDim.Render(body)
	}
	b.WriteString(body)
	b.WriteString("\n\n")
	if errLine := screenErrorLines(m); errLine != "" {
		b.WriteString(errLine)
		b.WriteString("\n\n")
	}
	if m.editing {
		b.WriteString(styleDim.Render(editHints(m)))
	} else if m.popup != popupNone {
		b.WriteString(styleDim.Render("q quit   " + popupHints(m)))
	} else {
		hints := perScreenHints(m.screen)
		if hints != "" {
			b.WriteString(styleDim.Render("< > / h l navigate   1-7 jump   q quit   " + hints))
		} else {
			b.WriteString(styleDim.Render("< > / h l navigate   1-7 jump   q quit"))
		}
	}
	if m.status != "" {
		st := styleGood
		if m.statusErr {
			st = styleErr
		}
		b.WriteString("\n" + st.Render(m.status))
	}
	return b.String()
}

func renderBody(m *Model) string {
	if m.popup != popupNone {
		return renderProfilePopup(m)
	}
	switch m.screen {
	case dashboardScreen:
		return screenDashboard(m)
	case profilesScreen:
		return screenProfiles(m)
	case fansScreen:
		return screenFans(m)
	case gpuScreen:
		return screenGPU(m)
	case displaysScreen:
		return screenDisplays(m)
	case settingsScreen:
		return screenSettings(m)
	case keyboardScreen:
		return screenKeyboard(m)
	}
	return ""
}

func kv(k, v string) string {
	return styleKey.Render(fmt.Sprintf("%-34s", k)) + " " + styleVal.Render(v)
}

func boolStr(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

// pctStr renders a value (0..max) as a percentage of its maximum, mirroring
// the GUI's (value/maxBrightness)*100 brightness scaling. A non-positive max
// falls back to the raw value.
func pctStr(value, max float64) string {
	if max <= 0 {
		return fmt.Sprintf("%.1f", value)
	}
	return fmt.Sprintf("%.1f%%", value/max*100)
}

// tdpListStr renders ODM TDP values as a readable list in watts.
func tdpListStr(vals []float64) string {
	parts := make([]string, len(vals))
	for i, v := range vals {
		parts[i] = fmt.Sprintf("%.1f W", v)
	}
	return strings.Join(parts, ", ")
}

// rgbScaleStr renders R/G/B values together with their per-channel maxima so
// the colour scale is visible, mirroring the GUI's colour inputs. Maxima that
// are not reported (0) are omitted from the annotation.
func rgbScaleStr(r, g, b, maxR, maxG, maxB float64) string {
	s := fmt.Sprintf("%.0f/%.0f/%.0f", r, g, b)
	if maxR > 0 || maxG > 0 || maxB > 0 {
		s += fmt.Sprintf(" (max %.0f/%.0f/%.0f)", maxR, maxG, maxB)
	}
	return s
}

// fptr dereferences a *float64, returning 0 when it is nil.
func fptr(f *float64) float64 {
	if f == nil {
		return 0
	}
	return *f
}

// focusPct renders a brightness value as a percentage of its maximum,
// highlighting it when it is the field being edited.
func focusPct(value, max float64, focused bool) string {
	s := pctStr(value, max)
	if focused {
		return styleFocus.Render(s)
	}
	return s
}

func screenDashboard(m *Model) string {
	s := m.snapshot
	var b strings.Builder
	b.WriteString(styleHead.Render("Dashboard"))
	b.WriteString("\n\n")
	b.WriteString(kv("Device", s.DeviceName))
	b.WriteString("\n")
	b.WriteString(kv("Daemon version", s.TccdVersion))
	b.WriteString("\n")
	b.WriteString(kv("Prime", s.PrimeState))
	b.WriteString("\n")
	b.WriteString(kv("Fan hwmon", boolStr(s.FanHwmonAvailable)))
	b.WriteString("\n")
	b.WriteString(kv("WMI", boolStr(s.TuxedoWmiAvailable)))
	b.WriteString("\n")
	b.WriteString(kv("Aquaris", boolStr(s.HasAquaris)))
	b.WriteString("\n")
	b.WriteString(kv("Webcam software", boolStr(s.WebcamSWAvailable)+" — "+boolStr(s.WebcamSWStatus)))
	b.WriteString("\n")
	b.WriteString(kv("Sensor data collection", boolStr(s.SensorDataStatus)))
	b.WriteString("\n")
	b.WriteString(kv("iGPU available", boolStr(s.IGpuAvailable > 0)))
	b.WriteString("\n")
	b.WriteString(kv("dGPU available", boolStr(s.DGpuAvailable > 0)))
	b.WriteString("\n")
	b.WriteString(kv("CPU power", fmt.Sprintf("%.1f W", s.CpuPower.PowerDraw)))
	b.WriteString("\n")
	b.WriteString(kv("iGPU", fmt.Sprintf("temp %.1f C  core %.0f MHz  %.1f W", s.IGpuInfo.Temp, s.IGpuInfo.CoreFrequency, s.IGpuInfo.PowerDraw)))
	b.WriteString("\n")
	b.WriteString(kv("dGPU", fmt.Sprintf("core %.0f/%.0f MHz  power %.1f W  limit %.1f W", s.DGpuInfo.CoreFrequency, s.DGpuInfo.MaxCoreFrequency, s.DGpuInfo.PowerDraw, s.DGpuInfo.MaxPowerLimit)))
	b.WriteString("\n")
	b.WriteString(styleHead.Render("Fan chart:"))
	b.WriteString("\n")
	b.WriteString(fanChartRow("CPU", s.FanData.CPU.Speed.Data, s.FanData.CPU.Temp.Data))
	b.WriteString("\n")
	b.WriteString(fanChartRow("GPU1", s.FanData.GPU1.Speed.Data, s.FanData.GPU1.Temp.Data))
	b.WriteString("\n")
	b.WriteString(fanChartRow("GPU2", s.FanData.GPU2.Speed.Data, s.FanData.GPU2.Temp.Data))
	b.WriteString("\n")
	if s.ActiveProfile.Name != "" {
		b.WriteString(kv("Active profile", s.ActiveProfile.Name))
		b.WriteString("\n")
		b.WriteString(profileDetailsLines(s.ActiveProfile))
	}
	b.WriteString(kv("Current charging profile", s.CurrentChargingProfile))
	b.WriteString("\n")
	b.WriteString(kv("Current charging priority", s.CurrentChargingPriority))
	b.WriteString("\n")
	if len(s.ChargingProfiles) > 0 {
		b.WriteString(kv("Charging profiles available", strings.Join(s.ChargingProfiles, ", ")))
		b.WriteString("\n")
	}
	if len(s.ChargingPriorities) > 0 {
		b.WriteString(kv("Charging priorities available", strings.Join(s.ChargingPriorities, ", ")))
		b.WriteString("\n")
	}
	b.WriteString(kv("Charge type", string(s.ChargeType)))
	b.WriteString("\n")
	b.WriteString(kv("Charge start/end", fmt.Sprintf("%d%% / %d%%", s.ChargeStartThreshold, s.ChargeEndThreshold)))
	b.WriteString("\n")
	if len(s.ChargeStartAvailable) > 0 {
		b.WriteString(kv("Charge start available", intSliceStr(s.ChargeStartAvailable)))
		b.WriteString("\n")
	}
	if len(s.ChargeEndAvailable) > 0 {
		b.WriteString(kv("Charge end available", intSliceStr(s.ChargeEndAvailable)))
		b.WriteString("\n")
	}
	return b.String()
}

// renderProfileRow renders one profile list row with the cursor and the
// active marker.
func renderProfileRow(m *Model, idx int, p models.Profile) string {
	active := p.ID != "" && p.ID == m.snapshot.ActiveProfile.ID
	prefix := "  "
	if idx == m.profileIndex {
		prefix = "> "
	}
	if active {
		prefix += "* "
	}
	name := p.Name
	if name == "" {
		name = "(unnamed)"
	}
	return fmt.Sprintf("  %s%s", prefix, name)
}

// formatFreqGHz renders a CPU scaling frequency (stored in kHz) in GHz,
// mirroring the GUI's formatCpuFrequency (value/1e6, "<0.1 GHz" below 0.1 GHz)
// plus the FrequencyConfig.ReducedFrequency sentinel (-1) shown as "reduced".
func formatFreqGHz(v float64) string {
	if v == -1 {
		return "reduced"
	}
	ghz := v / 1e6
	if ghz > 0 && ghz < 0.1 {
		return "<0.1 GHz"
	}
	return fmt.Sprintf("%.1f GHz", ghz)
}

func formatScalingMax(v *float64) string {
	if v == nil {
		return "(unset)"
	}
	return formatFreqGHz(*v)
}

func screenProfiles(m *Model) string {
	s := m.snapshot
	var b strings.Builder
	b.WriteString(styleHead.Render("Profiles"))
	b.WriteString("\n\n")
	if s.ActiveProfile.Name != "" {
		b.WriteString(kv("Active profile", s.ActiveProfile.Name))
		b.WriteString("\n\n")
	}
	list := allProfiles(s)
	b.WriteString(styleDim.Render("Profiles (system + custom + default):"))
	b.WriteString("\n")
	if len(list) == 0 {
		b.WriteString(styleDim.Render("  (none)"))
		b.WriteString("\n")
	} else {
		for i, p := range list {
			b.WriteString(renderProfileRow(m, i, p))
			b.WriteString("\n")
		}
	}
	if len(s.CustomProfiles) > 0 {
		b.WriteString(styleDim.Render("\nCustom profiles: "))
		b.WriteString(styleVal.Render(strings.Join(profileNames(s.CustomProfiles), ", ")))
		b.WriteString("\n")
	}
	if len(s.DefaultProfiles) > 0 {
		b.WriteString(styleDim.Render("Default profiles: "))
		b.WriteString(styleVal.Render(strings.Join(profileNames(s.DefaultProfiles), ", ")))
		b.WriteString("\n")
	}
	if len(s.ODMProfilesAvailable) > 0 {
		b.WriteString(styleDim.Render("\nODM profiles available:"))
		b.WriteString("\n")
		b.WriteString(styleVal.Render("  " + strings.Join(s.ODMProfilesAvailable, ", ")))
		b.WriteString("\n")
	}
	if s.ActiveProfile.Name != "" {
		b.WriteString("\n")
		b.WriteString(styleHead.Render("Active profile details:"))
		b.WriteString("\n")
		b.WriteString(profileDetailsLines(s.ActiveProfile))
	}
	dvp := s.DefaultValuesProfile
	if dvp.Name != "" || dvp.CPU != nil || dvp.Display != nil || dvp.Webcam != nil || dvp.Fan != nil || dvp.ODMProfile != nil || dvp.ODMPowerLimits != nil || dvp.NvidiaPowerCtrl != nil {
		b.WriteString("\n")
		b.WriteString(styleHead.Render("Default values profile:"))
		b.WriteString("\n")
		b.WriteString(profileDetailsLines(dvp))
	}
	if len(s.ODMPowerLimits) > 0 {
		b.WriteString("\n")
		b.WriteString(styleHead.Render("ODM power limits:"))
		b.WriteString("\n")
		for _, t := range s.ODMPowerLimits {
			desc := t.Descriptor
			if desc == "" {
				desc = "(unnamed)"
			}
			b.WriteString(kv(desc, fmt.Sprintf("min %.1f W  max %.1f W  current %.1f W", t.Min, t.Max, t.Current)))
			b.WriteString("\n")
		}
	}
	return b.String()
}

func screenFans(m *Model) string {
	s := m.snapshot
	var b strings.Builder
	b.WriteString(styleHead.Render("Fans & Sensors"))
	b.WriteString("\n\n")
	b.WriteString(kv("hwmon available", boolStr(s.FanHwmonAvailable)))
	b.WriteString("\n")
	b.WriteString(kv("Min fan speed (%)", fmt.Sprintf("%d", s.FanMinSpeed)))
	b.WriteString("\n")
	b.WriteString(kv("Fans off available", boolStr(s.FansOffAvailable)))
	b.WriteString("\n")
	b.WriteString(kv("Sensor data collection (always on)", boolStr(s.SensorDataStatus)))
	b.WriteString("\n")
	b.WriteString(kv("CPU fan", fmt.Sprintf("%.1f %% @ %.1f C", s.FanData.CPU.Speed.Data, s.FanData.CPU.Temp.Data)))
	b.WriteString("\n")
	b.WriteString(kv("GPU1 fan", fmt.Sprintf("%.1f %% @ %.1f C", s.FanData.GPU1.Speed.Data, s.FanData.GPU1.Temp.Data)))
	b.WriteString("\n")
	b.WriteString(kv("GPU2 fan", fmt.Sprintf("%.1f %% @ %.1f C", s.FanData.GPU2.Speed.Data, s.FanData.GPU2.Temp.Data)))
	b.WriteString("\n")
	if s.HasAquaris {
		b.WriteString(kv("Aquaris", "detected"))
		b.WriteString("\n")
	}
	return b.String()
}

func screenGPU(m *Model) string {
	s := m.snapshot
	var b strings.Builder
	b.WriteString(styleHead.Render("GPU & Power"))
	b.WriteString("\n\n")
	b.WriteString(kv("Prime state", s.PrimeState))
	b.WriteString("\n")
	b.WriteString(kv("iGPU available", boolStr(s.IGpuAvailable > 0)))
	b.WriteString("\n")
	b.WriteString(kv("dGPU available", boolStr(s.DGpuAvailable > 0)))
	b.WriteString("\n")
	b.WriteString(kv("iGPU vendor", s.IGpuInfo.Vendor))
	b.WriteString("\n")
	b.WriteString(kv("iGPU temp", fmt.Sprintf("%.1f C", s.IGpuInfo.Temp)))
	b.WriteString("\n")
	b.WriteString(kv("iGPU core/MHz", fmt.Sprintf("%.0f / %.0f", s.IGpuInfo.CoreFrequency, s.IGpuInfo.MaxCoreFrequency)))
	b.WriteString("\n")
	b.WriteString(kv("iGPU power draw", fmt.Sprintf("%.1f W", s.IGpuInfo.PowerDraw)))
	b.WriteString("\n")
	b.WriteString(kv("dGPU core/MHz", fmt.Sprintf("%.0f / %.0f", s.DGpuInfo.CoreFrequency, s.DGpuInfo.MaxCoreFrequency)))
	b.WriteString("\n")
	b.WriteString(kv("dGPU power draw", fmt.Sprintf("%.1f W", s.DGpuInfo.PowerDraw)))
	b.WriteString("\n")
	b.WriteString(kv("dGPU max power limit", fmt.Sprintf("%.1f W", s.DGpuInfo.MaxPowerLimit)))
	b.WriteString("\n")
	b.WriteString(kv("dGPU enforced limit", fmt.Sprintf("%.1f W", s.DGpuInfo.EnforcedPowerLimit)))
	b.WriteString("\n")
	b.WriteString(kv("dGPU D0 metrics", boolStr(s.DGpuD0Metrics)))
	b.WriteString("\n")
	b.WriteString(kv("CPU power draw", fmt.Sprintf("%.1f W", s.CpuPower.PowerDraw)))
	b.WriteString("\n")
	if s.CpuPower.MaxPowerLimit != nil {
		b.WriteString(kv("CPU max power limit", fmt.Sprintf("%.1f W", *s.CpuPower.MaxPowerLimit)))
		b.WriteString("\n")
	}
	b.WriteString(kv("NVIDIA PowerCTRL available", boolStr(s.NvidiaAvailable)))
	b.WriteString("\n")
	b.WriteString(kv("NVIDIA default limit", fmt.Sprintf("%d W", s.NvidiaDefLimit)))
	b.WriteString("\n")
	b.WriteString(kv("NVIDIA max limit", fmt.Sprintf("%d W", s.NvidiaMaxLimit)))
	b.WriteString("\n")
	b.WriteString(kv("Unsupported configurable TGP", boolStr(s.UnsupportedTGP)))
	b.WriteString("\n")
	return b.String()
}

func screenDisplays(m *Model) string {
	s := m.snapshot
	var b strings.Builder
	b.WriteString(styleHead.Render("Displays"))
	b.WriteString("\n\n")
	b.WriteString(kv("X11 session", boolStr(s.IsX11 > 0)))
	b.WriteString("\n")
	b.WriteString(kv("Force YUV420 switch available", boolStr(s.ForceYUV420Avail)))
	b.WriteString("\n")
	b.WriteString(kv("Webcam SW available", boolStr(s.WebcamSWAvailable)))
	b.WriteString("\n")
	b.WriteString(kv("Webcam SW status", boolStr(s.WebcamSWStatus)))
	b.WriteString("\n")
	if s.ActiveProfile.Display != nil {
		b.WriteString("\n")
		b.WriteString(styleHead.Render("Active display settings:"))
		b.WriteString("\n")
		b.WriteString(kv("Brightness", fmt.Sprintf("%.1f%%", s.ActiveProfile.Display.Brightness)))
		b.WriteString("\n")
		b.WriteString(kv("Refresh rate", fmt.Sprintf("%.1f Hz", s.ActiveProfile.Display.RefreshRate)))
		b.WriteString("\n")
	}
	if len(s.DisplayModes) > 0 {
		b.WriteString("\n")
		b.WriteString(styleHead.Render("Display modes:"))
		b.WriteString("\n")
		for _, dm := range s.DisplayModes {
			name := dm.DisplayName
			if name == "" {
				name = "(unnamed)"
			}
			b.WriteString(styleDim.Render(name))
			b.WriteString("\n")
			for _, mode := range dm.DisplayModes {
				marker := "  "
				if modeMatches(dm.ActiveMode, mode) {
					marker = "* "
				}
				b.WriteString(kv(fmt.Sprintf("%s%dx%d", marker, mode.XResolution, mode.YResolution), refreshRatesStr(mode.RefreshRates)))
				b.WriteString("\n")
			}
		}
	}
	return b.String()
}

func screenSettings(m *Model) string {
	s := m.snapshot
	set := s.Settings
	var b strings.Builder
	b.WriteString(styleHead.Render("Settings & Charging"))
	b.WriteString("\n\n")
	b.WriteString(kv("Fahrenheit", boolStr(set.Fahrenheit)))
	b.WriteString("\n")
	b.WriteString(kv("State map AC", set.StateMap.PowerAC))
	b.WriteString("\n")
	b.WriteString(kv("State map BAT", set.StateMap.PowerBAT))
	b.WriteString("\n")
	if set.ShutdownTime != nil {
		b.WriteString(kv("Shutdown time", *set.ShutdownTime))
		b.WriteString("\n")
	}
	b.WriteString(kv("CPU settings enabled", boolStr(set.CPUSettingsEnabled)))
	b.WriteString("\n")
	b.WriteString(kv("Fan control enabled", boolStr(set.FanControlEnabled)))
	b.WriteString("\n")
	b.WriteString(kv("Keyboard backlight control", boolStr(set.KeyboardBacklightEnabled)))
	b.WriteString("\n")
	b.WriteString(kv("Keyboard states", fmt.Sprintf("%d", len(s.KeyboardStates))))
	b.WriteString("\n")
	if s.LightbarStates != nil {
		b.WriteString(kv("Lightbar state", "present"))
		b.WriteString("\n")
	} else {
		b.WriteString(kv("Lightbar state", "none"))
		b.WriteString("\n")
	}
	b.WriteString(kv("Charging profile", stringOr(set.ChargingProfile, "(none)")))
	b.WriteString("\n")
	b.WriteString(kv("Charging priority", stringOr(set.ChargingPriority, "(none)")))
	b.WriteString("\n")
	b.WriteString(kv("Current charging profile", s.CurrentChargingProfile))
	b.WriteString("\n")
	b.WriteString(kv("Current charging priority", s.CurrentChargingPriority))
	b.WriteString("\n")
	if len(s.ChargingProfiles) > 0 {
		b.WriteString(kv("Charging profiles available", strings.Join(s.ChargingProfiles, ", ")))
		b.WriteString("\n")
	}
	if len(s.ChargingPriorities) > 0 {
		b.WriteString(kv("Charging priorities available", strings.Join(s.ChargingPriorities, ", ")))
		b.WriteString("\n")
	}
	b.WriteString(kv("Charge start threshold", fmt.Sprintf("%d%%", s.ChargeStartThreshold)))
	b.WriteString("\n")
	b.WriteString(kv("Charge end threshold", fmt.Sprintf("%d%%", s.ChargeEndThreshold)))
	b.WriteString("\n")
	if len(s.ChargeStartAvailable) > 0 {
		b.WriteString(kv("Charge start available", intSliceStr(s.ChargeStartAvailable)))
		b.WriteString("\n")
	}
	if len(s.ChargeEndAvailable) > 0 {
		b.WriteString(kv("Charge end available", intSliceStr(s.ChargeEndAvailable)))
		b.WriteString("\n")
	}
	b.WriteString(kv("Charge type", string(s.ChargeType)))
	b.WriteString("\n")
	b.WriteString(kv("Fn Lock supported", boolStr(s.FnLockSupported)))
	b.WriteString("\n")
	b.WriteString(kv("Fn Lock status", boolStr(s.FnLockStatus)))
	b.WriteString("\n")
	return b.String()
}

func stringOr(p *string, fallback string) string {
	if p == nil {
		return fallback
	}
	return *p
}

func intSliceStr(xs []int32) string {
	var parts []string
	for _, x := range xs {
		parts = append(parts, fmt.Sprintf("%d", x))
	}
	return strings.Join(parts, ", ")
}

func screenKeyboard(m *Model) string {
	s := m.snapshot
	var b strings.Builder
	b.WriteString(styleHead.Render("Keyboard & Lightbar"))
	b.WriteString("\n\n")
	b.WriteString(styleHead.Render("Keyboard capabilities:"))
	b.WriteString("\n")
	b.WriteString(kv("Zones", fmt.Sprintf("%d", s.KeyboardCaps.Zones)))
	b.WriteString("\n")
	b.WriteString(kv("Max brightness", fmt.Sprintf("%.1f", s.KeyboardCaps.MaxBrightness)))
	b.WriteString("\n")
	if len(s.KeyboardCaps.Modes) > 0 {
		modes := make([]string, len(s.KeyboardCaps.Modes))
		for i, md := range s.KeyboardCaps.Modes {
			modes[i] = fmt.Sprintf("%d", md)
		}
		b.WriteString(kv("Modes", strings.Join(modes, ", ")))
		b.WriteString("\n")
	}
	if s.KeyboardCaps.MaxRed != nil {
		b.WriteString(kv("Max red", fmt.Sprintf("%.1f", *s.KeyboardCaps.MaxRed)))
		b.WriteString("\n")
	}
	if m.editing && !m.editLightbar {
		b.WriteString("\n")
		b.WriteString(styleHead.Render("Keyboard states:"))
		b.WriteString("\n")
		for i, st := range m.editKbScratch {
			b.WriteString(keyboardStateRow(i, st, m.editZone, m.editField, s.KeyboardCaps))
			b.WriteString("\n")
		}
	} else if len(s.KeyboardStates) > 0 {
		b.WriteString("\n")
		b.WriteString(styleHead.Render("Keyboard states:"))
		b.WriteString("\n")
		for i, st := range s.KeyboardStates {
			b.WriteString(kv(fmt.Sprintf("Zone %d", i), fmt.Sprintf("mode %d  brightness %s  %s", st.Mode, pctStr(st.Brightness, s.KeyboardCaps.MaxBrightness), rgbScaleStr(st.Red, st.Green, st.Blue, fptr(s.KeyboardCaps.MaxRed), fptr(s.KeyboardCaps.MaxGreen), fptr(s.KeyboardCaps.MaxBlue)))))
			b.WriteString("\n")
		}
	}
	b.WriteString("\n")
	b.WriteString(styleHead.Render("Lightbar capabilities:"))
	b.WriteString("\n")
	b.WriteString(kv("Max brightness", fmt.Sprintf("%.1f", s.LightbarCaps.MaxBrightness)))
	b.WriteString("\n")
	b.WriteString(kv("Max red", fmt.Sprintf("%.1f", s.LightbarCaps.MaxRed)))
	b.WriteString("\n")
	b.WriteString(kv("Max green", fmt.Sprintf("%.1f", s.LightbarCaps.MaxGreen)))
	b.WriteString("\n")
	b.WriteString(kv("Max blue", fmt.Sprintf("%.1f", s.LightbarCaps.MaxBlue)))
	b.WriteString("\n")
	if m.editing && m.editLightbar && m.editLbScratch != nil {
		b.WriteString("\n")
		b.WriteString(styleHead.Render("Lightbar state:"))
		b.WriteString("\n")
		b.WriteString(lightbarStateRow(m.editLbScratch, m.editField, s.LightbarCaps))
		b.WriteString("\n")
	} else if s.LightbarStates != nil {
		b.WriteString("\n")
		b.WriteString(styleHead.Render("Lightbar state:"))
		b.WriteString("\n")
		b.WriteString(kv("Brightness", pctStr(s.LightbarStates.Brightness, s.LightbarCaps.MaxBrightness)))
		b.WriteString("\n")
		b.WriteString(kv("R/G/B", rgbScaleStr(s.LightbarStates.Red, s.LightbarStates.Green, s.LightbarStates.Blue, s.LightbarCaps.MaxRed, s.LightbarCaps.MaxGreen, s.LightbarCaps.MaxBlue)))
		b.WriteString("\n")
	}
	return b.String()
}

// focusNum renders a numeric value, highlighting it when it is the field being
// edited so the user sees exactly which value they are changing.
func focusNum(v float64, focused bool) string {
	s := fmt.Sprintf("%.1f", v)
	if focused {
		return styleFocus.Render(s)
	}
	return s
}

// keyboardStateRow renders one keyboard zone while editing: the focused zone is
// marked and the focused field's value is highlighted, drawn from the scratch so
// adjustments are visible live.
func keyboardStateRow(i int, st models.KeyboardState, editZone, editField int, caps models.KeyboardCapabilities) string {
	zone := fmt.Sprintf("Zone %d", i)
	if i == editZone {
		zone = styleGood.Render("▸ " + zone)
	} else {
		zone = "  " + zone
	}
	rgb := fmt.Sprintf("%s/%s/%s",
		focusNum(st.Red, editField == 1),
		focusNum(st.Green, editField == 2),
		focusNum(st.Blue, editField == 3),
	)
	if fptr(caps.MaxRed) > 0 || fptr(caps.MaxGreen) > 0 || fptr(caps.MaxBlue) > 0 {
		rgb += fmt.Sprintf(" (max %.0f/%.0f/%.0f)", fptr(caps.MaxRed), fptr(caps.MaxGreen), fptr(caps.MaxBlue))
	}
	body := fmt.Sprintf("mode %d  brightness %s  %s",
		st.Mode,
		focusPct(st.Brightness, caps.MaxBrightness, editField == 0),
		rgb,
	)
	return zone + "  " + body
}

// lightbarStateRow renders the lightbar state while editing, highlighting the
// focused field and drawing from the scratch so adjustments are visible live.
func lightbarStateRow(st *models.LightbarState, editField int, caps models.LightbarCapabilities) string {
	rgb := focusNum(st.Red, editField == 1) + " / " +
		focusNum(st.Green, editField == 2) + " / " + focusNum(st.Blue, editField == 3)
	if caps.MaxRed > 0 || caps.MaxGreen > 0 || caps.MaxBlue > 0 {
		rgb += fmt.Sprintf(" (max %.0f/%.0f/%.0f)", caps.MaxRed, caps.MaxGreen, caps.MaxBlue)
	}
	return "Brightness  " + focusPct(st.Brightness, caps.MaxBrightness, editField == 0) +
		"\nR/G/B       " + rgb
}

// screenMethods maps each screen to the daemon methods whose failures should be
// surfaced on that screen.
var screenMethods = map[int][]string{
	0: {"GetDeviceName", "TuxedoWmiAvailable", "FanHwmonAvailable", "GetFanDataJSON", "GetSensorDataCollectionStatus", "GetIGpuInfoValuesJSON", "GetDGpuInfoValuesJSON", "GetCpuPowerValuesJSON", "GetPrimeState", "TccdVersion", "DeviceHasAquaris", "WebcamSWAvailable", "GetWebcamSWStatus", "GetIGpuAvailable", "GetDGpuAvailable"},
	1: {"GetActiveProfileJSON", "GetCustomProfilesJSON", "GetDefaultProfilesJSON", "GetProfilesJSON", "GetDefaultValuesProfileJSON", "ODMPowerLimitsJSON", "ODMProfilesAvailable"},
	2: {"GetFanDataJSON", "GetFansMinSpeed", "GetFansOffAvailable", "FanHwmonAvailable", "GetSensorDataCollectionStatus"},
	3: {"GetIGpuInfoValuesJSON", "GetDGpuInfoValuesJSON", "GetIGpuAvailable", "GetDGpuAvailable", "GetNVIDIAPowerCTRLDefaultPowerLimit", "GetNVIDIAPowerCTRLMaxPowerLimit", "GetNVIDIAPowerCTRLAvailable", "GetCpuPowerValuesJSON", "GetIsUnsupportedConfigurableTGPDevice", "GetPrimeState", "GetDGpuD0Metrics"},
	4: {"GetDisplayModesJSON", "GetForceYUV420OutputSwitchAvailable", "GetWebcamSWStatus", "WebcamSWAvailable", "GetIsX11"},
	5: {"GetSettingsJSON", "GetChargingProfilesAvailable", "GetCurrentChargingProfile", "GetChargingPrioritiesAvailable", "GetCurrentChargingPriority", "GetChargeStartAvailableThresholds", "GetChargeEndAvailableThresholds", "GetChargeType", "GetChargeStartThreshold", "GetChargeEndThreshold", "GetFnLockSupported", "GetFnLockStatus", "GetKeyboardStatesJSON", "GetLightbarStatesJSON"},
	6: {"GetKeyboardCapabilitiesJSON", "GetLightbarCapabilitiesJSON", "GetKeyboardStatesJSON", "GetLightbarStatesJSON"},
}

// screenErrorLines renders the stored error messages for the methods that
// belong to the current screen, or "" when there are none.
func screenErrorLines(m *Model) string {
	var lines []string
	for _, method := range screenMethods[m.screen] {
		if msg := m.snapshot.Errors[method]; msg != "" {
			lines = append(lines, fmt.Sprintf("%s: %s", method, msg))
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return styleErr.Render("Errors — " + strings.Join(lines, "; "))
}

// profileDetailsLines renders a profile's optional sub-fields, marking each
// missing group "(not set)" so a nil pointer never panics.
func profileDetailsLines(p models.Profile) string {
	var b strings.Builder
	if p.CPU != nil {
		b.WriteString(kv("CPU governor", p.CPU.Governor))
		b.WriteString("\n")
		b.WriteString(kv("CPU online cores", fmt.Sprintf("%d", p.CPU.OnlineCores)))
		b.WriteString("\n")
		b.WriteString(kv("CPU freq min", formatFreqGHz(p.CPU.ScalingMinFrequency)))
		b.WriteString("\n")
		b.WriteString(kv("CPU freq max", formatScalingMax(p.CPU.ScalingMaxFrequency)))
		b.WriteString("\n")
	} else {
		b.WriteString(kv("CPU", "(not set)"))
		b.WriteString("\n")
	}
	if p.Display != nil {
		b.WriteString(kv("Display brightness", fmt.Sprintf("%.1f%%", p.Display.Brightness)))
		b.WriteString("\n")
	} else {
		b.WriteString(kv("Display", "(not set)"))
		b.WriteString("\n")
	}
	if p.Webcam != nil {
		b.WriteString(kv("Webcam status", boolStr(p.Webcam.Status)))
		b.WriteString("\n")
		b.WriteString(kv("Webcam useStatus", boolStr(p.Webcam.UseStatus)))
		b.WriteString("\n")
	} else {
		b.WriteString(kv("Webcam", "(not set)"))
		b.WriteString("\n")
	}
	if p.Fan != nil {
		b.WriteString(kv("Fan control", boolStr(p.Fan.UseControl)))
		b.WriteString("\n")
		if len(p.Fan.CustomFanCurve.TableCPU) > 0 {
			b.WriteString(kv("Fan curve points", fmt.Sprintf("%d (CPU)", len(p.Fan.CustomFanCurve.TableCPU))))
			b.WriteString("\n")
		}
	} else {
		b.WriteString(kv("Fan", "(not set)"))
		b.WriteString("\n")
	}
	if p.ODMProfile != nil && p.ODMProfile.Name != "" {
		b.WriteString(kv("ODM profile", p.ODMProfile.Name))
		b.WriteString("\n")
	}
	if p.ODMPowerLimits != nil && len(p.ODMPowerLimits.TdpValues) > 0 {
		b.WriteString(kv("ODM power limits", tdpListStr(p.ODMPowerLimits.TdpValues)))
		b.WriteString("\n")
	}
	if p.NvidiaPowerCtrl != nil {
		off := p.NvidiaPowerCtrl.CTGPOffset
		if off == -1 {
			b.WriteString(kv("NVIDIA PowerCTRL offset", "max"))
		} else {
			b.WriteString(kv("NVIDIA PowerCTRL offset", fmt.Sprintf("%.1f W", off)))
		}
		b.WriteString("\n")
	}
	return b.String()
}

// fanChartRow renders one fan as a speed bar (0-100 duty scale) plus temp.
// A value below zero means the daemon does not report it ("n/a").
func fanChartRow(label string, speed, temp float64) string {
	const width = 20
	speedStr := "n/a"
	bar := strings.Repeat(".", width)
	if speed >= 0 {
		speedStr = fmt.Sprintf("%.0f%%", speed)
		n := int(speed)
		if n > width {
			n = width
		}
		if n < 0 {
			n = 0
		}
		bar = strings.Repeat("#", n) + strings.Repeat(".", width-n)
	}
	tempStr := "n/a"
	if temp >= 0 {
		tempStr = fmt.Sprintf("%.1f C", temp)
	}
	return fmt.Sprintf("%-5s [%s]  %5s  %s", label, bar, speedStr, tempStr)
}

// modeMatches reports whether two display modes are equal across all three
// IDisplayMode fields (refresh rates, x and y resolution).
func modeMatches(a, b models.DisplayMode) bool {
	if a.XResolution != b.XResolution || a.YResolution != b.YResolution {
		return false
	}
	if len(a.RefreshRates) != len(b.RefreshRates) {
		return false
	}
	for i := range a.RefreshRates {
		if a.RefreshRates[i] != b.RefreshRates[i] {
			return false
		}
	}
	return true
}

func refreshRatesStr(rates []float64) string {
	if len(rates) == 0 {
		return "(none)"
	}
	parts := make([]string, len(rates))
	for i, r := range rates {
		parts[i] = fmt.Sprintf("%.0f", r)
	}
	return strings.Join(parts, "/") + " Hz"
}

func profileNames(ps []models.Profile) []string {
	out := make([]string, len(ps))
	for i, p := range ps {
		n := p.Name
		if n == "" {
			n = "(unnamed)"
		}
		out[i] = n
	}
	return out
}
