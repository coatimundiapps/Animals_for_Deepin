# Animals cursor for Deepin

A click-through desktop companion for **Deepin 25 on X11 and Wayland**. A Coati,
the Deepin raccoon, the two cats or one of 32 other animals follows your
pointer. Your usual cursor stays visible, and clicks go straight through the
animal.

**X11** has the full feature set. **Wayland** is supported by a new prototype
on Treeland: see [Wayland support and limits](#wayland-support-and-limits).

[![Deepin 25](https://img.shields.io/badge/Deepin-25-0081ff)](https://www.deepin.org/)
[![Platform](https://img.shields.io/badge/platform-X11%20%C2%B7%20Wayland-38414b)](#requirements)
[![Version](https://img.shields.io/badge/version-1.2.0-2f745d)](CHANGELOG.md)
[![Source](https://img.shields.io/badge/source-GitHub-38414b)](https://github.com/coatimundiapps/Animals_for_Deepin)

![The 34 animals, from the Coati and the Deepin raccoon to the frog and the turtle](docs/animals.png)

## Features

- **34 animals** — Coati (default), Deepin, black cat, orange tabby, dog, fox,
  rabbit, panda, red panda, axolotl and more.
- **Reacts to the pointer** — walks, runs, taps on left click, sits and purrs
  on middle click, receives a pet (sits and purrs) on double right click,
  wakes on any click when asleep, stretches on right click, holds on drag,
  startles at very fast movement, tumbles and naps when the pointer rests.
- **Reacts to scrolling** — turning the mouse wheel or scrolling with two
  fingers on the touchpad makes the companion roll. The switch and the wheel
  sensitivity (1 to 5 steps) are in Settings. The app reads these events from
  `/dev/input`; the `.deb` installs a udev rule that gives the active user
  access to mice and touchpads only (not keyboards).
- **Toys** — after ten seconds without pointer movement, a yarn ball, a
  bouncing ball or soap bubbles appear near the companion. Moving the pointer
  stops the toy. Toy delay and sleep delay are adjustable in Settings.
- **Toys on the desktop** — choose **Place a toy…** in the tray menu, then
  click a spot on the desktop. The toy stays at that spot, the companion walks
  or runs there to fetch it, plays for a few seconds, then returns to normal.
  A right click cancels placement.
- **Time of day** — the companion naps sooner at night, has more energy in the
  morning, and takes a nap after a long rest without travel in free roam.
- **Optional quiet sounds** — soft tones on click, toy, purr and sleep, with a
  volume slider and a test button in Settings (off by default).
- **Optional hidden system pointer** — on X11, hides the mouse arrow while the
  animal is shown, and restores it on pause or close.
- **Pointer marker** — a small dot, ring or paw at the exact pointer position,
  useful when the system pointer is hidden. Choose Automatic (only while the
  pointer is hidden), Off, Dot, Ring or Paw, with size (6–32 px) and colour.
- **Global shortcut** — press **Ctrl+Alt+Shift+C** to pause or resume the
  companion, even when another window has focus. The shortcut can be changed
  or disabled in Settings.
- **Discreet typing mode** — hides the companion while keys are pressed, without
  resetting its position or animation, then resumes when typing stops. Off by
  default.
- **Click-through overlay** — transparent background and empty input region.
- **Two companions** — optional second animal that follows behind the first
  one, without sitting on top of it. Both companions use the same size, and
  the gap behind the first one grows with that size so they never overlap.
  The overlay follows both animals, so the second one is not cut off when it
  lags after a fast move or a sharp turn.
- **Roam freely** — the companion lives on its own: it walks, runs and moves in
  every direction, stops to look around, hops, plays with toys, naps and wakes
  up. In this mode it ignores mouse clicks, wheel and pointer movement, never
  walks backward, and turns in place before changing direction. A separate
  size slider appears below the sound test when "Roam freely" is on. The walk
  pause, toy delay and sleep delay sliders set how often it walks, plays and
  naps. **Roam area** limits free roam to the whole screen, a half (left,
  right, top, bottom) or the center; the **Screen** setting keeps it on one
  chosen monitor.
- **Curious mode** — stays closer to the pointer and keeps watching it at
  rest. Free roam is not changed.
- **Seasonal accessories** — optional small hat in winter and leaf in autumn
  (off by default). They follow the head and turn with it during a tumble.
- **Coat colours** — optional warm, cool, pastel or monochrome colour sets for
  every animal, in addition to the original colours.
- **Multi-monitor** — follows the pointer across screens, with a selectable
  start screen that also bounds free roam.
- **Hides in fullscreen** — hides during videos, games and presentations.
- **Presentation mode** — on by default: pauses during meetings and screen
  sharing (Zoom, Teams, Webex, WeMeet, DingTalk, Skype, Deepin Meeting, OBS and
  other screen tools, portal sharing dialogs, or matching meeting and sharing
  window titles), then resumes automatically when it ends.
- **Tray icon status** — tooltip shows Active, Sleeping, Paused, Placing a toy,
  Presentation or Discreet (typing). The tray icon has a light and a dark version and follows
  the system or chosen theme.
- **Profiles** — save and apply Desktop, Work and Night profiles. A profile
  keeps every setting, including the language and the size.
- **Settings backup** — export and import all settings in a JSON file.
- **Theme** — follows the Deepin light/dark theme and accent colour, or uses
  a fixed light or dark theme.
- **Start at login** switch, with a short notice when it is enabled or
  disabled, and first-run settings window.
- **Error log** — simple diagnostic lines for mouse, sound, shortcut and
  startup problems in `~/.config/cat-cursor-desktop/error.log`.
- **Qt 6 settings window** in the Deepin 25 style, with live preview, size,
  pointer gap, follow speed, behaviour, timing, sound, system options and
  language (including Auto).
- **Tray menu** with the same choices, next/previous animal, place a toy,
  animal, size, gap and speed submenus, pause, reset and quit.
- **8 languages** — Deutsch, English, Español, Français, 日本語, Português,
  ไทย and 中文.
- **Deepin `.deb` package** with desktop entry, all hicolor icon sizes
  (16 to 512 px), login autostart and a udev rule for scroll events.

![Settings window: Companion tab with the animal grid and live preview](docs/settings.png)

![Settings window: Behaviour tab with switches, delays and sound](docs/settings-behaviour.png)

![Settings window: System tab with second animal, screen, coat colours, profiles and settings file](docs/settings-system.png)

## Requirements

- Deepin 25 (or another Linux desktop) with an **X11 session** and an X server
  with the X Shape extension, or a **Wayland session** whose compositor
  supports `wlr-layer-shell` (Deepin 25 Treeland, for example).
- **Wayland prototype:** pointer position comes from the DDE seat protocol when
  available, otherwise XWayland plus a relative `/dev/input` mouse and touchpad
  reader (needed on Treeland when XWayland is frozen over native surfaces).
  On Treeland the reader is calibrated to the real pointer with a brief
  invisible layer surface at startup and after a significant move stops;
  tiny pointer adjustments skip calibration, and mouse/touchpad speed adapts
  from the error measured at each calibration.
  On Deepin 27 / Treeland 0.12, XWayland is reached through its abstract socket
  with the `XAUTHORITY` cookie because the `/tmp/.X11-unix` socket is owned by
  the display-manager user. See the limits below.
- For the settings window: `python3` and `python3-pyqt6`.
- For the optional sounds: `pw-play`, `paplay` or `aplay`.

## Install

### From the `.deb` package

```sh
sh packaging/build-deb.sh
sudo dpkg -i dist/animals-cursor-deepin_1.2.0_amd64.deb
```

The package installs:
- `/usr/bin/animals-cursor`
- `/usr/share/applications/animals-cursor.desktop`
- `/usr/share/icons/hicolor/<size>/apps/animals-cursor.png`
- `/etc/xdg/autostart/animals-cursor.desktop`
- `/usr/lib/udev/rules.d/70-animals-cursor-input.rules`
- `/usr/share/animals-cursor/settings/settings_qt.py`

The udev rule gives the active local user read access to mice and touchpads
only. It lets the app read scroll events for the roll reaction and follow the
pointer on Wayland when XWayland is frozen. Keyboards and other devices are not
included.

### From source

With **Go 1.26 or later**, in an X11 or Wayland session:

```sh
go run ./cmd/assets
go run ./cmd/catcursor --no-tray
```

For the scroll reaction from source, copy
`packaging/deepin/70-animals-cursor-input.rules` to `/etc/udev/rules.d/` and
reload udev rules. Without this rule the companion works normally; only the
scroll reaction is off.

## Use

Run `animals-cursor`, or open **Settings** from the tray icon. On Wayland the
application selects the Wayland backend automatically when `WAYLAND_DISPLAY`
is set. Use `--backend x11` to force X11 (XWayland) or `--backend wayland` to
require the Wayland backend.

Command-line options:

```sh
animals-cursor --settings
animals-cursor --animal red-panda --size medium --gap normal --speed quick
animals-cursor --backend wayland
```

Options: `--animal NAME`, `--size small|medium|large|extra`,
`--gap close|normal|wide`, `--speed slow|quick|instant`, `--still`,
`--no-sleep`, `--no-tray`, `--smoke`, `--settings`, `--backend auto|x11|wayland`,
`--test-sound`, `--version`.

Preferences are stored in `~/.config/cat-cursor-desktop/preferences.json`.
Errors are written to `~/.config/cat-cursor-desktop/error.log`.

## Wayland support and limits

The 1.2.0 Wayland backend is a working prototype for Deepin 25 / Treeland. It
uses `wlr-layer-shell` click-through overlay surfaces; if the compositor does
not advertise `wlr-layer-shell`, the app falls back to X11 (XWayland) when
`DISPLAY` is available.

What works on Wayland:

- The companion, second companion, desktop toy and pointer marker are drawn on
  click-through overlay surfaces, with pointer position from the DDE seat
  protocol (when advertised), or from XWayland `XQueryPointer` combined with a
  relative `/dev/input` mouse and touchpad reader on Treeland: the reader is
  calibrated at startup and after a significant move stops (an invisible
  full-screen layer surface reads the exact pointer coordinates for a few
  milliseconds; moves under about 30 px skip calibration) and approximates the
  compositor pointer acceleration between calibrations, adapting the speed
  gain from the measured error.
- If the display connection drops (for example when the compositor restarts),
  the overlay retries with backoff and resets its surfaces while the tray
  stays alive; the companion reappears when the display is back.
- Mouse buttons and the pointer position drive the same animations as on X11.
- Global shortcut: on Deepin it uses the DDE `Keybinding1` service, which owns
  Treeland's shortcut manager; on other Wayland desktops with the XDG
  `GlobalShortcuts` portal it uses the portal. If neither is available the
  shortcut is disabled and a line is written to the error log.

Honest limits on Wayland (compared with X11):

- A normal Wayland client cannot hide the system pointer globally. The
  "Hide system pointer" switch has no effect there; use the pointer marker
  (Automatic shows it only when the pointer is hidden on X11).
- Fullscreen hiding and Presentation mode detection are not implemented on
  Wayland yet.
- The overlay is placed on one output only: the screen containing the
  companion. Multi-monitor overlays are limited.
- Discreet typing detection works only when the pointer comes through
  XWayland (screen saver idle time), not with a native Wayland pointer source.
- The `/dev/input` reader is relative. Its position is exact right after a
  calibration, then follows device motion with an approximation of the
  compositor acceleration, and is corrected again a few hundred milliseconds
  after a significant move stops; moves under about 30 px skip calibration.
  While the invisible calibration surface is mapped (a few milliseconds, at
  startup and after a significant move stops) a click in that instant can be
  missed; during a drag or a popup menu the calibration is skipped and the
  previous position is kept. The speed gain adapts from the error measured at
  each calibration, so touchpad and mouse speed get closer to the compositor
  curve over time. Touchpad speed remains approximate: a full swipe across the
  pad covers most of the screen, and taps do not click; a physical click, mouse
  and wheel work. Without the udev rule the reader cannot open the devices and
  the pointer may be frozen on Treeland.
- Global shortcut registration via DDE creates a temporary custom shortcut and
  removes it on exit.

## Build and checks

```sh
go vet ./...
go test ./...
python3 -m py_compile settings/settings_qt.py
sh packaging/build-deb.sh
```

Project layout:

- `cmd/catcursor` — Linux desktop application: X11 and Wayland backends, tray
  menu, animation loop, settings launcher, global shortcut and scroll reader.
- `internal/cat` — Go 3D renderer (cats), `internal/zoo` — the other 32
  animals, `internal/panel` — settings preview, `internal/cursor` — Xcursor
  theme files.
- `settings/settings_qt.py` — Qt 6 settings window and About dialog.
- `cmd/assets` — settings portraits and optional Xcursor themes.
- `packaging/` — `.deb` build script, Deepin metadata and udev rule.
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
- Linux notes: [packaging/linux.txt](packaging/linux.txt)
