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
const version = "1.1.0"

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
	if !visible || a.paused || hiddenByFullscreen || hiddenByPresentation {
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
		a.toyShown = false
		a.follower = cat.Follower{}
		a.second = cat.Follower{}
		a.prevButtons = 0
		a.toyOn, a.lastToy = false, false
		a.placingToy = false
		a.statusKey = "paused"
		if hiddenByPresentation {
			a.statusKey = "presenting"
		}
		a.takeScroll() // discard wheel events while hidden
		if a.editor.Visible {
			return time.Second / 60, nil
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
	if sc.Pose.Action == cat.Sleep {
		return 42 * time.Millisecond, nil
	}
	if sc.Pose.Action == cat.Idle {
		return 22 * time.Millisecond, nil
	}
	return time.Second / 60, nil
}
