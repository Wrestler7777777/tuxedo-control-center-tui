# tcc-tui — remaining work

## Live-write verification

Verified 2026-12-03 against a running `tccd` (Tuxedo hardware, daemon 3.1.3):

- Fans & Sensors: sensor collection is always on — enforced at startup via
  SetSensorDataCollectionStatus, and the `s` toggle was removed from the UI.
- GPU & Power: `d` → SetDGpuD0Metrics — toggled `false`→`true`→`false`, status
  line reported "OK", daemon confirmed `false` after.
- Keyboard & Lightbar: `e` → edit mode ("Editing keyboard zone 1/1 —
  brightness 0%"), Enter → commit (SetKeyboardStatesJSON), status line reported
  "Keyboard states: OK"; Esc → "Edit cancelled".
- Settings & Charging: `p`/`P`/`[` → correctly report "No ... values available"
  (daemon returns empty lists on this machine); no hardware change.
- Fn Lock: `GetFnLockStatus` skipped when `GetFnLockSupported` is false (the
  daemon returns 0 args for this method on this hardware); no degraded banner.

Still to verify on hardware/daemon:

- Profiles: selection via `j`/`k`/`↑`/`↓` (verified via pty run); the
  Enter-to-apply path → SetTempProfile/SetTempProfileById is **not tested**
  (temp profile change is hardware-impacting).
- Settings & Charging: `c` → SetChargeType, `f` → SetFnLockStatus (both are
  empty/unsupported on this machine — not meaningfully testable).
- `ModeReapplyPendingChanged` signal re-arm: the TUI consumes the pending flag at
  startup and on each signal, shows a "Mode reapply pending" banner, and
  auto-clears it after ~5s. Confirm the banner appears on a real signal and
  clears itself. (No signal was observed during testing; left unverified.)
- Confirm the degraded banner (`Degraded: method xN`) appears when a method has
  failed 2+ consecutive times, and clears after a success. (Not triggered
  during testing — the FnLock skip removed the only known chronic failure.)
