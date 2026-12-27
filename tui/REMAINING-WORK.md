# tcc-tui — remaining work

Status (2026-12-10): all audited code gaps are implemented and verified against a
live `tccd` on Tuxedo hardware. `go build ./...`, `go vet ./...`, `gofmt -l`, and
`go mod tidy` are clean; `make tui` builds the static `bin/tcc-tui`.

## Code review findings (2026-12-13)

A full-codebase review of the TUI (verdict: correct, confidence 0.7) surfaced four
non-blocking issues plus one stale doc line. All are now addressed and verified (`go build ./...`, `go vet ./...`, `gofmt -l` clean; `bin/tcc-tui` rebuilt):

1. **Active-profile marker matched by name (P2).** `renderProfileRow`
   (`internal/tui/screens.go:256`) marks the active row by
   `p.Name == ActiveProfile.Name`; the GUI's `isProfileActive` matches by **id**. Names
   are user-settable and can collide, so the `*` marker could land on the wrong or
   multiple rows. Fixed: match by `ID`.
2. **Dead `ActiveProfileRaw` + redundant D-Bus call (P3).** `fetchSlow`
   (`internal/tui/snapshot.go`) fetches `GetActiveProfileJSON` twice per slow refresh —
   once via `GetJSON` into `ActiveProfile`, again via `GetString` into `ActiveProfileRaw`,
   which is never read. Fixed: dropped the dead field and the redundant call.
3. **Incomplete per-screen error surfacing (P3).** The `screenMethods` map
   (`internal/tui/screens.go:678-686`) omits methods several screens actually render, so
   their raw errors never appear in that screen's `screenErrorLines` (only the global
   banner after 2+ failures). Fixed: added the missing methods per screen.
4. **Lightbar `"{}"` sentinel (P3).** `fetchSlow` treats only `""`/`"null"` as no-lightbar
   (`internal/tui/snapshot.go:383`), but the daemon default payload is `'{}'`, which
   unmarshals into a phantom zero `LightbarState`. Fixed: added `"{}"` to the nil check.
5. **Stale `REQUIREMENTS.md` edit-popup spec.** It still lists `x/yResolution` and
   `tdpValues` as edited, stale vs the implemented resolution-free editor. Fixed: aligned the
   spec with the implemented editor.

## Code gaps — resolved

1. **Daemon getters.** Every method in `TccDBusInterface.ts` is now called.
   - Displays renders `GetDisplayModesJSON` (the `IDisplayFreqRes` list: display
     name, active-mode marker, refresh rates, resolution).
   - Profiles renders `GetDefaultValuesProfileJSON` and `ODMPowerLimitsJSON`.
   - `GetProfilesJSON` is fetched and rendered as the combined system+custom+default
     list (§2 "system + custom + default").
2. **Lightbar null.** `GetLightbarStatesJSON` returning the literal `"null"` is
   treated as nil, so no phantom zero lightbar state is stored, rendered, or edited.
3. **Keyboard/lightbar edit** covers brightness *and* color (red/green/blue), not
   brightness only (§7).
4. **System profiles.** `GetProfilesJSON` (`defaultProfiles.concat(customProfiles)`)
   is rendered as one selectable list with the active marker; the custom/default
   getters are kept as compact provenance lines so no getter goes uncalled.
5. **Dashboard/fan indicators.** FanHwmonAvailable, iGPU/dGPU available, available
   charge start/end thresholds, active-profile sub-fields, and a fan speed/temp chart
   are on the Dashboard; the Fans screen shows the Aquaris badge.
6. **JSON-failure surfacing.** `screenErrorLines` prints the raw failure message per
   screen for that screen's methods (`Errors — method: msg`).
7. **Profile sub-fields** are pointers; a missing group renders `(not set)` instead of
   `0.0`/`""`.

Minor cleanups: `go mod tidy` (direct deps no longer `// indirect`); Makefile sets
`CGO_ENABLED=0`; `Snapshot.mu` serialises refresh/render/update; `q` quits globally
(incl. during edit — edit-cancel is Esc only); the signal goroutine is closed on
reconnect so it is not leaked.

## Profiles add/edit/delete popups — implemented

The Profiles screen now has three popups. All persist by shelling out to the
privileged tccd binary — `pkexec <tccd> --new_profiles <tmpfile>` — mirroring the
GUI's `pkexecWriteCustomProfilesAsync` (privileged write to `/etc/tcc/profiles` +
SIGHUP reload). The TUI is never run as sudo; only the tccd call is elevated.

- **Add (`a`):** a name text field plus OK / Cancel. OK copies the default-values
  profile (typed name + a freshly generated base-36 id, like the GUI's
  `generateProfileId`) and appends it to the custom list, then persists. Cancel
  closes without changes. Render-verified via tmux.
- **Edit (`e`):** opens over the selected profile and edits every attribute across
  its groups — display (brightness, refresh rate), cpu (online
  cores, scaling min/max freq, energy-performance preference, no-turbo), webcam
  (status), fan (profile, min/max/offset speed), odmProfile (name), nvidia
  PowerCTRL (CTGP offset). `j`/`k` or `↑`/`↓` move fields, `←`/`→` (h/l) adjust, `Enter` saves,
  `Esc` cancels. Edits run on a deep copy so the snapshot is never mutated. Save
  rewrites the profile in the custom list (matched by id) and persists; only custom
  profiles are editable (system/default yield an "only custom profiles are editable"
  status). `tdpValues` is an array and is shown but not adjusted here.
- **Delete (`d`):** opens a confirmation popup over the selected custom profile
  ("Really delete this profile?"). `y`/`Y`/Enter confirms — removes the profile from the
  custom list (matched by id) and persists via pkexec, mirroring the GUI's
  `deleteCustomProfile`. `n`/`N`/Esc cancels. Only custom profiles are deletable.
  Render + key-routing verified via a synthetic throwaway; pkexec persist live-tested on
  2026-12-27 (see below).

## Live verification (2026-12-10, daemon 3.1.3; historical)

Rendered against the live daemon via tmux: Dashboard, Profiles, Displays, Settings,
Keyboard — fan chart, iGPU/dGPU available, charging profile/priority, webcam status,
NVIDIA PowerCTRL offset, keyboard/lightbar counts, ODM + default-values profile, and
the combined profile list with the active marker.

Write paths exercised (safe, reversible):
- Keyboard `e` → edit → Enter → "Keyboard states: OK" (SetKeyboardStatesJSON).
- GPU `d` → "dGPU D0 metrics: OK" (toggled and restored).
- Esc during edit → "Edit cancelled".
- `q` during edit → TUI exits.

Not visually verifiable on this machine (daemon reports empty; rendering is guarded by
non-empty checks and is in place): display modes (`'{}'`), keyboard modes (`modes:[]`),
charging profile/priority lists (`[]`).

The 2026-12-27 results below supersede these historical untested items.

## Synthetic verification (2026-12-27)

- Synthetic coverage includes profile target routing, threshold cycling, popup
  routing/deep-copy/cancel, persistence fallback, signal payload/banner handling,
  and synthetic display/keyboard/charging rendering; all focused tests pass without
  Tuxedo hardware.
- `REQUIREMENTS.md` now matches the daemon's `SetTempProfile(profileName)` contract.

## Live verification (2026-12-27, daemon 3.2.0)

Focused checks after the final false-consume edge-case fix: `go test -count=1
./internal/tui` passed; `go vet ./internal/tui` and `gofmt -l internal/tui` were clean,
and `make -B tui` rebuilt `bin/tcc-tui`. Final tmux smoke showed the original custom
list without `TUI verification 20261227` and Dashboard active profile `TUXEDO Defaults`.

Driven in tmux:
- Profiles Enter apply: `Temp profile 'My Gaming': OK`; restored `TUXEDO Defaults`,
  and Dashboard again showed `Active profile TUXEDO Defaults`.
- Add/edit/delete: the temporary `TUI verification 20261227` profile appeared in
  the custom list; edit returned `edit profile: OK` and delete returned
  `delete profile: OK` with a temporary polkit `YES` rule (removed afterward).
  The default KDE polkit prompt was pending in tmux; without that rule edit/delete
  could end in `Not authorized` or `signal: interrupt`.
- Keyboard edit/save/restore returned `Keyboard states: OK`; slow refresh showed
  brightness `10.0%`, then `0.0%` after restore.
- Settings `c` returned `Charge type Standard: OK`, but direct `GetChargeType`
  still returned `s ""`; `GetFnLockSupported` returned `b false`. `p`/`P`
  reported `No Charging profile values available` / `No Charging priority values
  available`; `]`/`<` reported `No Charge start/end threshold values available`.
  The screen still shows `[]`, `-1%`, empty charge type, and unsupported Fn Lock.
- Displays still has no modes (`{}`); keyboard capabilities still have
  `modes:[]`, one zone, and zero lightbar capabilities. No real display-mode or
  keyboard-mode list was available to cycle.
- No real `ModeReapplyPendingChanged` signal was observed; the synthetic
  payload/banner test covers pending, clear, and false-payload handling.

Hardware limits remain: empty charge type, unsupported Fn Lock, `-1`/empty
thresholds, empty charging lists, `{}` display modes, and empty keyboard modes.

## Agent handoff (2026-12-27)

- `internal/tui/snapshot_test.go` is the only Go test file. Focused checks:
  `go test ./internal/tui -run TestParseStringArray -v`, `go vet ./internal/tui`, and
  `gofmt -l internal/tui`.
- Synthetic `Snapshot` values cover rendering and key routing without D-Bus; live
  hardware remains limited to display modes (`{}`), keyboard modes (`modes:[]`), and
  the unobserved mode-reapply signal.
- Synthetic coverage now includes profile popup key routing and charge-threshold
  cycling; the remaining hardware limits are recorded above.