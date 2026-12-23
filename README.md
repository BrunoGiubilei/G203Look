# G203 Look

GTK3 configuration app for the **Logitech G203 LIGHTSYNC** gaming mouse (`046d:c092`), written in Go.

A graphical alternative to `ratbagctl`/Piper for this model, since its LED writes are
rejected by the firmware on those tools. G203 Look talks directly to the mouse over
`hidraw`.

## Features

- **Lighting effects:** solid color, three zones (left/center/right), color cycle,
  breathing, wave and blend
- **Brightness and speed** control
- **Live apply:** changes are sent as you edit them (300 ms debounce)
- **DPI** adjustment (50–8000)
- **Startup effect** toggle
- **Remembers your last settings** and restores the controls when reopened
- **Autostart option:** reapplies the last configured color at login, without
  opening the window

## Requirements

- Go 1.21+
- GTK3 development headers, `gcc` and `pkg-config` (cgo)
- A udev rule granting access to the mouse's `hidraw`

### Install dependencies (Debian/Ubuntu)

```bash
sudo apt install golang-go libgtk-3-dev gcc pkg-config
```

### udev rule

Create `/etc/udev/rules.d/70-logitech-g203.rules` with:

```
KERNEL=="hidraw*", SUBSYSTEM=="hidraw", ATTRS{idVendor}=="046d", ATTRS{idProduct}=="c092", TAG+="uaccess"
```

Then reload:

```bash
sudo udevadm control --reload-rules
sudo udevadm trigger --subsystem-match=hidraw
```

## Build and run

```bash
make run        # build and open the interface
make test       # run protocol and config tests
make build      # build ./g203-ui only
make install    # install to ~/.local/bin + application menu entry
```

## Command line

```bash
g203-ui              # opens the graphical interface
g203-ui --apply-last # reapplies the last saved LED setting and exits (used by autostart)
```

## Configuration files

- `~/.config/g203-look/config.json` — last LED command and UI state (effect, colors,
  speed, brightness)
- `~/.config/autostart/g203-ui.desktop` — autostart entry (created by the
  "Start with session" switch)

Note: LED settings are not stored in the mouse's onboard memory, so they are lost
when it is unplugged. The autostart reapplication covers that.

## Project structure

```
.
├── main.go                    # entry point and --apply-last
├── internal/
│   ├── g203/
│   │   ├── device.go          # hidraw discovery, open, send/receive reports
│   │   ├── protocol.go        # HID report builders (effects, DPI, intro)
│   │   └── protocol_test.go   # golden tests for every report
│   ├── config/
│   │   ├── config.go          # persisted settings and autostart management
│   │   └── config_test.go
│   └── ui/
│       └── window.go          # GTK3 window
├── g203-ui.desktop            # desktop entry
├── Makefile
└── README.md
```

## How it works

The mouse exposes two HID interfaces. Interface 1 (`/dev/hidrawN`, detected via sysfs)
accepts vendor reports:

- Report `0x10`: settings commands (e.g. DPI)
- Report `0x11`: LED commands (effects, zones)

Before LED effect commands the onboard-memory mode is disabled with a `0x10` report,
and the triple-zone command is followed by an apply report (`0x7b`). The protocol was
ported from [smasty/g203-led](https://github.com/smasty/g203-led) (MIT), with the
report layout verified byte-for-byte against the original script.

## Attribution

The HID protocol implementation is based on
[smasty/g203-led](https://github.com/smasty/g203-led) by Smasty and TheAquaSheep,
licensed under the MIT license.

## License

MIT — see [LICENSE](LICENSE).
