# Animals cursor for Deepin – a small desktop companion for X11

Hello everyone,

I would like to share **Animals cursor for Deepin**, a small open-source desktop
companion for Deepin 25.

A Coati, the Deepin raccoon, two cats or one of 32 other animals follows your
pointer on the screen. It walks and runs with the pointer, taps on left click,
stretches on right click and naps when the pointer rests.

## Features

- **34 animals** — Coati (default), Deepin, black cat, orange tabby, dog, fox,
  rabbit, panda, red panda, axolotl and more.
- **Click-through overlay** — the animal does not block clicks or the desktop.
- **Clicks** — middle click makes the companion sit and purr. Double right
  click pets it: it sits and purrs. A click wakes it when it is asleep. Very
  fast pointer movement startles it.
- **Toys** — after 10 seconds without pointer movement, a yarn ball, a bouncing
  ball or soap bubbles appear near the animal. Toy delay and sleep delay are
  adjustable.
- **Optional quiet sounds** for clicks, toys, purring and sleep time, with a
  volume slider and a test button.
- **Optional hidden system pointer** while the animal is visible.
- **Scroll reaction** — turn the mouse wheel or scroll with two fingers on the
  touchpad, and the animal rolls. The switch and wheel sensitivity are in
  Settings.
- **Two companions** — optional second animal that follows behind the first
  one, without sitting on top of it.
- **Roam freely** — the companion walks, runs, hops, plays, rests and naps on
  its own, moving in every direction and turning in place before reversing.
  It ignores the mouse in this mode. Its size slider appears below the sound
  test when the mode is on. Walk pause, toy delay and sleep delay sliders set
  the rhythm.
- **Curious mode, seasonal accessories and coat colours** — stay close to the
  pointer, show a small hat in winter or a leaf in autumn, and choose warm,
  cool, pastel or monochrome colours.
- **Multi-monitor and fullscreen** — follows the pointer across screens, can
  start on a chosen screen, and hides during videos, games and presentations.
- **Profiles, backup and theme** — Desktop, Work and Night profiles keep all
  settings including language and size; export and import settings in a file;
  follows the Deepin light/dark theme and accent colour, or uses a fixed theme.
- **Start at login** switch with a short notice, improved tray tooltip (Active,
  Sleeping, Paused), and a simple error log for diagnosis.
- **Qt 6 settings window** in the Deepin 25 style, with three tabs (Companion,
  Behaviour, System), live preview, size, pointer gap, follow speed, behaviour,
  delays, sound, system options and language (including Auto).
- **Tray menu** with the same choices, pause, reset and quit.
- **8 languages** — Deutsch, English, Español, Français, 日本語, Português,
  ไทย and 中文.
- **Autostart at login** in the `.deb` package.

## X11 and Wayland

Animals cursor for Deepin has the full feature set on **X11 sessions**, and a
working prototype on **Wayland/Treeland** (wlr-layer-shell overlay). On Wayland
the system pointer cannot be hidden globally, fullscreen and presentation
detection are not available yet, the overlay uses one output, typing
detection needs the XWayland pointer source, and the pointer follows a relative
`/dev/input` mouse and touchpad reader when Treeland's XWayland is frozen. On
Deepin 27 / Treeland 0.12, XWayland is reached through its abstract socket with
the `XAUTHORITY` cookie. The global shortcut uses Deepin's
Keybinding1 service or the XDG GlobalShortcuts portal. See the README for all
limits and use `--backend auto|x11|wayland` to choose the backend.

## Installation

A Deepin `.deb` package is available in the project repository:

```sh
sh packaging/build-deb.sh
sudo dpkg -i dist/animals-cursor-deepin_1.2.0_amd64.deb
```

The package installs the application, icons, desktop entry, autostart entry and
a udev rule for scroll events. The udev rule gives the active user access to
mice and touchpads only, not keyboards.

Dependencies: `python3` and `python3-pyqt6` for the settings window. For sounds:
`pw-play`, `paplay` or `aplay`.

## Notes

- Preferences are stored in `~/.config/cat-cursor-desktop/preferences.json`.
- The scroll reaction reads `/dev/input`. Without the udev rule, the application
  still works, but the scroll reaction is off.

## Credits

Based on **Cat Cursor** by danielc852
(https://github.com/danielc852/cat-cursor), adapted for Deepin.

The orange and black cats in 0xlau's CatCursor
(https://github.com/0xlau/CatCursor), credited there to @bitan_builds
(https://x.com/bitan_builds), inspired the two coats.
brocketdesign/cat-cursor (https://github.com/brocketdesign/cat-cursor) was
another desktop reference.

This project has its own artwork, rig and motion code. See the
[upstream notice](https://github.com/0xlau/CatCursor/blob/main/THIRD_PARTY_NOTICES.md)
for the original project's terms.

## Links

- Source code: https://github.com/coatimundiapps/Animals_for_Deepin
- Changelog and Linux notes are in the repository.

Feedback, bug reports and ideas are welcome. If you test it on Deepin 25 X11,
please tell me if the overlay follows the pointer correctly, if the tray icon
works, and if the scroll reaction works after installing the package.

Thank you!
