// Cat Cursor is a local, click-through pointer companion. Platform files own
// their windows; input samples, preferences and the animation are shared.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/draw"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"catcursor/internal/cat"
	"catcursor/internal/panel"
)

const title = "Animals cursor for Deepin"
const version = "1.2.0"

type overlay interface {
	sample() (cat.Sample, bool, error)
	paint(*image.RGBA, image.Point, bool) error
	hide()
	close()
}

// pointerHider is implemented by the X11 backend to hide the system pointer
// while the companion is visible.
type pointerHider interface {
	setPointerHidden(bool)
}

// screenAware lets the app choose the screen used for the starting position.
type screenAware interface {
	setPreferredScreen(int)
}

// blocker reports a fullscreen window (video, presentation) above the overlay.
type blocker interface {
	blocked() bool
}

// raiser keeps the overlay above windows raised by a desktop click.
type raiser interface {
	raise()
}

// presenter reports a meeting or screen sharing window.
type presenter interface {
	presenting() bool
}

// toySurface draws a toy placed at a fixed desktop point.
type toySurface interface {
	showToy(*image.RGBA, image.Point)
	hideToy()
}

// markSurface draws the small pointer marker in its own click-through window.
type markSurface interface {
	showMarker(*image.RGBA, image.Point)
	hideMarker()
}

// shortcutSurface registers the global show/hide shortcut and reports presses.
type shortcutSurface interface {
	setShortcut(string)
	takeShortcut() bool
}

// typingDetector reports keyboard activity while the pointer stays still.
type typingDetector interface {
	typing() bool
}

type app struct {
	settings              cat.Settings
	config                string
	paused, smoke, noTray bool
	start, last           time.Time
	follower              cat.Follower
	second                cat.Follower
	renderer              cat.Renderer
	renderer2             cat.Renderer
	lastScene             cat.Scene
	lastScene2            cat.Scene
	combined              *image.RGBA
	statusKey             string
	shown                 bool
	frames                int
	actions               chan int
	editor                panel.Model
	preview               panel.Preview
	openPanel             bool
	refresh               func()
	lastSound             time.Time
	prevButtons           uint8
	lastAct               cat.Action
	toyOn, lastToy        bool
	toyShown              bool
	placingToy            bool
	scrollCh              <-chan int
	scrollPending         int
	markerShown           bool
	markerKey             string
	markerImg             *image.RGBA
	backend               string
}

func preferences() (cat.Settings, string) {
	s := cat.Defaults()
	root, err := os.UserConfigDir()
	if err != nil {
		return s, ""
	}
	path := filepath.Join(root, "cat-cursor-desktop", "preferences.json")
	data, err := os.ReadFile(path)
	if err == nil && (json.Unmarshal(data, &s) != nil || !s.Valid()) {
		s = cat.Defaults()
	}
	return s, path
}

func save(s cat.Settings, path string) error {
	if path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	bytes, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), "prefs-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(append(bytes, '\n'))
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func main() {
	s, path := preferences()
	a := &app{settings: s, config: path, actions: make(chan int, 16)}
	flag.BoolVar(&a.smoke, "smoke", false, "run briefly and exit without saving changes")
	flag.BoolVar(&a.noTray, "no-tray", false, "run from a Linux terminal without a tray icon")
	flag.BoolVar(&a.openPanel, "settings", false, "open the settings window at launch")
	flag.StringVar(&a.backend, "backend", "", "display backend: auto, x11 or wayland")
	showVersion := flag.Bool("version", false, "show the version and exit")
	animal := flag.String("animal", "", "black, orange, dog, fox or any other animal in the settings, such as red-panda")
	flag.StringVar(animal, "coat", "", "same as --animal")
	size := flag.String("size", "", "small, medium, large or extra")
	gap := flag.String("gap", "", "close, normal or wide")
	speed := flag.String("speed", "", "slow, quick or instant")
	flag.BoolVar(&a.settings.NoSleep, "no-sleep", s.NoSleep, "stay awake when idle")
	flag.BoolVar(&a.settings.Still, "still", s.Still, "disable animation and follow without delay")
	testSound := flag.Bool("test-sound", false, "play the short sounds and exit")
	flag.Parse()
	if *showVersion {
		fmt.Println(title, version)
		return
	}
	a.backend = strings.ToLower(strings.TrimSpace(a.backend))
	if a.backend != "" && a.backend != "auto" && a.backend != "x11" && a.backend != "wayland" {
		fmt.Fprintln(os.Stderr, "Invalid --backend. Choose auto, x11 or wayland.")
		os.Exit(2)
	}
	if *testSound {
		testSounds(s.Volume)
		return
	}
	if !a.smoke && path != "" {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			a.openPanel = true
		}
	}
	pick := func(name, value string, options []string, d int) int {
		if value == "" {
			return d
		}
		for i, v := range options {
			if v == strings.ToLower(value) {
				return i
			}
		}
		fmt.Fprintf(os.Stderr, "Invalid --%s. Choose %s.\n", name, strings.Join(options, ", "))
		os.Exit(2)
		return d
	}
	var animals []string
	for i := 0; i < cat.Coats; i++ {
		c := cat.Coat(i)
		name := strings.ReplaceAll(strings.ToLower(c.Name()), " ", "-")
		switch c {
		case cat.Black:
			name = "black"
		case cat.Ginger:
			name = "orange"
		}
		animals = append(animals, name)
	}
	a.settings.Coat = cat.Coat(pick("animal", *animal, animals, int(s.Coat)))
	if *size != "" {
		a.settings.Size = cat.Heights[pick("size", *size, []string{"small", "medium", "large", "extra"}, 1)]
	}
	if *gap != "" {
		a.settings.Gap = cat.Gaps[pick("gap", *gap, []string{"close", "normal", "wide"}, 1)]
	}
	if *speed != "" {
		a.settings.Speed = cat.Speeds[pick("speed", *speed, []string{"slow", "quick", "instant"}, 1)]
	}
	if a.smoke {
		a.config = ""
	}
	if err := a.run(); err != nil {
		logError("startup: %v", err)
		fmt.Fprintln(os.Stderr, err)
		if !a.smoke {
			alert(err.Error())
		}
		os.Exit(1)
	}
	if a.smoke {
		if a.frames == 0 {
			fmt.Fprintln(os.Stderr, "No visible frames were drawn")
			os.Exit(1)
		}
		fmt.Printf("Rendered %d frames and closed.\n", a.frames)
	}
}

var end = errors.New("finished")

// takeScroll drains wheel steps collected by the /dev/input reader.
func (a *app) takeScroll() int {
	if a.scrollCh != nil {
		for {
			select {
			case d := <-a.scrollCh:
				a.scrollPending += d
			default:
				n := a.scrollPending
				a.scrollPending = 0
				return n
			}
		}
	}
	n := a.scrollPending
	a.scrollPending = 0
	return n
}

// tick must run on the thread that owns the native overlay. Hidden cursors,
// locked sessions and pauses must never leave a stray cat on screen.
func (a *app) tick(o overlay, now time.Time) (time.Duration, error) {
	if a.start.IsZero() {
		a.start = now
	}
	if a.smoke && now.Sub(a.start) > 2*time.Second {
		return 0, end
	}
	if sa, ok := o.(screenAware); ok {
		sa.setPreferredScreen(a.settings.Screen)
	}
	if sc, ok := o.(shortcutSurface); ok {
		shortcut := ""
		if a.settings.ShortcutEnabled {
			shortcut = a.settings.Shortcut
		}
		sc.setShortcut(shortcut)
		if sc.takeShortcut() {
			a.paused = !a.paused
		}
	}
	hiddenByFullscreen := false
	if a.settings.HideFullscreen {
		if b, ok := o.(blocker); ok {
			hiddenByFullscreen = b.blocked()
		}
	}
	hiddenByPresentation := false
	if a.settings.PresentMode {
		if p, ok := o.(presenter); ok {
			hiddenByPresentation = p.presenting()
		}
	}
	sample, visible, err := o.sample()
	if err != nil {
		return 0, err
	}
	hiddenByTyping := false
	if a.settings.HideTyping {
		if tr, ok := o.(typingDetector); ok {
			hiddenByTyping = tr.typing()
		}
	}
	onlyTyping := hiddenByTyping && visible && !a.paused && !hiddenByFullscreen && !hiddenByPresentation
	if !visible || a.paused || hiddenByFullscreen || hiddenByPresentation || hiddenByTyping {
		if h, ok := o.(pointerHider); ok {
			h.setPointerHidden(false)
		}
		if a.shown {
			o.hide()
			a.shown = false
		}
		if t, ok := o.(toySurface); ok {
			t.hideToy()
		}
		if m, ok := o.(markSurface); ok && a.markerShown {
			m.hideMarker()
		}
		a.markerShown = false
		a.toyShown = false
		a.prevButtons = 0
		a.toyOn, a.lastToy = false, false
		a.placingToy = false
		if onlyTyping {
			// Typing hides the companion briefly without restarting its
			// position or its current animation.
			a.last = now
			a.statusKey = "discreet"
			a.takeScroll()
			if a.editor.Visible {
				return 40 * time.Millisecond, nil
			}
			return 120 * time.Millisecond, nil
		}
		a.follower = cat.Follower{}
		a.second = cat.Follower{}
		a.statusKey = "paused"
		if hiddenByPresentation {
			a.statusKey = "presenting"
		}
		a.takeScroll() // discard wheel events while hidden
		if a.editor.Visible {
			return 40 * time.Millisecond, nil
		}
		return 180 * time.Millisecond, nil
	}
	if h, ok := o.(pointerHider); ok {
		h.setPointerHidden(a.settings.HidePointer)
	}
	sample.Scroll = a.takeScroll()
	sample.Now = now
	press := sample.Buttons &^ a.prevButtons
	if a.placingToy {
		if press&cat.Primary != 0 {
			a.follower.PlaceToy(sample.Pointer)
			a.placingToy = false
			a.prevButtons = sample.Buttons
		} else if press&cat.Secondary != 0 {
			a.placingToy = false
			a.prevButtons = sample.Buttons
		}
	}
	dt := now.Sub(a.last).Seconds()
	a.last = now
	sc := a.follower.Advance(dt, sample, a.settings)
	accessory := uint8(0)
	if a.settings.Seasonal {
		accessory = cat.SeasonalAccessory(now)
	}
	palette := cat.ColorThemeIndex(a.settings.CoatTheme)
	sc.Pose.Accessory, sc.Pose.Palette = accessory, palette
	size := a.settings.Size
	if a.settings.FreeRoam {
		size = a.settings.RoamSize
	}
	hasSecond := a.settings.SecondCoat >= 0 && a.settings.SecondCoat < cat.Coats
	var sc2 cat.Scene
	settings2 := a.settings
	if hasSecond {
		settings2.Coat = cat.Coat(a.settings.SecondCoat)
		settings2.Speed = max(0, a.settings.Speed-18)
		settings2.Toys = false
		settings2.FreeRoam = false
		settings2.Size = size
		// The second companion follows a point behind the first one, so it
		// trails the leader and never sits on top of it.
		sample2 := sample
		sample2.Buttons = 0
		sample2.Scroll = 0
		sample2.Start = image.Rectangle{}
		sample2.Screen = sc.Screen
		height := min(384, int(math.Round(float64(size)*sample.Scale)))
		if height < 32 {
			height = 32
		}
		sample2.Pointer = a.follower.TrailPoint(float64(height))
		sc2 = a.second.Advance(dt, sample2, settings2)
		sc2.Pose.Accessory, sc2.Pose.Palette = accessory, palette
	} else {
		a.second = cat.Follower{}
	}
	down := sample.Buttons &^ a.prevButtons
	a.prevButtons = sample.Buttons
	if down != 0 {
		if r, ok := o.(raiser); ok {
			r.raise()
		}
		if !a.settings.FreeRoam {
			a.playSound("tap")
		}
	}
	if sc.Toy && !a.toyOn {
		a.playSound("toy")
	}
	a.toyOn = sc.Toy
	if sc.Pose.Action == cat.Sleep && a.lastAct != cat.Sleep {
		a.playSound("nap")
	}
	if sc.Pose.Action == cat.Purr && a.lastAct != cat.Purr {
		a.playSound("purr")
	}
	a.lastAct = sc.Pose.Action
	if a.placingToy {
		a.statusKey = "placing"
	} else if sc.Pose.Action == cat.Sleep {
		a.statusKey = "sleeping"
	} else {
		a.statusKey = "active"
	}
	// Draw only when the visible scene changes. The frame timer keeps its
	// cadence, so movement and animation stay smooth.
	changed := !a.shown || sc != a.lastScene || hasSecond && sc2 != a.lastScene2
	if changed {
		redraw := !a.shown || sc.Height != a.lastScene.Height || sc.Pose != a.lastScene.Pose || sc.Toy || a.lastToy || hasSecond
		fr := a.renderer.Render(sc.Pose, sc.Height)
		img := fr.Image
		screen := sc.Screen
		top := fr.Place(sc.Origin, screen)
		if sc.Toy || hasSecond {
			union := fr.Image.Rect
			var fr2 cat.Frame
			var offset image.Point
			if hasSecond {
				fr2 = a.renderer2.Render(sc2.Pose, sc2.Height)
				offset = fr2.Place(sc2.Origin, screen).Sub(top)
				union = union.Union(fr2.Image.Rect.Add(offset))
			}
			// The second animal can lag far behind after a fast move or a
			// sudden turn. Keep both companions inside one square canvas so
			// neither one is cut by the edge of the overlay window.
			need := max(union.Dx(), union.Dy())
			if a.combined == nil || need > a.combined.Rect.Dx() || need*2 < a.combined.Rect.Dx() {
				a.combined = image.NewRGBA(image.Rect(0, 0, need, need))
			}
			combined := a.combined
			clear(combined.Pix)
			rel := union.Min
			draw.Draw(combined, fr.Image.Rect.Sub(rel), fr.Image, fr.Image.Rect.Min, draw.Src)
			if hasSecond {
				dest := fr2.Image.Rect.Add(offset).Sub(rel)
				draw.Draw(combined, dest, fr2.Image, fr2.Image.Rect.Min, draw.Over)
			}
			if sc.Toy {
				cat.DrawToyKind(combined, fr.Origin.Sub(rel), sc.Height, sc.ToyPhase, sc.ToyKind)
			}
			top = top.Add(rel)
			img = combined
		}
		if err := o.paint(img, top, redraw); err != nil {
			return 0, err
		}
		a.frames++
		a.lastScene = sc
		a.lastScene2 = sc2
		a.lastToy = sc.Toy
		a.shown = true
	}
	if t, ok := o.(toySurface); ok {
		if sc.FetchToy {
			if changed || !a.toyShown {
				tile, anchor := cat.ToyTile(sc.Height, sc.ToyPhase, sc.FetchKind)
				t.showToy(tile, sc.FetchPos.Sub(anchor))
				a.toyShown = true
			}
		} else if a.toyShown {
			t.hideToy()
			a.toyShown = false
		}
	}
	a.updateMarker(o, sample)
	if sc.Pose.Action == cat.Sleep {
		// Sleep is quantized to 36 frames at 0.32 cycles/s, one frame every
		// 86.8 ms. Tick at that rhythm instead of drawing no-op samples.
		return 86 * time.Millisecond, nil
	}
	if sc.Pose.Action == cat.Idle {
		return 33 * time.Millisecond, nil
	}
	return time.Second / 60, nil
}

// updateMarker draws the pointer marker at the exact pointer position. In
// auto mode it appears only while the system pointer is hidden.
func (a *app) updateMarker(o overlay, sample cat.Sample) {
	kind := a.settings.PointerMark
	if kind == "" {
		if a.settings.HidePointer {
			kind = "dot"
		}
	}
	if kind == "off" {
		kind = ""
	}
	ms, ok := o.(markSurface)
	if !ok || kind == "" {
		if ms != nil && a.markerShown {
			ms.hideMarker()
		}
		a.markerShown = false
		return
	}
	scale := sample.Scale
	if scale < 1 {
		scale = 1
	}
	if scale > 4 {
		scale = 4
	}
	size := min(32, max(6, int(math.Round(float64(a.settings.PointerMarkSize)*scale))))
	key := fmt.Sprintf("%s|%d|%s", kind, size, a.settings.PointerMarkColor)
	if a.markerKey != key || a.markerImg == nil {
		a.markerImg = cat.MarkerImage(kind, size, a.settings.PointerMarkColor)
		a.markerKey = key
	}
	if a.markerImg == nil {
		if a.markerShown {
			ms.hideMarker()
		}
		a.markerShown = false
		return
	}
	n := a.markerImg.Rect.Dx()
	top := image.Pt(sample.Pointer.X-n/2, sample.Pointer.Y-n/2)
	if !sample.Screen.Empty() {
		top.X = max(sample.Screen.Min.X, min(top.X, sample.Screen.Max.X-n))
		top.Y = max(sample.Screen.Min.Y, min(top.Y, sample.Screen.Max.Y-n))
	}
	ms.showMarker(a.markerImg, top)
	a.markerShown = true
}
