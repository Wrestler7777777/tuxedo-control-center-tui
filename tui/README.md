# tcc-tui — TUXEDO Control Center TUI

A separate terminal UI for TUXEDO laptop control, living alongside the Electron/Angular GUI.
It is a read-and-write client of the local `tccd` daemon (`com.tuxedocomputers.tccd`, object
path `/com/tuxedocomputers/tccd`); the daemon is not modified or spawned by this app.

## Dashboard

![TCC TUI dashboard](docs/dashboard.png)

## Requirements

- Go (module: `github.com/tuxedocomputers/tuxedo-control-center/tui`)
- The `tccd` daemon running and reachable over the system D-Bus
  (`dbus-daemon-system` / `systemd`)

## Build

```sh
make tui
```

Produces `bin/tcc-tui`. To clean: `make clean`.

## Run

```sh
./bin/tcc-tui
```

If the daemon is unreachable at startup, a warning is printed to stderr and the TUI keeps retrying
in the background with capped exponential backoff (1s → 30s) while a banner is shown.

## Layout

```
cmd/tcc-tui/main.go        # entry point
internal/dbus/             # D-Bus client (godbus/dbus/v5)
internal/models/           # Go structs mirroring daemon JSON payloads
internal/tui/              # Bubble Tea model, screens, update loop
```

## Screens

| # | Screen | Keys |
|---|--------|------|
| 1 | Dashboard | — |
| 2 | Profiles | `j`/`k` or `↑`/`↓` move selection, `Enter` apply (writes `SetTempProfile` / `SetTempProfileById`) |
| 3 | Fans & Sensors | read-only; sensor data collection is always on (enforced at startup, not toggleable) |
| 4 | GPU & Power | `d` toggles dGPU D0 metrics |
| 5 | Displays | — |
| 6 | Settings & Charging | `p` cycle charging profile, `P` cycle charging priority, `[`/`]` cycle charge start threshold, `<`/`>` cycle charge end threshold, `c` cycle charge type, `f` toggle Fn Lock |
| 7 | Keyboard & Lightbar | `e` enters edit mode for keyboard/lightbar states |

Global keys: `←`/`→` (or `h`/`l`) move between screens, `Tab` moves forward, `1`–`7` jump to a
screen, `q` / `Ctrl+C` quit. While editing (keyboard/lightbar), `Esc` exits edit mode.

## Notes

- Temp profile changes are hardware-impacting: only apply profiles you intend to apply.
- The TUI does not start, stop, or modify the daemon.
- `REQUIREMENTS.md`, `DESIGN.md`, and `REMAINING-WORK.md` in this directory carry the full
  requirements, design, and verification status.
