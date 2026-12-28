# Animals cursor for Deepin

A click-through desktop companion for **Deepin 25**. A Coati, the Deepin
raccoon, the two cats or one of 32 other animals follows your pointer. Your
usual cursor stays visible, and clicks go straight through the animal.

[![Deepin 25](https://img.shields.io/badge/Deepin-25-0081ff)](https://www.deepin.org/)
[![Linux](https://img.shields.io/badge/platform-Linux-38414b)](#install)
[![Version](https://img.shields.io/badge/version-1.0.0-2f745d)](CHANGELOG.md)
[![Source](https://img.shields.io/badge/source-GitHub-38414b)](https://github.com/coatimundiapps/Animals_for_Deepin)

![The 34 animals, from the Coati and the Deepin raccoon to the frog and the turtle](docs/animals.png)

## Features

- **34 animals** — Coati (default), Deepin, black cat, orange tabby, dog, fox,
  rabbit, panda, red panda, axolotl and more.
- **Reacts to the pointer** — walks, runs, taps on left click, stretches on
  right click, holds on drag, purrs, tumbles and naps when the pointer rests.
- **Click-through overlay** — transparent background and empty input region.
- **Qt 6 settings window** in the Deepin 25 style, with live preview, size,
  pointer gap, follow speed, sleep, reduce motion and language.
- **Tray menu** with the same choices, pause, reset and quit.
- **8 languages** — Deutsch, English, Español, Français, 日本語, Português,
  ไทย and 中文.
- **Deepin `.deb` package** with desktop entry, all hicolor icon sizes
  (16 to 512 px) and login autostart.

![Settings window with the animal grid and live preview](docs/settings.png)

## Install

### From the `.deb` package

```sh
sh packaging/build-deb.sh
sudo dpkg -i dist/animals-cursor-deepin_1.0.0_amd64.deb
```

The package installs:
- `/usr/bin/animals-cursor`
- `/usr/share/applications/animals-cursor.desktop`
- `/usr/share/icons/hicolor/<size>/apps/animals-cursor.png`
- `/etc/xdg/autostart/animals-cursor.desktop`
- `/usr/share/animals-cursor/settings/settings_qt.py`

Dependencies: `python3` and `python3-pyqt6` for the settings window.

### From source

With **Go 1.26 or later**:

```sh
go run ./cmd/assets
go run ./cmd/catcursor --no-tray
```

## Use

- **X11** — works directly. Run `animals-cursor`, or open **Settings** from the
  tray icon.
- **Wayland / Treeland** — needs the small Treeland protocol and patch in
  [`treeland/`](treeland/README.md). Without it, the application stops with a
  clear message.
- **XWayland** — `animals-cursor --no-tray --x11` shows the overlay, but
  XWayland does not give the global pointer position outside X11 windows, so
  the animal does not follow the pointer over native Wayland windows.

Command-line options:

```sh
animals-cursor --settings
animals-cursor --animal red-panda --size medium --gap normal --speed quick
```

Options: `--animal NAME`, `--size small|medium|large|extra`,
`--gap close|normal|wide`, `--speed slow|quick|instant`, `--still`,
`--no-sleep`, `--no-tray`, `--x11`, `--smoke`, `--settings`, `--version`.

Preferences are stored in `~/.config/cat-cursor-desktop/preferences.json`.

## Build and checks

```sh
go vet ./...
go test ./...
python3 -m py_compile settings/settings_qt.py
sh packaging/build-deb.sh
```

Project layout:

- `cmd/catcursor` — Linux desktop application: X11 backend, Wayland/Treeland
  backend, tray menu, animation loop.
- `internal/cat` — Go 3D renderer (cats), `internal/zoo` — the other 32
  animals, `internal/panel` — settings preview, `internal/cursor` — Xcursor
  theme files.
- `settings/settings_qt.py` — Qt 6 settings window and About dialog.
- `cmd/assets` — settings portraits and optional Xcursor themes.
- `packaging/` — `.deb` build script and Deepin metadata.
- `treeland/` — proposed protocol `treeland_cursor_position_v1` and Treeland
  patch (see [`treeland/README.md`](treeland/README.md)).
- `tests/` — Xcursor, preview and tray checks.

## Credits

Based on **Cat Cursor** by danielc852
(<https://github.com/danielc852/cat-cursor>), adapted for Deepin.

The orange and black cats in [0xlau's CatCursor](https://github.com/0xlau/CatCursor),
credited there to [@bitan_builds](https://x.com/bitan_builds), inspired the two
coats. [brocketdesign/cat-cursor](https://github.com/brocketdesign/cat-cursor)
was another desktop reference.

This project has its own artwork, rig and motion code. See the
[upstream notice](https://github.com/0xlau/CatCursor/blob/main/THIRD_PARTY_NOTICES.md)
for the original project's terms.

## Links

- Source code: <https://github.com/coatimundiapps/Animals_for_Deepin>
- Changelog: [CHANGELOG.md](CHANGELOG.md)
- Wayland / Treeland: [treeland/README.md](treeland/README.md)
- Linux notes: [packaging/linux.txt](packaging/linux.txt)
