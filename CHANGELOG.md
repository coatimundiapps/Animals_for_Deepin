# Changelog

## 1.1.0 — 29 December 2026

### Companion

- Optional seasonal accessories, off by default: a small hat in winter and a
  leaf in autumn. They follow the head and turn with it during a tumble.
- Curious mode: the companion stays closer to the pointer and keeps looking
  at it at rest. Free roam keeps its current behaviour.
- Optional coat colours: warm, cool, pastel and monochrome sets for every
  animal, in addition to the original colours.
- Toys on the desktop: choose "Place a toy…" in the tray menu, click a spot
  on the desktop, and the companion walks or runs there to fetch and play
  with the toy before returning to normal.
- Time-of-day reactions: the companion naps sooner at night, has more energy
  in the morning, and takes a nap after a long rest without travel in free
  roam.

### Settings

- Walk pause slider in addition to the toy and sleep delay sliders, to set how
  often the companion walks, plays and naps.
- The second companion uses the same size as the first one, and its place
  behind the first one scales with the chosen size.
- The overlay grows to include the second companion when it lags after a fast
  move or a sharp turn, so it is never cut off.
- Roam area selector to limit free roam to the whole screen, one half or the
  center; the Screen setting also limits free roam to the chosen monitor.
- Profiles now keep every setting, including the language and the size.
- Export and import all settings in a JSON file from the System tab.

### Comfort

- Tray menu: next animal, previous animal and "Place a toy…" entries, in
  addition to the animal submenu.
- Tray icon with a light and a dark version that follows the system or chosen
  theme.
- Presentation mode: pauses during meetings and screen sharing and resumes
  automatically when they end.
- A short notice appears when "Start at login" is enabled or disabled.

### Technical

- Simple error log in `cat-cursor-desktop/error.log` for mouse, sound, settings
  and startup problems.
- Render loop optimisations from the previous build are kept: identical
  pixels and frame rates, with lower CPU use.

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

### New features

- Middle click makes the companion sit and purr. A double right click pets it:
  it sits and purrs. Any click wakes it when it is asleep. A very fast pointer
  movement startles it for a moment.
- Three toys rotate at each play session: yarn ball, bouncing ball and soap
  bubbles (also shown in the settings preview).
- Configurable toy delay and sleep delay, wheel sensitivity (1 to 5 steps per
  roll), sound volume and a Test sound button.
- Settings window title no longer repeats the application name.
- Language "Auto (system)" in a tabbed settings window (Companion, Behaviour,
  System). The settings window opens on first launch.
- Optional second companion: it follows behind the first one (also in roam
  mode) instead of sitting on top of it. "Roam freely" mode is now a natural
  routine: walk, run, all directions, hops, play with toys, rest and naps,
  with a separate Roam size slider (32 to 116 px). Free roam now stays on
  one fixed screen. It ignores the pointer completely: clicks (left, right,
  middle), wheel, caresses and pointer movements do not wake it or make it
  react, and it never jumps away or disappears. Clicking the desktop no longer
  hides it, and it turns in place instead of walking backward. The roam size
  slider is shown only when "Roam freely" is on, below the sound test.
- Lower CPU use in the X11 overlay: redundant per-frame window moves, stacking
  and background updates are skipped when the window box and pixmap do not
  change, and the combined frame buffer is reused instead of allocated each
  frame.
- Faster render loops (disc, put, composite and outline), with pixels and
  frame rates unchanged. Outline and compositing now run only around the
  animal plus the small margin used by the soft shadow. In free roam, CPU use
  falls from about 30.5% to 29.8% of one core with one animal and from about
  57.9% to 45.4% with the second animal.
  selectable start screen, multi-monitor crossing, and hidden overlay during
  fullscreen windows.
- Tray icon tooltip shows Active, Sleeping or Paused. Lower refresh rate
  while hidden or paused.
- Profiles (Desktop, Work, Night) with Apply, Save and Delete, saved in
  `profiles.json`.
- Theme override (Auto, Light, Dark) on top of the Deepin theme and accent,
  and a "Start at login" switch that writes the user autostart file.

### New comforts

- Scroll reaction (on by default, switch in Settings): a mouse wheel turn or
  a two-finger touchpad scroll makes the companion roll. The application reads
  wheel and touchpad events from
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
