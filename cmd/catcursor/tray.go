//go:build linux

package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"time"

	"catcursor/internal/cat"
	"fyne.io/systray"
)

// All animation, menu state and preferences are owned by the overlay loop.
// Menu notifications and the exit signal only enqueue commands.
type tray struct {
	a            *app
	items        map[int]*systray.MenuItem
	parents      []*systray.MenuItem
	kids         [][]*systray.MenuItem
	options      []*systray.MenuItem
	settingsItem *systray.MenuItem
	placeItem    *systray.MenuItem
	resetItem    *systray.MenuItem
	quitItem     *systray.MenuItem
	done         chan struct{}
	coat         cat.Coat
	lang         string
	dark         bool
	theme        string
	lastTheme    time.Time
}

func (t *tray) watch(id int, item *systray.MenuItem) {
	t.items[id] = item
	go func() {
		for {
			select {
			case <-item.ClickedCh:
				select {
				case t.a.actions <- id:
				case <-t.done:
					return
				}
			case <-t.done:
				return
			}
		}
	}()
}
func (t *tray) build() {
	t.items = map[int]*systray.MenuItem{}
	a := t.a
	lang := a.lang()
	t.lang = lang
	t.coat = a.settings.Coat
	t.theme = a.settings.Theme
	t.lastTheme = time.Now()
	t.dark = systemDark()
	if t.theme == "dark" {
		t.dark = true
	} else if t.theme == "light" {
		t.dark = false
	}
	systray.SetIcon(cat.TrayIconTheme(t.coat, t.dark))
	systray.SetTitle(title)
	systray.SetTooltip(tooltipTitle(lang, a.statusKey))
	t.settingsItem = systray.AddMenuItem(T(lang, "settings"), T(lang, "settings_tip"))
	t.watch(settingsWindow, t.settingsItem)
	t.watch(toggle, systray.AddMenuItem(a.pauseTitle(), T(lang, "showhide_tip")))
	systray.AddSeparator()
	t.watch(nextAnimal, systray.AddMenuItem(T(lang, "next_animal"), ""))
	t.watch(prevAnimal, systray.AddMenuItem(T(lang, "prev_animal"), ""))
	t.placeItem = systray.AddMenuItem(T(lang, "place_toy"), T(lang, "place_toy_tip"))
	t.watch(placeToy, t.placeItem)
	systray.AddSeparator()
	for _, g := range a.groups() {
		parent := systray.AddMenuItem(g.title, "")
		t.parents = append(t.parents, parent)
		kids := make([]*systray.MenuItem, 0, len(g.labels))
		for i, label := range g.labels {
			item := parent.AddSubMenuItemCheckbox(label, "", i == g.selected)
			t.watch(g.base+i, item)
			kids = append(kids, item)
		}
		t.kids = append(t.kids, kids)
	}
	for _, o := range a.options() {
		item := systray.AddMenuItemCheckbox(o.label, "", o.checked)
		t.watch(o.id, item)
		t.options = append(t.options, item)
	}
	systray.AddSeparator()
	t.resetItem = systray.AddMenuItem(T(lang, "reset"), "")
	t.watch(reset, t.resetItem)
	t.quitItem = systray.AddMenuItem(fmt.Sprintf(T(lang, "quit"), title), "")
	t.watch(quit, t.quitItem)
}
func (t *tray) sync() {
	if t.items == nil {
		return
	}
	s := t.a.settings
	if s.Theme != t.theme || time.Since(t.lastTheme) > 5*time.Second {
		t.theme = s.Theme
		t.lastTheme = time.Now()
		dark := systemDark()
		if t.theme == "dark" {
			dark = true
		} else if t.theme == "light" {
			dark = false
		}
		if dark != t.dark {
			t.dark = dark
			systray.SetIcon(cat.TrayIconTheme(t.coat, t.dark))
		}
	}
	if t.coat != s.Coat {
		t.coat = s.Coat
		systray.SetIcon(cat.TrayIconTheme(t.coat, t.dark))
	}
	if lang := t.a.lang(); lang != t.lang {
		t.lang = lang
		t.settingsItem.SetTitle(T(lang, "settings"))
		t.settingsItem.SetTooltip(T(lang, "settings_tip"))
		t.items[toggle].SetTooltip(T(lang, "showhide_tip"))
		for gi, g := range t.a.groups() {
			if gi >= len(t.parents) {
				break
			}
			t.parents[gi].SetTitle(g.title)
			for i, label := range g.labels {
				if i < len(t.kids[gi]) {
					t.kids[gi][i].SetTitle(label)
				}
			}
		}
		for i, o := range t.a.options() {
			if i < len(t.options) {
				t.options[i].SetTitle(o.label)
			}
		}
		t.items[nextAnimal].SetTitle(T(lang, "next_animal"))
		t.items[prevAnimal].SetTitle(T(lang, "prev_animal"))
		t.placeItem.SetTitle(T(lang, "place_toy"))
		t.placeItem.SetTooltip(T(lang, "place_toy_tip"))
		t.resetItem.SetTitle(T(lang, "reset"))
		t.quitItem.SetTitle(fmt.Sprintf(T(lang, "quit"), title))
	}
	systray.SetTooltip(tooltipTitle(t.lang, t.a.statusKey))
	t.items[toggle].SetTitle(t.a.pauseTitle())
	check := func(id int, yes bool) {
		item := t.items[id]
		if item.Checked() != yes {
			if yes {
				item.Check()
			} else {
				item.Uncheck()
			}
		}
	}
	for _, g := range t.a.groups() {
		for i := range g.labels {
			check(g.base+i, i == g.selected)
		}
	}
	for _, o := range t.a.options() {
		check(o.id, o.checked)
	}
}

// A separate UI thread is important on Windows. A modal tray menu must not
// block animation, and the native window must be destroyed on its owner thread.
func (a *app) resetOverlayState() {
	a.shown = false
	a.toyShown = false
	a.markerShown = false
	a.markerKey = ""
	a.markerImg = nil
	a.prevButtons = 0
	a.toyOn = false
	a.lastToy = false
	a.placingToy = false
	a.statusKey = ""
}

func (a *app) runOverlay(t *tray) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	a.refresh = t.sync
	o, err := a.open()
	if err != nil {
		return err
	}
	defer func() {
		if o != nil {
			o.close()
		}
	}()
	a.scrollCh = startInputReader()
	timer := time.NewTimer(0)
	defer timer.Stop()
	interrupts := make(chan os.Signal, 1)
	signal.Notify(interrupts, os.Interrupt)
	defer signal.Stop(interrupts)
	for {
		if o == nil {
			// The display connection can drop when the compositor restarts.
			// Keep the process and tray alive and reconnect with backoff.
			backoff := 250 * time.Millisecond
			fails := 0
			for o == nil {
				select {
				case <-interrupts:
					return nil
				case id := <-a.actions:
					if a.choose(id) {
						return nil
					}
					if id == toggle || id == placeToy {
						t.sync()
					}
				case <-time.After(backoff):
					if next, err := a.open(); err == nil {
						o = next
						a.resetOverlayState()
						timer.Reset(0)
					} else {
						fails++
						if fails == 1 || fails%10 == 0 {
							logError("display reconnect: %v", err)
						}
						if backoff < 2*time.Second {
							backoff *= 2
						}
					}
				}
			}
			continue
		}
		a.platformTick(t)
		select {
		case <-interrupts:
			return nil
		case id := <-a.actions:
			if a.choose(id) {
				return nil
			}
			if id == toggle || id == placeToy {
				t.sync()
			}
			timer.Reset(0)
		case <-timer.C:
			started := time.Now()
			status := a.statusKey
			delay, err := a.tick(o, started)
			if err == end {
				return nil
			}
			if err != nil {
				logError("overlay loop: %v; reconnecting", err)
				o.close()
				o = nil
				a.resetOverlayState()
				continue
			}
			if a.statusKey != status {
				t.sync()
			}
			timer.Reset(max(time.Millisecond, delay-time.Since(started)))
		}
	}
}

func (a *app) withTray() error {
	t := &tray{a: a, done: make(chan struct{})}
	defer close(t.done)
	if a.noTray {
		fmt.Fprintf(os.Stderr, "%s is running. Press Ctrl+C in this terminal to quit.\n", title)
		return a.runOverlay(t)
	}
	result := make(chan error, 1)
	systray.Run(func() {
		t.build()
		go func() {
			result <- a.runOverlay(t)
			systray.Quit()
		}()
	}, func() {
		select {
		case a.actions <- quit:
		default:
		}
	})
	select {
	case err := <-result:
		return err
	case <-time.After(2 * time.Second):
		return fmt.Errorf("the tray closed before the overlay stopped")
	}
}

// The desktop buffers on little-endian Windows and X11 need premultiplied BGRA.
// Two pixels are converted at once with 64-bit masks; alpha and green stay put.
func bgra(dst, src []byte) {
	i := 0
	for ; i+8 <= len(src); i += 8 {
		v := binary.LittleEndian.Uint64(src[i:])
		v = v&0xFF00FF00FF00FF00 | (v&0x00FF000000FF0000)>>16 | (v&0x000000FF000000FF)<<16
		binary.LittleEndian.PutUint64(dst[i:], v)
	}
	if i+4 <= len(src) {
		dst[i], dst[i+1], dst[i+2], dst[i+3] = src[i+2], src[i+1], src[i], src[i+3]
	}
}

func tooltipTitle(lang, key string) string {
	if key == "" {
		return title
	}
	return title + " — " + T(lang, "status_"+key)
}
