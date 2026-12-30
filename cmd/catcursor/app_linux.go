package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"os"
	"strconv"
	"strings"
	"time"

	"catcursor/internal/cat"
	"github.com/godbus/dbus/v5"
	"github.com/jezek/xgb"
	"github.com/jezek/xgb/screensaver"
	"github.com/jezek/xgb/shape"
	"github.com/jezek/xgb/xfixes"
	"github.com/jezek/xgb/xinerama"
	x "github.com/jezek/xgb/xproto"
)

type xOverlay struct {
	conn                     *xgb.Conn
	root, win                x.Window
	gc                       x.Gcontext
	pix                      x.Pixmap
	screens                  []image.Rectangle
	lastQuery                time.Time
	fallback                 image.Rectangle
	alpha, mapped, xinerama  bool
	pointerHidden            bool
	preferredScreen          int
	atomActive, atomState    x.Atom
	atomFullscreen           x.Atom
	atomWindowType           x.Atom
	atomDesktop, atomDock    x.Atom
	atomClientList           x.Atom
	atomWmName               x.Atom
	lastBlock                time.Time
	blockedState             bool
	lastPresent              time.Time
	presentState             bool
	toy                      x.Window
	toyGC                    x.Gcontext
	toyPix                   x.Pixmap
	toyPixels                []byte
	toyMapped                bool
	toyLastTop               image.Point
	toyLastW, toyLastH       int
	marker                   x.Window
	markerGC                 x.Gcontext
	markerPix                x.Pixmap
	markerPixels             []byte
	markerMapped             bool
	markerLastTop            image.Point
	markerLastW, markerLastH int
	shortcutText             string
	shortcutKey              x.Keycode
	shortcutMasks            []uint16
	shortcutGrab             bool
	shortcutHit              bool
	shortcutAt               time.Time
	ssInit, ssOK             bool
	haveIdle                 bool
	lastIdle                 uint32
	lastIdleAt               time.Time
	lastPtr                  image.Point
	lastButtons              uint8
	typingUntil              time.Time
	depth                    byte
	maxPayload               int
	pixels                   []byte
	lastTop                  image.Point
	lastSize                 int
	scale                    float64
}

func alert(string) {} // on Linux the error is printed to the launching terminal

func (a *app) run() error {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		err := fmt.Errorf("Animals cursor for Deepin needs a graphical session: X11 with DISPLAY, or Wayland with WAYLAND_DISPLAY")
		logError("display: %v", err)
		return err
	}
	if !a.noTray {
		var watcher bool
		if conn, err := dbus.SessionBus(); err == nil {
			_ = conn.BusObject().Call("org.freedesktop.DBus.NameHasOwner", 0, "org.kde.StatusNotifierWatcher").Store(&watcher)
		}
		a.noTray = !watcher
	}
	return a.withTray()
}

func (a *app) open() (overlay, error) {
	mode := strings.ToLower(strings.TrimSpace(a.backend))
	waylandWanted := mode == "wayland" || (mode == "" || mode == "auto") && os.Getenv("WAYLAND_DISPLAY") != ""
	if waylandWanted {
		w, err := openWaylandOverlay()
		if err == nil {
			return w, nil
		}
		logError("wayland overlay: %v", err)
		if mode == "wayland" || os.Getenv("DISPLAY") == "" {
			return nil, err
		}
		logError("backend: falling back to X11")
	}
	if mode == "wayland" {
		return nil, fmt.Errorf("the Wayland backend was requested but WAYLAND_DISPLAY is not set")
	}
	if os.Getenv("DISPLAY") == "" {
		if mode == "x11" {
			return nil, fmt.Errorf("the X11 backend needs DISPLAY set")
		}
		return nil, fmt.Errorf("X11 backend needs DISPLAY set (Wayland was not available)")
	}
	c, err := newX11Conn()
	if err != nil {
		err = fmt.Errorf("open X display: %w", err)
		logError("overlay: %v", err)
		return nil, err
	}
	w := &xOverlay{conn: c, scale: 1, preferredScreen: -1}
	if err = w.init(); err != nil {
		logError("overlay: %v", err)
		c.Close()
		return nil, err
	}
	return w, nil
}

func (w *xOverlay) init() error {
	c := w.conn
	setup := x.Setup(c)
	screen := setup.DefaultScreen(c)
	w.root = screen.Root
	w.fallback = image.Rect(0, 0, int(screen.WidthInPixels), int(screen.HeightInPixels))
	w.maxPayload = int(setup.MaximumRequestLength)*4 - 32
	if err := shape.Init(c); err != nil {
		return fmt.Errorf("X Shape is required for click-through: %w", err)
	}
	v, err := shape.QueryVersion(c).Reply()
	if err != nil {
		return err
	}
	if v.MajorVersion < 1 || v.MajorVersion == 1 && v.MinorVersion < 1 {
		return fmt.Errorf("click-through requires X Shape 1.1")
	}
	w.xinerama = xinerama.Init(c) == nil
	atom := func(name string) (x.Atom, error) {
		r, err := x.InternAtom(c, false, uint16(len(name)), name).Reply()
		if err != nil {
			return 0, err
		}
		return r.Atom, nil
	}
	selection, err := atom(fmt.Sprintf("_CAT_CURSOR_DESKTOP_S%d", c.DefaultScreen))
	if err != nil {
		return err
	}
	owner, err := x.GetSelectionOwner(c, selection).Reply()
	if err != nil {
		return err
	}
	if owner.Owner != 0 {
		return fmt.Errorf("%s is already running on this display", title)
	}
	cm, err := atom(fmt.Sprintf("_NET_WM_CM_S%d", c.DefaultScreen))
	if err != nil {
		return err
	}
	manager, err := x.GetSelectionOwner(c, cm).Reply()
	if err != nil {
		return err
	}
	// ARGB with a compositor, otherwise an explicit bounding shape. Never
	// map a transparent rectangle as an opaque square on bare X servers.
	depths := []byte{24, 32}
	if manager.Owner != 0 {
		depths = []byte{32, 24}
	}
	var visual x.Visualid
	for _, want := range depths {
		for _, d := range screen.AllowedDepths {
			if d.Depth != want {
				continue
			}
			for _, v := range d.Visuals {
				if v.Class == x.VisualClassTrueColor && v.RedMask == 0xff0000 && v.GreenMask == 0xff00 && v.BlueMask == 0xff {
					w.depth = want
					visual = v.VisualId
					break
				}
			}
		}
		if visual != 0 {
			break
		}
	}
	usable := false
	for _, fmt := range setup.PixmapFormats {
		if fmt.Depth == w.depth && fmt.BitsPerPixel == 32 {
			usable = true
		}
	}
	if visual == 0 || !usable || setup.ImageByteOrder != 0 {
		return fmt.Errorf("Cat Cursor requires a little-endian TrueColor X11 display")
	}
	w.alpha = w.depth == 32 && manager.Owner != 0
	cmap, err := x.NewColormapId(c)
	if err != nil {
		return err
	}
	if err = x.CreateColormapChecked(c, x.ColormapAllocNone, cmap, w.root, visual).Check(); err != nil {
		return err
	}
	w.win, err = x.NewWindowId(c)
	if err != nil {
		return err
	}
	mask := uint32(x.CwBackPixel | x.CwBorderPixel | x.CwOverrideRedirect | x.CwColormap)
	err = x.CreateWindowChecked(c, w.depth, w.win, w.root, 0, 0, 1, 1, 0, x.WindowClassInputOutput, visual, mask, []uint32{0, 0, 1, uint32(cmap)}).Check()
	if err != nil {
		return err
	}
	// Fail closed before the first map if the X server rejects empty input.
	if err = shape.RectanglesChecked(c, shape.SoSet, shape.SkInput, 0, w.win, 0, 0, nil).Check(); err != nil {
		return err
	}
	if err = x.SetSelectionOwnerChecked(c, w.win, selection, x.TimeCurrentTime).Check(); err != nil {
		return err
	}
	x.ChangeProperty(c, x.PropModeReplace, w.win, x.AtomWmName, x.AtomString, 8, uint32(len(title)), []byte(title))
	w.gc, err = x.NewGcontextId(c)
	if err != nil {
		return err
	}
	if err = x.CreateGCChecked(c, w.gc, x.Drawable(w.win), 0, nil).Check(); err != nil {
		return err
	}
	// A second small click-through window shows a toy placed on the desktop.
	if w.toy, err = x.NewWindowId(c); err != nil {
		return err
	}
	err = x.CreateWindowChecked(c, w.depth, w.toy, w.root, 0, 0, 1, 1, 0, x.WindowClassInputOutput, visual, mask, []uint32{0, 0, 1, uint32(cmap)}).Check()
	if err != nil {
		return err
	}
	if err = shape.RectanglesChecked(c, shape.SoSet, shape.SkInput, 0, w.toy, 0, 0, nil).Check(); err != nil {
		return err
	}
	x.ChangeProperty(c, x.PropModeReplace, w.toy, x.AtomWmName, x.AtomString, 8, uint32(len(title+" toy")), []byte(title+" toy"))
	if w.toyGC, err = x.NewGcontextId(c); err != nil {
		return err
	}
	if err = x.CreateGCChecked(c, w.toyGC, x.Drawable(w.toy), 0, nil).Check(); err != nil {
		return err
	}
	// A third small click-through window shows the pointer marker.
	if w.marker, err = x.NewWindowId(c); err != nil {
		return err
	}
	err = x.CreateWindowChecked(c, w.depth, w.marker, w.root, 0, 0, 1, 1, 0, x.WindowClassInputOutput, visual, mask, []uint32{0, 0, 1, uint32(cmap)}).Check()
	if err != nil {
		return err
	}
	if err = shape.RectanglesChecked(c, shape.SoSet, shape.SkInput, 0, w.marker, 0, 0, nil).Check(); err != nil {
		return err
	}
	x.ChangeProperty(c, x.PropModeReplace, w.marker, x.AtomWmName, x.AtomString, 8, uint32(len(title+" marker")), []byte(title+" marker"))
	if w.markerGC, err = x.NewGcontextId(c); err != nil {
		return err
	}
	if err = x.CreateGCChecked(c, w.markerGC, x.Drawable(w.marker), 0, nil).Check(); err != nil {
		return err
	}
	if scale, err := strconv.ParseFloat(os.Getenv("GDK_SCALE"), 64); err == nil && scale >= 1 && scale <= 4 {
		w.scale = scale
	}
	for _, a := range []struct {
		name string
		dst  *x.Atom
	}{
		{"_NET_ACTIVE_WINDOW", &w.atomActive},
		{"_NET_WM_STATE", &w.atomState},
		{"_NET_WM_STATE_FULLSCREEN", &w.atomFullscreen},
		{"_NET_WM_WINDOW_TYPE", &w.atomWindowType},
		{"_NET_WM_WINDOW_TYPE_DESKTOP", &w.atomDesktop},
		{"_NET_WM_WINDOW_TYPE_DOCK", &w.atomDock},
		{"_NET_CLIENT_LIST", &w.atomClientList},
		{"_NET_WM_NAME", &w.atomWmName},
	} {
		if atom, err := x.InternAtom(c, false, uint16(len(a.name)), a.name).Reply(); err == nil {
			*a.dst = atom.Atom
		}
	}
	return nil
}

func (w *xOverlay) displays() {
	w.lastQuery = time.Now()
	w.screens = nil
	if w.xinerama {
		if info, err := xinerama.QueryScreens(w.conn).Reply(); err == nil {
			for _, s := range info.ScreenInfo {
				r := image.Rect(0, 0, int(s.Width), int(s.Height)).Add(image.Pt(int(s.XOrg), int(s.YOrg)))
				w.screens = append(w.screens, r)
			}
		}
	}
	if g, err := x.GetGeometry(w.conn, x.Drawable(w.root)).Reply(); err == nil {
		w.fallback = image.Rect(0, 0, int(g.Width), int(g.Height))
	}
}
func (w *xOverlay) sample() (cat.Sample, bool, error) {
	for {
		event, err := w.conn.PollForEvent()
		if err != nil {
			return cat.Sample{}, false, err
		}
		if event == nil {
			break
		}
		switch ev := event.(type) {
		case x.SelectionClearEvent:
			return cat.Sample{}, false, end
		case x.KeyPressEvent:
			if w.shortcutGrab && ev.Detail == w.shortcutKey {
				now := time.Now()
				if now.Sub(w.shortcutAt) > 250*time.Millisecond {
					w.shortcutHit = true
				}
				w.shortcutAt = now
			}
		case x.MappingNotifyEvent:
			// Force the shortcut to be mapped again on the next tick.
			w.shortcutText = "\x00"
		}
	}
	if time.Since(w.lastQuery) > 2*time.Second {
		w.displays()
	}
	p, err := x.QueryPointer(w.conn, w.root).Reply()
	if err != nil {
		return cat.Sample{}, false, err
	}
	m := cat.Sample{Pointer: image.Pt(int(p.RootX), int(p.RootY)), Screen: w.fallback, Scale: w.scale}
	for _, r := range w.screens {
		if m.Pointer.In(r) {
			m.Screen = r
			break
		}
	}
	if w.preferredScreen >= 0 {
		if w.preferredScreen < len(w.screens) {
			m.Start = w.screens[w.preferredScreen]
		} else if w.preferredScreen == 0 {
			m.Start = w.fallback
		}
	}
	if p.Mask&x.ButtonMask1 != 0 {
		m.Buttons |= cat.Primary
	}
	if p.Mask&x.ButtonMask3 != 0 {
		m.Buttons |= cat.Secondary
	}
	if p.Mask&x.ButtonMask2 != 0 {
		m.Buttons |= cat.Middle
	}
	w.updateTyping(m.Pointer, m.Buttons)
	return m, p.SameScreen, nil
}

// updateTyping notices keyboard activity without reading keys. The X
// screensaver idle counter resets for mouse or keyboard input; a reset while
// the pointer and buttons stay still therefore means typing.
func (w *xOverlay) updateTyping(pointer image.Point, buttons uint8) {
	now := time.Now()
	if !w.ssInit {
		w.ssInit = true
		w.ssOK = screensaver.Init(w.conn) == nil
		if !w.ssOK {
			logError("typing: X screensaver extension unavailable; hide while typing is off")
		}
	}
	if w.ssOK && now.Sub(w.lastIdleAt) >= 60*time.Millisecond {
		w.lastIdleAt = now
		if info, err := screensaver.QueryInfo(w.conn, x.Drawable(w.root)).Reply(); err == nil && info != nil {
			idle := info.MsSinceUserInput
			if w.haveIdle && w.lastIdle > idle+150 && pointer == w.lastPtr && buttons == w.lastButtons {
				w.typingUntil = now.Add(1200 * time.Millisecond)
			}
			w.lastIdle, w.haveIdle = idle, true
		}
	}
	w.lastPtr, w.lastButtons = pointer, buttons
}

func (w *xOverlay) typing() bool { return time.Now().Before(w.typingUntil) }

// setShortcut registers or clears the global show/hide key on the root window.
func (w *xOverlay) setShortcut(text string) {
	if text == w.shortcutText {
		return
	}
	w.ungrabShortcut()
	w.shortcutText = text
	w.shortcutKey = 0
	w.shortcutGrab = false
	if text == "" || text == "\x00" {
		return
	}
	sc, ok := cat.ParseShortcut(text)
	if !ok {
		logError("shortcut: unsupported shortcut %q", text)
		return
	}
	kc, ok := w.keycode(sc)
	if !ok {
		logError("shortcut: no keycode for %q", text)
		return
	}
	base := uint16(0)
	if sc.Ctrl {
		base |= x.ModMaskControl
	}
	if sc.Alt {
		base |= x.ModMask1
	}
	if sc.Shift {
		base |= x.ModMaskShift
	}
	if sc.Meta {
		base |= x.ModMask4
	}
	// Grab every Caps Lock and Num Lock combination so the shortcut still
	// works when either lock is on.
	extras := []uint16{0, x.ModMaskLock, x.ModMask2, x.ModMaskLock | x.ModMask2}
	for _, extra := range extras {
		mods := base | extra
		if err := x.GrabKeyChecked(w.conn, false, w.root, mods, kc, x.GrabModeAsync, x.GrabModeAsync).Check(); err != nil {
			logError("shortcut: cannot grab %q: %v", text, err)
			w.ungrabShortcut()
			return
		}
		w.shortcutMasks = append(w.shortcutMasks, mods)
	}
	w.shortcutKey = kc
	w.shortcutGrab = true
}

func (w *xOverlay) ungrabShortcut() {
	if len(w.shortcutMasks) > 0 && w.shortcutKey != 0 {
		for _, mods := range w.shortcutMasks {
			x.UngrabKey(w.conn, w.shortcutKey, w.root, mods)
		}
	}
	w.shortcutMasks = nil
	w.shortcutGrab = false
}

func (w *xOverlay) takeShortcut() bool {
	hit := w.shortcutHit
	w.shortcutHit = false
	return hit
}

func (w *xOverlay) keycode(sc cat.Shortcut) (x.Keycode, bool) {
	var sym x.Keysym
	switch sc.Key {
	case "SPACE":
		sym = 0x20
	case "TAB":
		sym = 0xff09
	case "RETURN":
		sym = 0xff0d
	case "ESC":
		sym = 0xff1b
	case "BACKSPACE":
		sym = 0xff08
	case "DELETE":
		sym = 0xffff
	case "HOME":
		sym = 0xff50
	case "END":
		sym = 0xff57
	case "PAGEUP":
		sym = 0xff55
	case "PAGEDOWN":
		sym = 0xff56
	case "UP":
		sym = 0xff52
	case "DOWN":
		sym = 0xff54
	case "LEFT":
		sym = 0xff51
	case "RIGHT":
		sym = 0xff53
	case "INSERT":
		sym = 0xff63
	default:
		if len(sc.Key) == 1 {
			c := sc.Key[0]
			if c >= 'A' && c <= 'Z' {
				c += 'a' - 'A'
			}
			sym = x.Keysym(c)
		} else if len(sc.Key) >= 2 && sc.Key[0] == 'F' {
			n := 0
			for _, r := range sc.Key[1:] {
				n = n*10 + int(r-'0')
			}
			if n >= 1 && n <= 24 {
				sym = x.Keysym(0xffbe + n - 1)
			}
		}
	}
	if sym == 0 {
		return 0, false
	}
	setup := x.Setup(w.conn)
	count := int(setup.MaxKeycode-setup.MinKeycode) + 1
	km, err := x.GetKeyboardMapping(w.conn, setup.MinKeycode, byte(count)).Reply()
	if err != nil || km == nil || km.KeysymsPerKeycode == 0 {
		return 0, false
	}
	per := int(km.KeysymsPerKeycode)
	for i, s := range km.Keysyms {
		if s == sym {
			return x.Keycode(int(setup.MinKeycode) + i/per), true
		}
	}
	return 0, false
}

// setPreferredScreen selects the screen used for the starting position.
func (w *xOverlay) setPreferredScreen(index int) {
	w.preferredScreen = index
}

// blocked reports a fullscreen window above the overlay, such as a video
// player or a presentation. The companion hides while it is active.
func (w *xOverlay) blocked() bool {
	if time.Since(w.lastBlock) < 300*time.Millisecond {
		return w.blockedState
	}
	w.lastBlock = time.Now()
	w.blockedState = false
	if w.atomActive == 0 || w.atomState == 0 {
		return false
	}
	prop, err := x.GetProperty(w.conn, false, w.root, w.atomActive, x.AtomWindow, 0, 1).Reply()
	if err != nil || prop.Format != 32 || len(prop.Value) < 4 {
		return false
	}
	active := x.Window(binary.LittleEndian.Uint32(prop.Value))
	if active == 0 || active == w.win {
		return false
	}
	// Clicking the desktop activates the desktop window, which covers the
	// whole screen. It is not a fullscreen app and must not hide the pet.
	if w.atomWindowType != 0 {
		typ, err := x.GetProperty(w.conn, false, active, w.atomWindowType, x.AtomAtom, 0, 16).Reply()
		if err == nil && typ.Format == 32 {
			for i := 0; i+4 <= len(typ.Value); i += 4 {
				a := x.Atom(binary.LittleEndian.Uint32(typ.Value[i:]))
				if a == w.atomDesktop || a == w.atomDock {
					return false
				}
			}
		}
	}
	if w.atomFullscreen != 0 {
		state, err := x.GetProperty(w.conn, false, active, w.atomState, x.AtomAtom, 0, 64).Reply()
		if err == nil && state.Format == 32 {
			for i := 0; i+4 <= len(state.Value); i += 4 {
				if x.Atom(binary.LittleEndian.Uint32(state.Value[i:])) == w.atomFullscreen {
					w.blockedState = true
					return true
				}
			}
		}
	}
	// Fallback for windows that cover a whole screen without the state atom.
	g, err := x.GetGeometry(w.conn, x.Drawable(active)).Reply()
	if err != nil || g.Width == 0 || g.Height == 0 {
		return false
	}
	tr, err := x.TranslateCoordinates(w.conn, active, w.root, 0, 0).Reply()
	if err != nil {
		return false
	}
	win := image.Rect(int(tr.DstX), int(tr.DstY), int(tr.DstX)+int(g.Width), int(tr.DstY)+int(g.Height))
	screens := w.screens
	if len(screens) == 0 {
		screens = []image.Rectangle{w.fallback}
	}
	for _, screen := range screens {
		if win.Min.X <= screen.Min.X && win.Min.Y <= screen.Min.Y &&
			win.Max.X >= screen.Max.X && win.Max.Y >= screen.Max.Y {
			w.blockedState = true
			break
		}
	}
	return w.blockedState
}

// windowText reads the WM_CLASS and window title used to spot meetings and
// active screen sharing.
func (w *xOverlay) windowText(win x.Window) (class, title string) {
	if prop, err := x.GetProperty(w.conn, false, win, x.AtomWmClass, x.AtomString, 0, 256).Reply(); err == nil && prop.Format == 8 {
		var parts []string
		for _, part := range bytes.Split(prop.Value, []byte{0}) {
			if len(part) > 0 {
				parts = append(parts, string(part))
			}
		}
		class = strings.Join(parts, " ")
	}
	readTitle := func(atom x.Atom) string {
		if atom == 0 {
			return ""
		}
		prop, err := x.GetProperty(w.conn, false, win, atom, x.AtomAny, 0, 512).Reply()
		if err != nil || prop.Format != 8 || len(prop.Value) == 0 {
			return ""
		}
		return string(prop.Value)
	}
	title = readTitle(w.atomWmName)
	if title == "" {
		title = readTitle(x.AtomWmName)
	}
	return class, title
}

// presenting reports a meeting, screen sharing or recording window so the
// companion can pause and resume automatically when it closes.
func (w *xOverlay) presenting() bool {
	if time.Since(w.lastPresent) < 1200*time.Millisecond {
		return w.presentState
	}
	w.lastPresent = time.Now()
	w.presentState = false
	if w.atomClientList == 0 {
		return false
	}
	prop, err := x.GetProperty(w.conn, false, w.root, w.atomClientList, x.AtomWindow, 0, 256).Reply()
	if err != nil || prop.Format != 32 {
		return false
	}
	for i := 0; i+4 <= len(prop.Value); i += 4 {
		win := x.Window(binary.LittleEndian.Uint32(prop.Value[i:]))
		if win == 0 || win == w.win || win == w.toy {
			continue
		}
		class, title := w.windowText(win)
		if presentationMatch(class, title) {
			w.presentState = true
			break
		}
	}
	return w.presentState
}

// The Shape input region stays empty whether or not a compositor is active.
func silhouette(img *image.RGBA) []x.Rectangle {
	spans := make([]x.Rectangle, 0, img.Rect.Dy()*3)
	for j := 0; j < img.Rect.Dy(); j++ {
		first := -1
		for i := 0; i <= img.Rect.Dx(); i++ {
			ink := i < img.Rect.Dx() && img.Pix[j*img.Stride+i*4+3] >= 128
			if ink && first < 0 {
				first = i
			}
			if !ink && first >= 0 {
				spans = append(spans, x.Rectangle{X: int16(first), Y: int16(j), Width: uint16(i - first), Height: 1})
				first = -1
			}
		}
	}
	return spans
}

func (w *xOverlay) paint(img *image.RGBA, top image.Point, redraw bool) error {
	c := w.conn
	n := img.Rect.Dx()
	resized := len(w.pixels) != len(img.Pix)
	if resized {
		if w.pix != 0 {
			x.FreePixmap(c, w.pix)
		}
		pix, err := x.NewPixmapId(c)
		if err != nil {
			return err
		}
		if err = x.CreatePixmapChecked(c, w.depth, pix, x.Drawable(w.win), uint16(n), uint16(n)).Check(); err != nil {
			return err
		}
		w.pix = pix
		w.pixels = make([]byte, len(img.Pix))
	}
	if redraw || resized {
		bgra(w.pixels, img.Pix)
		rows := w.maxPayload / img.Stride
		if rows < 1 {
			return fmt.Errorf("X11 server image limit too small")
		}
		for y := 0; y < n; y += rows {
			h := min(rows, n-y)
			x.PutImage(c, x.ImageFormatZPixmap, x.Drawable(w.pix), w.gc, uint16(n), uint16(h), 0, int16(y), 0, w.depth, w.pixels[y*img.Stride:(y+h)*img.Stride])
		}
		if !w.alpha {
			shape.Rectangles(c, shape.SoSet, shape.SkBounding, 0, w.win, 0, 0, silhouette(img))
		}
	}
	if resized {
		// The background pixmap only changes when a new X pixmap is made.
		x.ChangeWindowAttributes(c, w.win, x.CwBackPixmap, []uint32{uint32(w.pix)})
	}
	// Animation frames often keep the same window box. Only move or resize
	// the window when the box changes; clicks call raise() separately.
	if !w.mapped || top != w.lastTop || n != w.lastSize {
		x.ConfigureWindow(c, w.win, x.ConfigWindowX|x.ConfigWindowY|x.ConfigWindowWidth|x.ConfigWindowHeight|x.ConfigWindowStackMode,
			[]uint32{uint32(top.X), uint32(top.Y), uint32(n), uint32(n), x.StackModeAbove})
		w.lastTop, w.lastSize = top, n
	}
	if !w.mapped {
		x.MapWindow(c, w.win)
		w.mapped = true
	}
	if redraw || resized {
		x.ClearArea(c, false, w.win, 0, 0, 0, 0)
	}
	return nil
}
func (w *xOverlay) hide() { x.UnmapWindow(w.conn, w.win); w.mapped = false }

// raise keeps the override-redirect overlay above windows that the window
// manager raises after a click on the desktop.
func (w *xOverlay) raise() {
	if w.mapped {
		x.ConfigureWindow(w.conn, w.win, x.ConfigWindowStackMode, []uint32{uint32(x.StackModeAbove)})
	}
}

// setPointerHidden hides the X11 cursor for the whole screen while the
// overlay is active. XFixes keeps a hide counter, so ShowCursor must be called
// once per hide.
func (w *xOverlay) setPointerHidden(hide bool) {
	if hide == w.pointerHidden {
		return
	}
	if hide {
		if err := xfixes.Init(w.conn); err != nil {
			return
		}
		// HideCursor needs a negotiated XFixes version of at least 4.0;
		// without QueryVersion the server rejects it with BadRequest.
		if _, err := xfixes.QueryVersion(w.conn, 4, 0).Reply(); err != nil {
			return
		}
		if err := xfixes.HideCursorChecked(w.conn, w.root).Check(); err != nil {
			return
		}
		w.pointerHidden = true
		return
	}
	if err := xfixes.ShowCursorChecked(w.conn, w.root).Check(); err != nil {
		return
	}
	w.pointerHidden = false
}

// showToy paints a placed toy in its own click-through window.
func (w *xOverlay) showToy(img *image.RGBA, top image.Point) {
	c := w.conn
	n, m := img.Rect.Dx(), img.Rect.Dy()
	resized := len(w.toyPixels) != len(img.Pix) || w.toyLastW != n || w.toyLastH != m
	if resized {
		if w.toyPix != 0 {
			x.FreePixmap(c, w.toyPix)
		}
		pix, err := x.NewPixmapId(c)
		if err != nil {
			return
		}
		if err = x.CreatePixmapChecked(c, w.depth, pix, x.Drawable(w.toy), uint16(n), uint16(m)).Check(); err != nil {
			return
		}
		w.toyPix = pix
		w.toyPixels = make([]byte, len(img.Pix))
	}
	bgra(w.toyPixels, img.Pix)
	rows := w.maxPayload / img.Stride
	if rows < 1 {
		return
	}
	for y := 0; y < m; y += rows {
		h := min(rows, m-y)
		x.PutImage(c, x.ImageFormatZPixmap, x.Drawable(w.toyPix), w.toyGC, uint16(n), uint16(h), 0, int16(y), 0, w.depth, w.toyPixels[y*img.Stride:(y+h)*img.Stride])
	}
	if !w.alpha {
		shape.Rectangles(c, shape.SoSet, shape.SkBounding, 0, w.toy, 0, 0, silhouette(img))
	}
	if resized {
		x.ChangeWindowAttributes(c, w.toy, x.CwBackPixmap, []uint32{uint32(w.toyPix)})
	}
	if !w.toyMapped || top != w.toyLastTop || n != w.toyLastW || m != w.toyLastH {
		x.ConfigureWindow(c, w.toy, x.ConfigWindowX|x.ConfigWindowY|x.ConfigWindowWidth|x.ConfigWindowHeight|x.ConfigWindowStackMode,
			[]uint32{uint32(top.X), uint32(top.Y), uint32(n), uint32(m), x.StackModeAbove})
		w.toyLastTop, w.toyLastW, w.toyLastH = top, n, m
	}
	if !w.toyMapped {
		x.MapWindow(c, w.toy)
		w.toyMapped = true
	}
	x.ClearArea(c, false, w.toy, 0, 0, 0, 0)
}

func (w *xOverlay) hideToy() {
	if w.toyMapped {
		x.UnmapWindow(w.conn, w.toy)
		w.toyMapped = false
	}
}

// showMarker paints the pointer marker in its own click-through window, above
// the companion so the exact click point stays visible.
func (w *xOverlay) showMarker(img *image.RGBA, top image.Point) {
	c := w.conn
	n, m := img.Rect.Dx(), img.Rect.Dy()
	resized := len(w.markerPixels) != len(img.Pix) || w.markerLastW != n || w.markerLastH != m
	if resized {
		if w.markerPix != 0 {
			x.FreePixmap(c, w.markerPix)
		}
		pix, err := x.NewPixmapId(c)
		if err != nil {
			return
		}
		if err = x.CreatePixmapChecked(c, w.depth, pix, x.Drawable(w.marker), uint16(n), uint16(m)).Check(); err != nil {
			return
		}
		w.markerPix = pix
		w.markerPixels = make([]byte, len(img.Pix))
	}
	bgra(w.markerPixels, img.Pix)
	rows := w.maxPayload / img.Stride
	if rows < 1 {
		return
	}
	for y := 0; y < m; y += rows {
		h := min(rows, m-y)
		x.PutImage(c, x.ImageFormatZPixmap, x.Drawable(w.markerPix), w.markerGC, uint16(n), uint16(h), 0, int16(y), 0, w.depth, w.markerPixels[y*img.Stride:(y+h)*img.Stride])
	}
	if !w.alpha {
		shape.Rectangles(c, shape.SoSet, shape.SkBounding, 0, w.marker, 0, 0, silhouette(img))
	}
	if resized {
		x.ChangeWindowAttributes(c, w.marker, x.CwBackPixmap, []uint32{uint32(w.markerPix)})
	}
	if !w.markerMapped || top != w.markerLastTop || n != w.markerLastW || m != w.markerLastH {
		x.ConfigureWindow(c, w.marker, x.ConfigWindowX|x.ConfigWindowY|x.ConfigWindowWidth|x.ConfigWindowHeight|x.ConfigWindowStackMode,
			[]uint32{uint32(top.X), uint32(top.Y), uint32(n), uint32(m), x.StackModeAbove})
		w.markerLastTop, w.markerLastW, w.markerLastH = top, n, m
	} else if w.markerMapped {
		// Keep the marker above the main overlay after the companion moves.
		x.ConfigureWindow(c, w.marker, x.ConfigWindowStackMode, []uint32{uint32(x.StackModeAbove)})
	}
	if !w.markerMapped {
		x.MapWindow(c, w.marker)
		w.markerMapped = true
	}
	x.ClearArea(c, false, w.marker, 0, 0, 0, 0)
}

func (w *xOverlay) hideMarker() {
	if w.markerMapped {
		x.UnmapWindow(w.conn, w.marker)
		w.markerMapped = false
	}
}

func (w *xOverlay) close() {
	if w.pointerHidden {
		w.setPointerHidden(false)
	}
	w.ungrabShortcut()
	w.hideToy()
	w.hideMarker()
	w.conn.Close()
}
