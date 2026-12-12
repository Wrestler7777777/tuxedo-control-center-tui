package tui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/tuxedocomputers/tuxedo-control-center/tui/internal/models"
)

var (
	styleTitle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFD700"))
	styleHead   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#87CEFA"))
	styleKey    = lipgloss.NewStyle().Foreground(lipgloss.Color("#AAAAAA"))
	styleVal    = lipgloss.NewStyle().Foreground(lipgloss.Color("#EAEAEA"))
	styleDim    = lipgloss.NewStyle().Foreground(lipgloss.Color("#666666"))
	styleErr    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FF5555"))
	styleGood   = lipgloss.NewStyle().Foreground(lipgloss.Color("#55DD55"))
	styleTab    = lipgloss.NewStyle().Padding(0, 1).Foreground(lipgloss.Color("#AAAAAA"))
	styleTabOn  = lipgloss.NewStyle().Bold(true).Padding(0, 1).Background(lipgloss.Color("#1F3A5F")).Foreground(lipgloss.Color("#FFFFFF"))
	styleBanner = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#111111")).Background(lipgloss.Color("#EE9900")).Padding(0, 1)
	stylePending = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#111111")).Background(lipgloss.Color("#FFC300")).Padding(0, 1)
	styleFocus   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#111111")).Background(lipgloss.Color("#7FD7FF"))
)

func render(m *Model) string {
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
	if m.editing {
		b.WriteString(styleDim.Render(editHints(m)))
	} else if m.popup != popupNone {
		b.WriteString(styleDim.Render("q quit   " + popupHints(m)))
	} else if m.writes {
		hints := perScreenHints(m.screen)
		if hints != "" {
			b.WriteString(styleDim.Render("< > / h l navigate   1-7 jump   q quit   " + hints))
		} else {
			b.WriteString(styleDim.Render("< > / h l navigate   1-7 jump   q quit"))
		}
	} else {
		b.WriteString(styleDim.Render("< > / h l navigate   1-7 jump   q quit"))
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
	case 0:
		return screenDashboard(m)
	case 1:
		return screenProfiles(m)
	case 2:
		return screenFans(m)
	case 3:
		return screenGPU(m)
	case 4:
		return screenDisplays(m)
	case 5:
		return screenSettings(m)
	case 6:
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
	b.WriteString(kv("Device", s.DeviceName)); b.WriteString("\n")
	b.WriteString(kv("Daemon version", s.TccdVersion)); b.WriteString("\n")
	b.WriteString(kv("Prime", s.PrimeState)); b.WriteString("\n")
	b.WriteString(kv("CPU power", fmt.Sprintf("%.1f W", s.CpuPower.PowerDraw))); b.WriteString("\n")
	b.WriteString(kv("iGPU", fmt.Sprintf("temp %.1f deg  core %.0f MHz  %.1f W", s.IIGpuInfo.Temp, s.IIGpuInfo.CoreFrequency, s.IIGpuInfo.PowerDraw)))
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
	b.WriteString(kv("iGPU", fmt.Sprintf("temp %.1f C  core %.0f MHz  %.1f W", s.IGpuInfo.Temp, s.IGpuInfo.CoreFrequency, s.IGpuInfo.PowerDraw)))
	b.WriteString(kv("dGPU", fmt.Sprintf("core %.0f/%.0f MHz  power %.1f W  limit %.1f W", s.DGpuInfo.CoreFrequency, s.DGpuInfo.MaxCoreFrequency, s.DGpuInfo.PowerDraw, s.DGpuInfo.MaxPowerLimit)))
	b.WriteString("\n")
	b.WriteString(kv("CPU fan", fmt.Sprintf("%.1f RPM @ %.1f C", s.FanData.CPU.Speed.Data, s.FanData.CPU.Temp.Data))); b.WriteString("\n")
	b.WriteString(kv("GPU1 fan", fmt.Sprintf("%.1f RPM @ %.1f C", s.FanData.GPU1.Speed.Data, s.FanData.GPU1.Temp.Data))); b.WriteString("\n")
	b.WriteString(kv("GPU2 fan", fmt.Sprintf("%.1f RPM @ %.1f C", s.FanData.GPU2.Speed.Data, s.FanData.GPU2.Temp.Data))); b.WriteString("\n")
	if s.ActiveProfile.Name != "" {
		b.WriteString(kv("Active profile", s.ActiveProfile.Name)); b.WriteString("\n")
		b.WriteString(profileDetailsLines(s.ActiveProfile))
	}
	b.WriteString(kv("Charge type", string(s.ChargeType))); b.WriteString("\n")
	b.WriteString(kv("Charge start/end", fmt.Sprintf("%d%% / %d%%", s.ChargeStartThreshold, s.ChargeEndThreshold))); b.WriteString("\n")
	if s.TuxedoWmiAvailable {
		b.WriteString(kv("WMI", "available")); b.WriteString("\n")
	}
	if s.HasAquaris {
		b.WriteString(kv("Aquaris", "detected")); b.WriteString("\n")
	}
	return b.String()
}

// renderProfileRow renders one profile list row with the cursor and the
// active marker.
func renderProfileRow(m *Model, idx int, p models.Profile) string {
	active := p.Name != "" && p.Name == m.snapshot.ActiveProfile.Name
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
		b.WriteString(kv("Active profile", s.ActiveProfile.Name)); b.WriteString("\n\n")
	}
	b.WriteString(styleDim.Render("Custom profiles:")); b.WriteString("\n")
	idx := 0
	for _, p := range s.CustomProfiles {
		b.WriteString(renderProfileRow(m, idx, p)); b.WriteString("\n")
		idx++
	}
	if len(s.CustomProfiles) == 0 {
		b.WriteString(styleDim.Render("  (none)")); b.WriteString("\n")
	}
	b.WriteString(styleDim.Render("\nDefault profiles:")); b.WriteString("\n")
	for _, p := range s.DefaultProfiles {
		b.WriteString(renderProfileRow(m, idx, p)); b.WriteString("\n")
		idx++
	}
	if len(s.DefaultProfiles) == 0 {
		b.WriteString(styleDim.Render("  (none)")); b.WriteString("\n")
	}
	if len(s.ODMProfilesAvail) > 0 {
		b.WriteString(styleDim.Render("\nODM profiles available:")); b.WriteString("\n")
		b.WriteString(styleVal.Render("  " + strings.Join(s.ODMProfilesAvail, ", "))); b.WriteString("\n")
	}
	if s.ActiveProfile.Name != "" {
		b.WriteString("\n")
		b.WriteString(styleHead.Render("Active profile details:")); b.WriteString("\n")
		a := s.ActiveProfile
		b.WriteString(kv("CPU governor", a.CPU.Governor)); b.WriteString("\n")
		b.WriteString(kv("CPU online cores", fmt.Sprintf("%d", a.CPU.OnlineCores))); b.WriteString("\n")
		b.WriteString(kv("CPU freq min", fmt.Sprintf("%.0f", a.CPU.ScalingMinFrequency))); b.WriteString("\n")
		b.WriteString(kv("CPU freq max", formatScalingMax(a.CPU.ScalingMaxFrequency))); b.WriteString("\n")
		b.WriteString(kv("Display brightness", fmt.Sprintf("%.1f", a.Display.Brightness))); b.WriteString("\n")
		b.WriteString(kv("Display resolution", fmt.Sprintf("%dx%d", a.Display.XResolution, a.Display.YResolution))); b.WriteString("\n")
		b.WriteString(kv("Fan control", boolStr(a.Fan.UseControl))); b.WriteString("\n")
		if len(a.Fan.CustomFanCurve.TableCPU) > 0 {
			b.WriteString(kv("Fan curve points", fmt.Sprintf("%d (CPU)", len(a.Fan.CustomFanCurve.TableCPU)))); b.WriteString("\n")
		}
		if a.ODMProfile.Name != "" {
			b.WriteString(kv("ODM profile", a.ODMProfile.Name)); b.WriteString("\n")
		}
		if len(a.ODMPowerLimits.TdpValues) > 0 {
			b.WriteString(kv("ODM power limits", fmt.Sprintf("%v", a.ODMPowerLimits.TdpValues))); b.WriteString("\n")
		}
	}
	return b.String()
}

func screenFans(m *Model) string {
	s := m.snapshot
	var b strings.Builder
	b.WriteString(styleHead.Render("Fans & Sensors"))
	b.WriteString("\n\n")
	b.WriteString(kv("hwmon available", boolStr(s.FanHwmonAvailable))); b.WriteString("\n")
	b.WriteString(kv("Min fan speed (RPM)", fmt.Sprintf("%d", s.FanMinSpeed))); b.WriteString("\n")
	b.WriteString(kv("Fans off available", boolStr(s.FansOffAvailable))); b.WriteString("\n")
	b.WriteString(kv("Sensor data collection (always on)", boolStr(s.SensorDataStatus))); b.WriteString("\n")
	b.WriteString(kv("CPU fan", fmt.Sprintf("%.1f RPM @ %.1f C", s.FanData.CPU.Speed.Data, s.FanData.CPU.Temp.Data))); b.WriteString("\n")
	b.WriteString(kv("GPU1 fan", fmt.Sprintf("%.1f RPM @ %.1f C", s.FanData.GPU1.Speed.Data, s.FanData.GPU1.Temp.Data))); b.WriteString("\n")
	b.WriteString(kv("GPU2 fan", fmt.Sprintf("%.1f RPM @ %.1f C", s.FanData.GPU2.Speed.Data, s.FanData.GPU2.Temp.Data))); b.WriteString("\n")
	return b.String()
}

func screenGPU(m *Model) string {
	s := m.snapshot
	var b strings.Builder
	b.WriteString(styleHead.Render("GPU & Power"))
	b.WriteString("\n\n")
	b.WriteString(kv("Prime state", s.PrimeState)); b.WriteString("\n")
	b.WriteString(kv("iGPU available", fmt.Sprintf("%d", s.IIGpuAvailable))); b.WriteString("\n")
	b.WriteString(kv("dGPU available", fmt.Sprintf("%d", s.DGpuAvailable))); b.WriteString("\n")
	b.WriteString(kv("iGPU vendor", s.IIGpuInfo.Vendor)); b.WriteString("\n")
	b.WriteString(kv("iGPU temp", fmt.Sprintf("%.1f C", s.IIGpuInfo.Temp))); b.WriteString("\n")
	b.WriteString(kv("iGPU core/MHz", fmt.Sprintf("%.0f / %.0f", s.IIGpuInfo.CoreFrequency, s.IIGpuInfo.MaxCoreFrequency))); b.WriteString("\n")
	b.WriteString(kv("iGPU power draw", fmt.Sprintf("%.1f W", s.IIGpuInfo.PowerDraw))); b.WriteString("\n")
	b.WriteString(kv("dGPU core/MHz", fmt.Sprintf("%.0f / %.0f", s.DGpuInfo.CoreFrequency, s.DGpuInfo.MaxCoreFrequency))); b.WriteString("\n")
	b.WriteString(kv("dGPU power draw", fmt.Sprintf("%.1f W", s.DGpuInfo.PowerDraw))); b.WriteString("\n")
	b.WriteString(kv("dGPU max power limit", fmt.Sprintf("%.1f W", s.DGpuInfo.MaxPowerLimit))); b.WriteString("\n")
	b.WriteString(kv("dGPU enforced limit", fmt.Sprintf("%.1f W", s.DGpuInfo.EnforcedPowerLimit))); b.WriteString("\n")
	b.WriteString(kv("dGPU D0 metrics", boolStr(s.DGpuD0Metrics))); b.WriteString("\n")
	b.WriteString(kv("CPU power draw", fmt.Sprintf("%.1f W", s.CpuPower.PowerDraw))); b.WriteString("\n")
	if s.CpuPower.MaxPowerLimit != nil {
		b.WriteString(kv("CPU max power limit", fmt.Sprintf("%.1f W", *s.CpuPower.MaxPowerLimit))); b.WriteString("\n")
	}
	b.WriteString(kv("NVIDIA PowerCTRL available", boolStr(s.NvidiaAvailable))); b.WriteString("\n")
	b.WriteString(kv("NVIDIA default limit", fmt.Sprintf("%d W", s.NvidiaDefLimit))); b.WriteString("\n")
	b.WriteString(kv("NVIDIA max limit", fmt.Sprintf("%d W", s.NvidiaMaxLimit))); b.WriteString("\n")
	b.WriteString(kv("Unsupported configurable TGP", boolStr(s.UnsupportedTGP))); b.WriteString("\n")
	return b.String()
}

func screenDisplays(m *Model) string {
	s := m.snapshot
	var b strings.Builder
	b.WriteString(styleHead.Render("Displays"))
	b.WriteString("\n\n")
	b.WriteString(kv("X11 session", boolStr(s.IsX11 > 0))); b.WriteString("\n")
	b.WriteString(kv("Force YUV420 switch available", boolStr(s.ForceYUV420Avail))); b.WriteString("\n")
	b.WriteString(kv("Webcam SW available", boolStr(s.WebcamSWAvailable))); b.WriteString("\n")
	b.WriteString(kv("Webcam SW status", boolStr(s.WebcamSWStatus))); b.WriteString("\n")
	if s.ActiveProfile.Display.Brightness > 0 || s.ActiveProfile.Display.RefreshRate > 0 {
		b.WriteString("\n")
		b.WriteString(styleHead.Render("Active display settings:")); b.WriteString("\n")
		b.WriteString(kv("Brightness", fmt.Sprintf("%.1f", s.ActiveProfile.Display.Brightness))); b.WriteString("\n")
		b.WriteString(kv("Refresh rate", fmt.Sprintf("%.1f Hz", s.ActiveProfile.Display.RefreshRate))); b.WriteString("\n")
		b.WriteString(kv("Resolution", fmt.Sprintf("%dx%d", s.ActiveProfile.Display.XResolution, s.ActiveProfile.Display.YResolution))); b.WriteString("\n")
	}
	return b.String()
}

func screenSettings(m *Model) string {
	s := m.snapshot
	set := s.Settings
	var b strings.Builder
	b.WriteString(styleHead.Render("Settings & Charging"))
	b.WriteString("\n\n")
	b.WriteString(kv("Fahrenheit", boolStr(set.Fahrenheit))); b.WriteString("\n")
	b.WriteString(kv("State map AC", set.StateMap.PowerAC)); b.WriteString("\n")
	b.WriteString(kv("State map BAT", set.StateMap.PowerBAT)); b.WriteString("\n")
	if set.ShutdownTime != nil {
		b.WriteString(kv("Shutdown time", *set.ShutdownTime)); b.WriteString("\n")
	}
	b.WriteString(kv("CPU settings enabled", boolStr(set.CPUSettingsEnabled))); b.WriteString("\n")
	b.WriteString(kv("Fan control enabled", boolStr(set.FanControlEnabled))); b.WriteString("\n")
	b.WriteString(kv("Keyboard backlight control", boolStr(set.KeyboardBacklightEnabled))); b.WriteString("\n")
	b.WriteString(kv("Charging profile", stringOr(set.ChargingProfile, "(none)"))); b.WriteString("\n")
	b.WriteString(kv("Charging priority", stringOr(set.ChargingPriority, "(none)"))); b.WriteString("\n")
	b.WriteString(kv("Current charging profile", s.CurrentChargingProf)); b.WriteString("\n")
	b.WriteString(kv("Current charging priority", s.CurrentChargingPrio)); b.WriteString("\n")
	if len(s.ChargingProfiles) > 0 {
		b.WriteString(kv("Charging profiles available", strings.Join(s.ChargingProfiles, ", "))); b.WriteString("\n")
	}
	if len(s.ChargingPriorities) > 0 {
		b.WriteString(kv("Charging priorities available", strings.Join(s.ChargingPriorities, ", "))); b.WriteString("\n")
	}
	b.WriteString(kv("Charge start threshold", fmt.Sprintf("%d%%", s.ChargeStartThreshold))); b.WriteString("\n")
	b.WriteString(kv("Charge end threshold", fmt.Sprintf("%d%%", s.ChargeEndThreshold))); b.WriteString("\n")
	if len(s.ChargeStartAvailable) > 0 {
		b.WriteString(kv("Charge start available", intSliceStr(s.ChargeStartAvailable))); b.WriteString("\n")
	}
	if len(s.ChargeEndAvailable) > 0 {
		b.WriteString(kv("Charge end available", intSliceStr(s.ChargeEndAvailable))); b.WriteString("\n")
	}
	b.WriteString(kv("Charge type", string(s.ChargeType))); b.WriteString("\n")
	b.WriteString(kv("Fn Lock supported", boolStr(s.FnLockSupported))); b.WriteString("\n")
	b.WriteString(kv("Fn Lock status", boolStr(s.FnLockStatus))); b.WriteString("\n")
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
	b.WriteString(styleHead.Render("Keyboard capabilities:")); b.WriteString("\n")
	b.WriteString(kv("Zones", fmt.Sprintf("%d", s.KeyboardCaps.Zones))); b.WriteString("\n")
	b.WriteString(kv("Max brightness", fmt.Sprintf("%.1f", s.KeyboardCaps.MaxBrightness))); b.WriteString("\n")
	if len(s.KeyboardCaps.Modes) > 0 {
		modes := make([]string, len(s.KeyboardCaps.Modes))
		for i, md := range s.KeyboardCaps.Modes {
			modes[i] = fmt.Sprintf("%d", md)
		}
		b.WriteString(kv("Modes", strings.Join(modes, ", ")))
		b.WriteString("\n")
	}
	if s.KeyboardCaps.MaxRed != nil {
		b.WriteString(kv("Max red", fmt.Sprintf("%.1f", *s.KeyboardCaps.MaxRed))); b.WriteString("\n")
	}
	if m.editing && !m.editLightbar {
		b.WriteString("\n")
		b.WriteString(styleHead.Render("Keyboard states:")); b.WriteString("\n")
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
	b.WriteString(styleHead.Render("Lightbar capabilities:")); b.WriteString("\n")
	b.WriteString(kv("Max brightness", fmt.Sprintf("%.1f", s.LightbarCaps.MaxBrightness))); b.WriteString("\n")
	b.WriteString(kv("Max red", fmt.Sprintf("%.1f", s.LightbarCaps.MaxRed))); b.WriteString("\n")
	b.WriteString(kv("Max green", fmt.Sprintf("%.1f", s.LightbarCaps.MaxGreen))); b.WriteString("\n")
	b.WriteString(kv("Max blue", fmt.Sprintf("%.1f", s.LightbarCaps.MaxBlue))); b.WriteString("\n")
	if m.editing && m.editLightbar && m.editLbScratch != nil {
		b.WriteString("\n")
		b.WriteString(styleHead.Render("Lightbar state:")); b.WriteString("\n")
		b.WriteString(kv("Brightness", fmt.Sprintf("%.1f", s.LightbarStates.Brightness))); b.WriteString("\n")
		b.WriteString(kv("R/G/B", fmt.Sprintf("%.1f / %.1f / %.1f", s.LightbarStates.Red, s.LightbarStates.Green, s.LightbarStates.Blue))); b.WriteString("\n")
	}
	return b.String()
}
