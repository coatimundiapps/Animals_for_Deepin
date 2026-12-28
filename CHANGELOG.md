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

### Deepin package and tray

- The package now installs all hicolor icon sizes from `assets/hicolor`.
- The Settings entry in the tray menu opens the settings window again after it
  was closed (closing the window now stops its process).
- The About page links the source code to
  https://github.com/coatimundiapps/Animals_for_Deepin.
- Windows, macOS and GNOME extension files were removed; the project keeps
  only the Linux / Deepin application.

### Wayland (Treeland)

- New pure-Go Wayland backend for Treeland: one click-through layer-shell
  surface per output, wl_shm buffers, per-output logical position.
- New protocol `treeland_cursor_position_v1` to read the pointer position and
  the pointer buttons. Treeland needs the patch in `treeland/` to expose it;
  the X11 backend is unchanged.
