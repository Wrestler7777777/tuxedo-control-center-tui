# tcc-tui — remaining work

Status (2026-12-10): all audited code gaps are implemented and verified against a
live `tccd` on Tuxedo hardware. `go build ./...`, `go vet ./...`, `gofmt -l`, and
`go mod tidy` are clean; `make tui` builds the static `bin/tcc-tui`.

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
  its groups — display (brightness, refresh rate, x/y resolution), cpu (online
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
  Render + key-routing verified via a synthetic throwaway; pkexec persist not live-tested.

## Live verification (2026-12-10, daemon 3.1.3)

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

Still untested (hardware-impacting, or no signal observed):
- Profiles Enter-to-apply (SetTempProfile / SetTempProfileById) — changes the active
  profile; not exercised.
- Settings `c` → SetChargeType and `f` → SetFnLockStatus — empty/unsupported here.
- `ModeReapplyPendingChanged` signal banner re-arm/clear — no signal observed.
- Profile add/edit/delete persist via `pkexec tccd --new_profiles` — a privileged write to
  `/etc/tcc/profiles`; not live-tested (privilege/hardware). The edit-popup field rendering
  is compile- and wiring-verified; the delete-confirmation popup was render- and routing-
  verified via a synthetic throwaway (daemon down; a live custom profile is needed).