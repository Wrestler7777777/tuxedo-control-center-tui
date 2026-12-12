# TUXEDO Control Center — Go TUI Design

Status: implemented. This document was the original design contract; `REQUIREMENTS.md` is
the authoritative daemon surface and `REMAINING-WORK.md` tracks remaining gaps.

## Goal

Add a new, **separate** terminal UI for TUXEDO laptop control, living alongside the
existing Electron/Angular GUI. The TUI talks to the same local daemon. The Electron GUI is
not modified, removed, or replaced.

## Non-goals

- Not a replacement for the Electron GUI; both ship and run independently.
- No reuse of Angular components, SCSS, or TypeScript code. The Go app is self-contained.
- No reimplementation of the daemon (the Node `tccd` service is untouched).
- No shared components/state with the GUI. Each app is a read-and-write client of the
  D-Bus API.

## Target stack and repo layout

New top-level module: `tui/` (Go module, e.g. `github.com/tuxedocomputers/tuxedo-control-center/tui`).

```
tui/
  go.mod
  cmd/tcc-tui/main.go        # entry point
  internal/dbus/             # daemon client (godbus/dbus or godbus/dbus/v5)
  internal/models/           # Go structs mirroring D-Bus JSON payloads
  internal/tui/              # Bubble Tea screens and update loop
  docs/                      # (optional) screenshots, notes
```

Dependencies: `github.com/charmbracelet/bubbletea` (TUI framework), `github.com/charmbracelet/
lipgloss` (styling), and a Go D-Bus binding (`godbus/dbus` is the most battle-tested). No Go
native dependencies beyond the D-Bus library (pure Go).

## Daemon interface (unchanged, reused as-is)

- D-Bus well-known name: `com.tuxedocomputers.tccd`
- Object path: `/com/tuxedocomputers/tccd`
- 62 daemon methods — 50 read-only getters (majority `GetXxxJSON`/`GetXxx` returning a
  JSON string or simple scalar) and 12 writers — plus the `ModeReapplyPendingChanged` signal. Full signatures live in
  `src/service-app/classes/TccDBusInterface.ts` (`configureMembers`) and are the authoritative
  contract; the Go client must mirror them field-for-field.

Representative read-only methods (Phase 1):

| Method | Signature | Returns |
|---|---|---|
| `TccdVersion` | out `s` | daemon version |
| `GetDeviceName` | out `s` | device name |
| `DeviceHasAquaris` | out `b` | aquaris feature flag |
| `GetDisplayModesJSON` | out `s` | display modes JSON |
| `GetIsX11` | out `i` | X11 flag |
| `FanHwmonAvailable` / `TuxedoWmiAvailable` | out `b` | availability flags |
| `GetFanDataJSON` | out `s` | fan/temp data JSON |
| `GetWebcamSWStatus` | out `b` | webcam status |
| `GetIGpuInfoValuesJSON` / `GetDGpuInfoValuesJSON` | out `s` | GPU info JSON |
| `GetIGpuAvailable` / `GetDGpuAvailable` | out `i` | availability |
| `GetPrimeState` | out `s` | PRIME state |
| `GetCpuPowerValuesJSON` | out `s` | CPU power JSON |
| `GetActiveProfileJSON` | out `s` | active profile JSON |
| `GetProfilesJSON` / `GetCustomProfilesJSON` / `GetDefaultProfilesJSON` / `GetDefaultValuesProfileJSON` | out `s` | profiles JSON |
| `GetSettingsJSON` | out `s` | settings JSON |
| `ODMProfilesAvailable` / `ODMPowerLimitsJSON` | out `as` / `s` | ODM data |
| `GetKeyboardCapabilitiesJSON` / `GetLightbarCapabilitiesJSON` | out `s` | capability JSON |
| `GetKeyboardStatesJSON` / `GetLightbarStatesJSON` | out `s` | keyboard/lightbar state JSON |
| `GetFansMinSpeed` | out `i` | min fan speed |
| `GetFansOffAvailable` | out `b` | fan-off availability |
| `GetChargingProfilesAvailable` / `GetCurrentChargingProfile` | out `s` | charging profile |
| `GetChargingPrioritiesAvailable` / `GetCurrentChargingPriority` | out `s` | charging priority |
| `GetChargeStartAvailableThresholds` / `GetChargeEndAvailableThresholds` | out `s` | thresholds JSON |
| `GetChargeStartThreshold` / `GetChargeEndThreshold` | out `i` | thresholds |
| `GetChargeType` | out `s` | charge type |
| `GetFnLockSupported` / `GetFnLockStatus` | out `b` | Fn-lock |
| `GetSensorDataCollectionStatus` | out `b` | collection status |
| `GetDGpuD0Metrics` | out `b` | DGPU D0 metrics |
| `GetNVIDIAPowerCTRLDefaultPowerLimit` / `GetNVIDIAPowerCTRLMaxPowerLimit` | out `i` | power limits |
| `GetNVIDIAPowerCTRLAvailable` | out `b` | NVIDIA PowerCTRL |
| `GetIsUnsupportedConfigurableTGPDevice` | out `b` | device flag |
| `dbusAvailable` | out `b` | daemon reachable |

Representative write methods (Phase 2+, interactive):

| Method | Signature | Purpose |
|---|---|---|
| `SetTempProfile` / `SetTempProfileById` | in `s`, out `b` | apply temp profile |
| `SetKeyboardStatesJSON` / `SetLightbarStatesJSON` | in `s`, out `b` | set keyboard/lightbar state |
| `SetChargingProfile` / `SetChargingPriority` | in `s`, out `b` | set charging mode |
| `SetChargeStartThreshold` / `SetChargeEndThreshold` | in `i`, out `b` | set thresholds |
| `SetChargeType` | in `s`, out `b` | set charge type |
| `SetFnLockStatus` | in `b` | toggle Fn-lock |
| `SetSensorDataCollectionStatus` | in `b` | toggle telemetry collection |
| `SetDGpuD0Metrics` | in `b` | toggle DGPU D0 metrics |

One signal, `ModeReapplyPendingChanged` (`b`), surfaces events from the daemon; the TUI
should subscribe to it in Phase 2+.

## Models (Go, new — mirroring the TypeScript models)

The TypeScript models in `src/common/models/` are **not** imported. The Go app defines its
own structs:

- `Profile` (`TccProfile`) — JSON shape mirrors the Angular `Profile` model: name, id,
  bios profile, fan curve, temp, charging, display, GPU settings.
- `Settings` (`TccSettings`) — general app settings JSON.
- `FanData` (`IFanTempData` / `IFanDataInputs`) — fan speed/max/temp/pwm + labels.
- GPU/power info — iGPU/dGPU info value JSON (name, cap, limits), CPU power values JSON.
- Display modes JSON — list of modes with width/height/refresh.
- Keyboard/lightbar capabilities and state JSON.

All JSON payloads arrive as a single string argument from the daemon; the client unmarshals
into Go structs. No daemon changes are required.

## TUI architecture

- **Bubble Tea** as the framework; one `tea.Model` per screen, with a root model owning the
  active screen and a simple tab/keymap router (left/right to switch, `q`/`Ctrl-C` to quit).
- **Screen-state owner** — a single `state` struct holding the latest profile/fan/settings/
  GPU/charging snapshot. A background ticker refreshes it at a configurable interval
  (default ~1s for fan/status, ~5s for profiles — matching the GUI's `updateInterval` cadence).
  Screens render from this snapshot; they do not each poll.
- **D-Bus client** — a `Client` struct wrapping a connection to the well-known name.
  Constructs one-shot calls per method. Reconnects on failure; exposes a `Healthy()` flag
  that the dashboard shows when the daemon is unreachable.
- **Phase 1 (read-only)** — dashboard and info screens only; no state writes.
- **Phase 2** — interactive profile/fan/charging/keyboard/lightbar controls, wired to the
  write methods and confirmed via `out 'b'` acknowledgement.
- **Phase 3** — Fn-lock, telemetry collection, DGPU D0 metrics toggles.

### Screen sketch (Phase 1)

1. **Dashboard** — device name, daemon version, health, active profile name, fan speed/temp,
   PRIME state, iGPU/dGPU availability, charging profile + thresholds.
2. **Profiles** — list of active/custom/default profiles, with the active one highlighted
   and full JSON view on `Enter`.
3. **Fans & Sensors** — fan data (speed/max/temp/pwm), min speed, off-available flag.
4. **GPU & Power** — iGPU/dGPU info, CPU power, PRIME state, NVIDIA PowerCTRL limits/status.
5. **Displays** — display modes list (width/height/refresh), device name, Aquaris flag.
6. **Settings & Charging** — settings JSON, charging profile/priority/thresholds.
7. **Keyboard & Lightbar** — capabilities + current states.

### Rendering and refresh

- Bubble Tea standard tick-based update; a `time.After`/`tea.Tick` driver drives periodic
  D-Bus refresh rather than a busy loop.
- All read-only rendering is purely presentational; no screen-local timers (the GUI's
  component-level `setInterval`s do not carry over).

## Build and packaging (Phase 1)

- `tui/` is its own Go module; built with `make tui`. Output: `bin/tcc-tui` binary.
- No Go dependency on the Node daemon; the binary talks to `tccd` over the system D-Bus.
- Static binary; no install scripts yet. Opt-in build via `make tui` (not built by default alongside the GUI). No systemd user unit /
  auto-start at login — TUI is a foreground app. No npm/Electron wiring.
- Auto-start of the daemon: assume `tccd` is running; surface a "daemon not available" banner
  with retry rather than spawn.
- In-tree `tui/` directory (not a separate repo).

## Deliverable sequence (after approval)

1. `tui/go.mod` + `tui/cmd/tcc-tui/main.go` + D-Bus client + models.
2. Dashboard + screens (Phase 1).
3. Refresh loop + health banner.
4. Phase 2 controls (write support in the default build).
