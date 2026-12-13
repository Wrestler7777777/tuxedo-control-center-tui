# TUXEDO Control Center — TUI Requirements

Status: requirements contract. The Go TUI is implemented; remaining gaps and hardware
verification status are tracked in `REMAINING-WORK.md`. This document is the contract for
what the Go TUI should look like and which daemon functions it must expose.
It supersedes the "representative" subset in `DESIGN.md`: this file enumerates the **full**
daemon surface, not just the Phase 1 representative methods.

## Purpose and scope

Add a separate terminal UI for TUXEDO laptop control, living alongside the existing
Electron/Angular GUI at `tuxedo-control-center/`. The TUI is a read-and-write client of the
same local daemon (`tccd`, Node.js). The Electron GUI is not modified, removed, or replaced.

In scope:
- Every method registered on the daemon's `TccDBusInterface` (getters, writers, signal).
- A Bubble Tea terminal application that renders that state and, where permitted, writes back.
- All displays/screens and their layout, organized logically by functional area.

Out of scope:
- No daemon changes. The daemon is an unchanged contract.
- No Angular/TypeScript/SCSS code reuse. The Go app is self-contained.
- No shared state with the GUI.
- No packaging into `dist/` yet (Phase 1: plain binary).

## Daemon access and transport

- D-Bus well-known name: `com.tuxedocomputers.tccd`
- Object path: `/com/tuxedocomputers/tccd`
- Method calls are one-shot; no streaming subscriptions except the `ModeReapplyPendingChanged` signal.
- Scalar outs are registered with D-Bus signature types; JSON-bearing methods return a single string argument that the client unmarshals.
- Client must mirror the Go-side signatures faithfully (including the odd `out 'i'` for the two `GetCharge*Threshold` getters, typed `i` in D-Bus but `Promise<number>` in TS).
- Daemon is assumed to be running and reachable. The TUI must **not** spawn/start the daemon. When unreachable, surface a "daemon not available" banner with retry, driven by `dbusAvailable` returning false.
- Refresh cadence: ~1s for fan/status/top-level state; ~5s for profiles. All read-only rendering is presentational; no screen-local timers.

## Daemon surface — read-only getters

### Device identity and availability
- `dbusAvailable() -> bool` — daemon reachable; drives banner.
- `GetDeviceName() -> string`
- `DeviceHasAquaris() -> bool`
- `TuxedoWmiAvailable() -> bool`
- `FanHwmonAvailable() -> bool`
- `WebcamSWAvailable() -> bool`
- `TccdVersion() -> string`
- `GetIsX11() -> int` (truthy/falsy)
- `GetSensorDataCollectionStatus() -> bool` — sensor collection active; can be written via SetSensorDataCollectionStatus.

### Displays
- `GetDisplayModesJSON() -> JSON string` → `IDisplayFreqRes[]`. Each entry: `displayName`, `activeMode` (an `IDisplayMode`, also present in `displayModes[]`), `displayModes[]` where each mode has `refreshRates: number[]`, `xResolution: number`, `yResolution: number`.
- `GetForceYUV420OutputSwitchAvailable() -> bool` — yuv420 output switch availability (display-related).

### GPU
- `GetIGpuInfoValuesJSON() -> JSON` → `IiGpuInfo` { temp, coreFrequency, maxCoreFrequency, powerDraw, vendor } (mirror `src/common/models/TccGpuValues.ts` exactly)
- `GetDGpuInfoValuesJSON() -> JSON` → `IdGpuInfo` { coreFrequency, maxCoreFrequency, powerDraw, maxPowerLimit, enforcedPowerLimit, d0MetricsUsage? }
- `GetIGpuAvailable() -> int`
- `GetDGpuAvailable() -> int`
- `GetPrimeState() -> string` — DRI_PRIME / PRIME state (e.g. integrated/mixed/nvidia).
- `GetNVIDIAPowerCTRLAvailable() -> bool`
- `GetNVIDIAPowerCTRLMaxPowerLimit() -> int` (W)
- `GetNVIDIAPowerCTRLDefaultPowerLimit() -> int` (W)
- `GetIsUnsupportedConfigurableTGPDevice() -> bool`

### CPU and power
- `GetCpuPowerValuesJSON() -> JSON` → `ICpuPower { powerDraw: number, maxPowerLimit?: number }`
- `GetIGpuInfoValuesJSON()` / `GetDGpuInfoValuesJSON()` also carry power draw per the GPU interface.

### Fans and sensors
- `GetFanDataJSON() -> JSON` → `IDBusFanData { cpu: FanData, gpu1: FanData, gpu2: FanData }`
  - `FanData { speed: TimeData, temp: TimeData }`
  - `TimeData { timestamp: { signature: 'x', value: number }, data: number }` (single scalar reading per fan, not a series; speed in RPM, temp in °C/K as daemon emits)
- `GetFansMinSpeed() -> int` — minimum fan speed threshold (RPM or % as daemon returns)
- `GetFansOffAvailable() -> bool`
- `GetSensorDataCollectionStatus() -> bool`
- `webcamStatus` / `GetWebcamSWStatus() -> bool` — software webcam in use; see also `GetWebcamSWAvailable()`.

### Profiles
- `GetActiveProfileJSON() -> JSON` → `TccProfile`
- `GetProfilesJSON() -> JSON` → `TccProfile[]` (daemon emits `defaultProfiles.concat(customProfiles)`; the numeric `SystemProfile` enum is daemon-internal, not on the wire)
- `GetCustomProfilesJSON() -> JSON` → `TccProfile[]` (or empty)
- `GetDefaultProfilesJSON() -> JSON` → `TccProfile[]`
- `GetDefaultValuesProfileJSON() -> JSON` → default values profile (TccProfile)
- `ODMProfilesAvailable() -> []string` (string array)
- `ODMPowerLimitsJSON() -> JSON` → `TDPInfo[]` { min, max, current, descriptor } (mirror `src/native-lib/TuxedoIOAPI.ts`)
- `TccProfile` shape: display?, cpu?, webcam?, fan?, odmProfile?, odmPowerLimits?, nvidiaPowerCTRLProfile? (mirror TS `TccProfile` exactly; all sub-fields optional)

### Keyboard and lightbar
- `GetKeyboardCapabilitiesJSON() -> JSON` → `KeyboardCapabilitiesInterface`
- `GetLightbarCapabilitiesJSON() -> JSON` → `LightbarCapabilitiesInterface`
- `GetKeyboardStatesJSON() -> JSON` → `KeyboardStateInterface[]`
- `GetLightbarStatesJSON() -> JSON` → `LightbarStateInterface | null`

### Charging
- `GetChargingProfilesAvailable() -> string` (JSON-encoded `string[]`; D-Bus out `s`)
- `GetCurrentChargingProfile() -> string`
- `GetChargingPrioritiesAvailable() -> string` (JSON-encoded `string[]`; D-Bus out `s`)
- `GetCurrentChargingPriority() -> string`
- `GetChargeStartAvailableThresholds() -> string` (JSON-encoded `number[]`; D-Bus out `s`)
- `GetChargeEndAvailableThresholds() -> string` (JSON-encoded `number[]`; D-Bus out `s`)
- `GetChargeStartThreshold() -> int` (TS: number; D-Bus out `'i'`)
- `GetChargeEndThreshold() -> int`
- `GetChargeType() -> string` — one of ChargeType enum: Unknown, N/A, Trickle, Fast, Standard, Adaptive, Custom, LongLife, Bypass
- `GetFnLockSupported() -> bool`
- `GetFnLockStatus() -> bool`
- `GetDGpuD0Metrics() -> bool`
- `GetIGpuAvailable()`/`GetDGpuAvailable()` double-as for GPU availability used by GPU screen.

### Settings
- `GetSettingsJSON() -> JSON` → `ITccSettings` (full shape: fahrenheit; stateMap { power_ac, power_bat }; shutdownTime: string|null; cpuSettingsEnabled; fanControlEnabled; keyboardBacklightControlEnabled; ycbcr420Workaround; chargingProfile: string|null; chargingPriority: string|null; keyboardBacklightStates?; keyboardStates: KeyboardStateInterface[]; lightbarStates: LightbarStateInterface|null — mirror `src/common/models/TccSettings.ts` exactly).
- `ConsumeModeReapplyPending() -> bool` — one-shot; reads and clears "reapply pending" flag. Distinct from the signal.

### Pending/pending changes
- `ConsumeModeReapplyPending()` — consumed once; used at startup and on signal.

## Daemon surface — writes (in → out)

| Method | In | Out | Notes |
|---|---|---|---|
| `SetTempProfile` | profile JSON (string) | bool | applied temporarily |
| `SetTempProfileById` | profile ID (string) | bool | by ID |
| `SetKeyboardStatesJSON` | JSON (string) | bool | replaces all keyboard states |
| `SetLightbarStatesJSON` | JSON (string) | bool | replaces lightbar state |
| `SetChargingProfile` | string | bool | from available profiles |
| `SetChargingPriority` | string | bool | from available priorities |
| `SetChargeStartThreshold` | int | bool | clamp to available thresholds |
| `SetChargeEndThreshold` | int | bool | clamp to available thresholds |
| `SetChargeType` | string | bool | enum value |
| `SetFnLockStatus` | bool | void | only if GetFnLockSupported |
| `SetSensorDataCollectionStatus` | bool | void | start/stop sensor polling |
| `SetDGpuD0Metrics` | bool | void | toggle dGpu D0 metrics collection |

Write semantics:
- Validate input locally before sending (e.g. show only available charging profiles/priorities/thresholds; reject invalid charge type).
- On `false` from the daemon, surface the error and revert UI optimistic change.
- No daemon spawning, no replay of failed writes.
- Profile **creation, editing, and deletion** are not D-Bus writes — the daemon exposes no
  create/edit/delete method. The TUI performs all three via the tccd binary through pkexec
  (see §2 "Add profile popup", "Edit profile popup", and "Delete profile popup"), mirroring
  the GUI.

## Editing UX

All value edits happen inline, in place — never through a separate prompt or a detached
field:

- The focused zone/field is marked (`▸`, green) and its current value highlighted.
- Adjusting the value (`←`/`→` for numeric fields) updates it live and redraws the screen
  immediately.
- `Enter` saves the edit; `Esc` cancels it (reverting to the last saved values).
- `q` quits the app even while an edit is open.

## Signals / events

- `ModeReapplyPendingChanged(bool)` — emitted by the daemon when a mode must be re-applied.
  - On receipt: refresh profile/mode state from the daemon; re-render; surface a brief banner "mode reapply pending".
  - The TUI must `ConsumeModeReapplyPending()` at startup (idempotent) and on signal to clear the stale flag.

## Refresh and health handling

- Snapshot model: each screen reads a "snapshot" of daemon data. On any poll cycle, re-fetch the whole snapshot for the daemon-reachable banner; per-screen fields are independent.
- Every call failure increments a per-method consecutive-failure counter (UI banner after 2+ failures).
- Unreachable daemon → banner + retry; do not render stale data as fresh (but may show last-good values dimmed).
- JSON unmarshal failures → render error state, do not crash.
- No fan/status-driven screen transitions beyond the 1s re-fetch. Profiles re-fetched every ~5s.

## Screens (Phase 1)

Navigation: left/right arrow keys (`h`/`l`) switch screens; `q`/Ctrl-C quits.

### 1. Dashboard (default)
- Device name, daemon version, availability indicators (fan hwmon, WMI, Aquaris, webcam SW, sensor collection status).
- Active profile summary (name, display/cpu/webcam/fan/ODM/NvidiaPowerCTRL sub-fields).
- Fan chart (CPU/GPU1/GPU2 speed + temp) from `GetFanDataJSON`.
- GPU summary: I/D GPU available, prime state, power draw, max power limit.
- Charging summary: current profile, priority, charge type, start/end thresholds, charge start/end available thresholds.
- Pending-reapply banner when set.

### 2. Profiles
- List of profiles (system + custom + default) with active marker.
- `j` / down = move selection down; `k` / up = move selection up; only `Enter` applies the selected profile (interactive: `SetTempProfile` / `SetTempProfileById`).
- Show `ODMProfilesAvailable`, `ODMPowerLimitsJSON`, default values profile.
- **Add profile popup** (trigger `a`): a text field for the profile name plus **OK** / **Cancel**.
  - **OK** creates a new custom profile with default settings — copy the default-values profile,
    assign the typed name and a freshly generated id — then persist it by invoking the tccd
    binary: `pkexec <tccd> --new_profiles <tmpfile>`. The daemon has **no D-Bus create method**
    (its profile writers only *apply* profiles), so this mirrors the GUI: a privileged write to
    `/etc/tcc/profiles` plus a SIGHUP reload. The TUI is **not** run as sudo; only the tccd call
    is elevated via pkexec (polkit auth prompt).
  - **Cancel** closes the popup without changes.
- **Edit profile popup** (trigger `e`, cursor on a profile): edits every attribute of the
  selected profile across its groups — display (brightness, refreshRate),
  cpu (onlineCores, scaling min/max frequency, energy-performance preference, noTurbo),
  webcam (status), fan (fanProfile, min/max/offset fanspeed), odmProfile (name),
  nvidiaPowerCTRLProfile (cTGPOffset). `odmPowerLimits.tdpValues` is an array, shown but
  not adjusted here.
  - **Save** rewrites the profile in the list and persists it via `pkexec <tccd> --new_profiles
    <tmpfile>` — the same privileged write as add-profile. Only **custom** profiles are
    editable (system/default profiles are built-in). The TUI is not run as sudo; only the
    tccd call is elevated via pkexec.
  - **Cancel** closes without changes.
- **Delete profile popup** (trigger `d`, cursor on a custom profile): a confirmation popup —
  "Really delete this profile?". Confirming (`y`/`Y`/Enter) removes the selected custom
  profile from the custom list (matched by id) and persists it via `pkexec <tccd>
  --new_profiles <tmpfile>` — the same privileged write as add/edit, mirroring the GUI's
  `deleteCustomProfile` (filter by id, then `pkexecWriteCustomProfilesAsync`). Cancelling
  (`n`/`N`/Esc) closes without changes. Only **custom** profiles are deletable (system and
  default are built-in). The TUI is not run as sudo; only the tccd call is elevated via pkexec.

### 3. Fans & Sensors
- Per-fan speed/temp (CPU/GPU1/GPU2) from `GetFanDataJSON` (latest scalar reading per fan).
- `GetFansMinSpeed`, `GetFansOffAvailable`, `GetSensorDataCollectionStatus` (always on — enforced at startup, not toggleable).
- Aquaris availability badge.

### 4. GPU & Power
- I/D GPU info (iGPU: temp, core/max frequency, power draw, vendor; dGPU: core/max frequency, power draw, max/enforced power limit, D0 metrics) from `GetIGpuInfoValuesJSON` / `GetDGpuInfoValuesJSON`.
- Power draw and max power limit (`GetCpuPowerValuesJSON`).
- Prime state (`GetPrimeState`).
- NVIDIA PowerCTRL section: available, min/max/default power limit (`GetNVIDIAPowerCTRL*`), unsupported-TGP badge.
- dGpu D0 metrics toggle (`GetDGpuD0Metrics`, `SetDGpuD0Metrics`).

### 5. Displays
- List of `IDisplayFreqRes` entries (displayName, activeMode, displayModes, refresh rates, resolution). Read-only in Phase 1 (daemon has no display-change method).

### 6. Settings & Charging
- `GetSettingsJSON` summary (stateMap ac/bat, keyboard/lightbar counts, nvidiaPowerCTRLProfile).
- Charging screen: available profiles, current profile, set (`SetChargingProfile`).
- Charging priority: available, current, set (`SetChargingPriority`).
- Charge start/end thresholds: current, available, set (clamp to available).
- Charge type: enum; current; set (`SetChargeType`).
- FnLock: supported/status; toggle (`SetFnLockStatus`).

### 7. Keyboard & Lightbar
- Capabilities (max keys/lightbars) from `GetKeyboardCapabilitiesJSON` / `GetLightbarCapabilitiesJSON`.
- Current states from `GetKeyboardStatesJSON` / `GetLightbarStatesJSON`.
- Edit selected key/lightbar state (name, color, brightness) and save via `SetKeyboardStatesJSON` / `SetLightbarStatesJSON`.

## State and models

Go structs mirror TS interfaces; JSON tags must match what the daemon emits (snake_case or camelCase as emitted). All JSON-returning methods unmarshaled into typed structs; failures logged/surfaced, not crash. Refresh loop must hold all state in a single `Snapshot` value so screens render a coherent view.

## Packaging and constraints

- New Go module under `tui/` with its own `go.mod` (module `github.com/tuxedocomputers/tuxedo-control-center/tui`).
- Opt-in build via `make tui`; not built by default alongside the GUI.
- `make tui` produces a static binary (`bin/tcc-tui`).
- Foreground app: no systemd user unit / auto-start at login.
- `godbus/dbus` client only; no GUI dependencies.
- No packaging/install steps in Phase 1.

## Models and JSON

Go structs mirror the TypeScript interfaces exactly (field names, types, JSON tags matching daemon output — camelCase as emitted by `TccDBusInterface` JSON.stringify; do not snake_case them).

- `TccProfile`: `{ display?; cpu?; webcam?; fan?; odmProfile?; odmPowerLimits?; nvidiaPowerCTRLProfile? }` — all sub-fields optional.
- `IDisplayFreqRes[]`: `{ displayName: string; activeMode: IDisplayMode; displayModes: IDisplayMode[] }`; `IDisplayMode { refreshRates: number[]; xResolution: number; yResolution: number }`.
- `IiGpuInfo`: `{ temp: number; coreFrequency: number; maxCoreFrequency: number; powerDraw: number; vendor: string }`. `IdGpuInfo`: `{ coreFrequency: number; maxCoreFrequency: number; powerDraw: number; maxPowerLimit: number; enforcedPowerLimit: number; d0MetricsUsage?: boolean }` (mirror `TccGpuValues.ts`). GPU availability comes from `GetIGpuAvailable`/`GetDGpuAvailable` (out `i`); `IDeviceCounts` is daemon-internal, not on the wire.
- `IDBusFanData { cpu: FanData; gpu1: FanData; gpu2: FanData }`; `FanData { speed: TimeData; temp: TimeData }`; `TimeData { timestamp: { signature: "x"; value: number }; data: number }`.
- `ICpuPower { powerDraw: number; maxPowerLimit?: number }`.
- `ITccSettings`: full shape (fahrenheit; stateMap { power_ac, power_bat }; shutdownTime: string|null; cpuSettingsEnabled; fanControlEnabled; keyboardBacklightControlEnabled; ycbcr420Workaround; chargingProfile: string|null; chargingPriority: string|null; keyboardBacklightStates?; keyboardStates: KeyboardStateInterface[]; lightbarStates: LightbarStateInterface|null — mirror `TccSettings.ts` exactly, do not invent fields).
- `KeyboardCapabilitiesInterface`, `LightbarCapabilitiesInterface`, `KeyboardStateInterface`, `LightbarStateInterface`: mirror TS interfaces as-is; do not invent fields.
- `SystemProfile`: daemon-internal numeric enum (ENERGYSAVE, SILENT, MAXPERFORMACE, ENTERTAINMENT); not part of the D-Bus wire format — profile lists are `TccProfile[]`.
- `ChargeType`: string enum (Unknown, N/A, Trickle, Fast, Standard, Adaptive, Custom, LongLife, Bypass).

Unmarshal handling: any JSON-returning method that fails to unmarshal into its typed struct returns an error to the screen layer — never panic; the screen shows an error state with the raw failure message. A snapshot re-fetch that fails entirely is reported via the health banner, not silently.

## Decisions

- In-tree `tui/` directory (not a separate repo).
- Opt-in build (`make tui`), not always-build.
- No systemd user unit / auto-start at login. TUI is a foreground app; do not add auto-start in Phase 1 or later without revisiting this.
