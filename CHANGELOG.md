# Changelog

## 1.0.0 — 28 December 2026

First Deepin package of **Animals cursor for Deepin**.

This application is based on Cat Cursor by danielc852
(https://github.com/danielc852/cat-cursor) and adapted for Deepin.

### Changes for Deepin

- New name: Animals cursor for Deepin (formerly Cat Cursor).
- New order of the animals: Coati and Deepin come first, followed by the two
  cats and the 30 other animals. The Coati is the default companion.
- New app icon, `animals-cursor.png`, used by the launcher, the dock, the
  windows and the About page.
- Qt 6 settings window in the Deepin 25 style (style "chameleon"), with a
  live preview drawn by the application.
- Animal click fix in the icon grid: a click is no longer undone by the
  background preference reload while the change is being saved.
- Interface in 8 languages: Deutsch, English, Español, Français, 日本語,
  Português, ไทย and 中文. The settings window and the tray menu follow the
  language chosen in the settings.
- Language choice in the settings window.
- About button and About dialog, showing the version, the origin
  (Cat Cursor, https://github.com/danielc852/cat-cursor) and the adaptation
  for Deepin.
- Deepin .deb package with a desktop entry, the app icon and a login
  autostart entry (`/etc/xdg/autostart/animals-cursor.desktop`).

### New comforts

- Scroll reaction: a mouse wheel turn or a two-finger touchpad scroll makes
  the companion roll. The application reads wheel and touchpad events from
  `/dev/input` even when its overlay window has no focus. The `.deb` installs
  a udev rule (`70-animals-cursor-input.rules`)
  that grants the active local user read access to mice and touchpads only;
  keyboards are excluded. Without access to the devices the companion still
  works normally.

- Yarn ball toy: after ten seconds without pointer movement, a small yarn ball
  rolls near the resting animal. Moving the pointer stops it.
- Optional quiet sounds in Settings (off by default): soft tones on click,
  when the toy appears and when the animal falls asleep. Playback uses
  `pw-play`, `paplay` or `aplay` when available.
- Optional "Hide system pointer" switch in Settings: hides the system arrow
  with XFixes while the animal is visible, and restores it when the companion
  is paused or closed.

### Deepin package and tray

- The package now installs all hicolor icon sizes from `assets/hicolor`.
- The Settings entry in the tray menu opens the settings window again after it
  was closed (closing the window now stops its process).
- The About page links the source code to
  https://github.com/coatimundiapps/Animals_for_Deepin.
- Windows, macOS and GNOME extension files were removed; the project keeps
  only the Linux / Deepin application.

### Platform

- X11 only: the Treeland/Wayland backend, its protocol patch and the
  `--x11` switch were removed.
