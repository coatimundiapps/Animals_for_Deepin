// Cat Cursor is a local, click-through pointer companion. Platform files own
// their windows; input samples, preferences and the animation are shared.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"
	"time"

	"catcursor/internal/cat"
	"catcursor/internal/panel"
)

const title = "Animals cursor for Deepin"
const version = "1.0.0"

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

type app struct {
	settings              cat.Settings
	config                string
	paused, smoke, noTray bool
	start, last           time.Time
	follower              cat.Follower
	renderer              cat.Renderer
	lastScene             cat.Scene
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
	flag.Parse()
	if *showVersion {
		fmt.Println(title, version)
		return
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
	sample, visible, err := o.sample()
	if err != nil {
		return 0, err
	}
	if !visible || a.paused {
		if h, ok := o.(pointerHider); ok {
			h.setPointerHidden(false)
		}
		if a.shown {
			o.hide()
			a.shown = false
		}
		a.follower = cat.Follower{}
		a.prevButtons = 0
		a.toyOn, a.lastToy = false, false
		a.takeScroll() // discard wheel events while hidden
		if a.editor.Visible {
			return time.Second / 60, nil
		}
		return 110 * time.Millisecond, nil
	}
	if h, ok := o.(pointerHider); ok {
		h.setPointerHidden(a.settings.HidePointer)
	}
	sample.Scroll = a.takeScroll()
	dt := now.Sub(a.last).Seconds()
	a.last = now
	sc := a.follower.Advance(dt, sample, a.settings)
	down := sample.Buttons &^ a.prevButtons
	a.prevButtons = sample.Buttons
	if down != 0 {
		a.playSound("tap")
	}
	if sc.Toy && !a.toyOn {
		a.playSound("toy")
	}
	a.toyOn = sc.Toy
	if sc.Pose.Action == cat.Sleep && a.lastAct != cat.Sleep {
		a.playSound("nap")
	}
	a.lastAct = sc.Pose.Action
	if !a.shown || sc != a.lastScene {
		redraw := !a.shown || sc.Height != a.lastScene.Height || sc.Pose != a.lastScene.Pose || sc.Toy || a.lastToy
		fr := a.renderer.Render(sc.Pose, sc.Height)
		img := fr.Image
		if sc.Toy {
			combined := image.NewRGBA(fr.Image.Rect)
			copy(combined.Pix, fr.Image.Pix)
			cat.DrawToy(combined, fr.Origin, sc.Height, sc.ToyPhase)
			img = combined
		}
		if err := o.paint(img, fr.Place(sc.Origin, sample.Screen), redraw); err != nil {
			return 0, err
		}
		a.frames++
		a.lastScene = sc
		a.lastToy = sc.Toy
		a.shown = true
	}
	if sc.Pose.Action == cat.Sleep {
		return 42 * time.Millisecond, nil
	}
	if sc.Pose.Action == cat.Idle {
		return 22 * time.Millisecond, nil
	}
	return time.Second / 60, nil
}
