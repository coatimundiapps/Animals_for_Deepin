package cat

import (
	"image"
	"math"
	"time"
)

// Size and gap use logical desktop units. A speed of 100 removes lag.
type Settings struct {
	Coat             Coat
	Size, Gap, Speed int
	NoSleep, Still   bool
	Toys             bool
	ToyDelay         int // seconds without movement before the toy appears
	NapDelay         int // seconds without movement before sleep
	Sounds           bool
	Volume           int // sound volume, 0..100
	Scroll           bool
	ScrollSteps      int // wheel steps needed for one roll
	HidePointer      bool
	FreeRoam         bool
	RoamSize         int    // size in roam mode
	SecondCoat       int    // -1 for one companion, or a Coat index
	Screen           int    // -1 for automatic, or a screen index for the start and free roam
	RoamZone         string // "", "left", "right", "top", "bottom" or "center"
	PresentMode      bool   // pause during meetings and screen sharing
	HideFullscreen   bool
	Autostart        bool
	Theme            string // "", "light" or "dark"
	Language         string
	Curious          bool   // stay close to the pointer and watch it at rest
	RoamWalk         int    // seconds between walk targets in free roam
	CoatTheme        string // "", "warm", "cool", "pastel" or "mono"
	Seasonal         bool   // seasonal hat in winter, leaf in autumn
	PointerMark      string // "", "off", "dot", "ring" or "paw"
	PointerMarkSize  int    // marker size in desktop pixels
	PointerMarkColor string // marker colour as #rrggbb
	ShortcutEnabled  bool   // enable the global show/hide shortcut
	Shortcut         string // portable shortcut text, for example Ctrl+Alt+Shift+C
	HideTyping       bool   // hide the companion while the keyboard is in use
}

// Languages lists the interface languages. An empty Language follows the
// desktop locale.
var Languages = [...]string{"en", "de", "es", "fr", "ja", "pt", "th", "zh"}

func ValidLanguage(lang string) bool {
	if lang == "" {
		return true
	}
	for _, l := range Languages {
		if l == lang {
			return true
		}
	}
	return false
}

func Defaults() Settings {
	return Settings{
		Coat: DefaultCoat, Size: 56, Gap: 8, Speed: 64, Toys: true, ToyDelay: 10,
		NapDelay: 7, Volume: 60, Scroll: true, ScrollSteps: 1, RoamSize: 56,
		SecondCoat: -1, Screen: -1, HideFullscreen: true, Autostart: true,
		RoamWalk: 8, PresentMode: true, PointerMarkSize: 12,
		PointerMarkColor: "#ff4d8d", ShortcutEnabled: true, Shortcut: "Ctrl+Alt+Shift+C",
	}
}

func (s Settings) Valid() bool {
	return int(s.Coat) < Coats && s.Size >= 32 && s.Size <= 116 &&
		s.Gap >= 0 && s.Gap <= 32 && s.Speed >= 0 && s.Speed <= 100 &&
		s.ToyDelay >= 3 && s.ToyDelay <= 60 && s.NapDelay >= 3 && s.NapDelay <= 60 &&
		s.Volume >= 0 && s.Volume <= 100 && s.ScrollSteps >= 1 && s.ScrollSteps <= 5 &&
		s.RoamSize >= 32 && s.RoamSize <= 116 && s.SecondCoat >= -1 && s.SecondCoat < Coats && s.Screen >= -1 && s.Screen < 8 &&
		(s.RoamZone == "" || s.RoamZone == "left" || s.RoamZone == "right" || s.RoamZone == "top" || s.RoamZone == "bottom" || s.RoamZone == "center") &&
		(s.Theme == "" || s.Theme == "light" || s.Theme == "dark") &&
		s.RoamWalk >= 2 && s.RoamWalk <= 30 &&
		(s.CoatTheme == "" || s.CoatTheme == "warm" || s.CoatTheme == "cool" || s.CoatTheme == "pastel" || s.CoatTheme == "mono") &&
		(s.PointerMark == "" || s.PointerMark == "off" || s.PointerMark == "dot" || s.PointerMark == "ring" || s.PointerMark == "paw") &&
		s.PointerMarkSize >= 6 && s.PointerMarkSize <= 32 && ValidMarkerColor(s.PointerMarkColor) &&
		ValidShortcut(s.Shortcut) &&
		ValidLanguage(s.Language)
}

var Heights = [...]int{38, 56, 78, 104}
var Gaps = [...]int{1, 8, 20}
var Speeds = [...]int{16, 64, 100}

const (
	Primary uint8 = 1 << iota
	Secondary
	Middle
)

// Sample holds the pointer state for one frame. Scroll is the wheel delta
// collected since the previous frame (positive = wheel up).
type Sample struct {
	Pointer image.Point
	Screen  image.Rectangle
	Scale   float64 // device pixels per desktop unit
	Buttons uint8
	Scroll  int
	Start   image.Rectangle // chosen start screen, if any
	Now     time.Time       // local time; zero disables time-of-day reactions
}

type Scene struct {
	Pose      Pose
	Origin    image.Point
	Screen    image.Rectangle
	Height    int
	Toy       bool
	ToyPhase  float64
	ToyKind   int
	FetchToy  bool
	FetchPos  image.Point
	FetchKind int
}

// Place prevents the cat from being cut off by display edges. Use the actual
// silhouette rather than the full transparent backing window.
func (f Frame) Place(origin image.Point, screen image.Rectangle) image.Point {
	p := origin.Sub(f.Origin)
	if !screen.Empty() {
		p.X = max(screen.Min.X-f.Ink.Min.X, min(p.X, screen.Max.X-f.Ink.Max.X))
		p.Y = max(screen.Min.Y-f.Ink.Min.Y, min(p.Y, screen.Max.Y-f.Ink.Max.Y))
	}
	return p
}

type Follower struct {
	ready, drag, left               bool
	previous                        Sample
	pressed                         image.Point
	x, y, aimX, aimY, heading, want float64
	idle, phase, speed              float64
	act, gesture                    Action
	elapsed, duration               float64
	horizontal, age, cooldown       float64
	flips                           int
	scrollAccum, surprise, fast     float64
	toyKind                         int
	toyWas                          bool
	wx, wy                          float64
	wanderN                         int
	clock, lastRight                float64
	lastRightPos                    image.Point
	roamState                       int
	roamInit                        bool
	roamTimer, roamToy              float64
	roamNextHop, roamNextTrick      float64
	roamRun                         bool
	roamScreen                      image.Rectangle
	roamZone                        string
	roamIdle                        float64
	hopElapsed, hopDur, hopH        float64
	fetchActive, fetchArrived       bool
	fetchPos                        image.Point
	fetchKind                       int
	fetchTimer, fetchNext           float64
}

const (
	roamStateTravel = iota
	roamStateRest
	roamStatePlay
	roamStateSleep
)

func frac(x float64) float64 { return x - math.Floor(x) }

func rand01(seed float64) float64 {
	return frac(math.Abs(math.Sin(seed*12.9898) * 43758.5453))
}

// newRoamTarget picks a point anywhere on the screen for the free-roam mode.
func (f *Follower) newRoamTarget(area image.Rectangle, seed float64, height int) {
	f.wanderN++
	n := float64(f.wanderN)*7.13 + seed*3.17
	mx := float64(min(height, max(0, area.Dx()/4))) * .55
	my := float64(min(height, max(0, area.Dy()/4))) * .7
	f.wx = float64(area.Min.X) + mx + math.Max(0, float64(area.Dx())-2*mx)*rand01(n)
	f.wy = float64(area.Min.Y) + my + math.Max(0, float64(area.Dy())-2*my)*rand01(n+19.3)
}

// roamBounds limits free roam to a chosen screen area.
func roamBounds(screen image.Rectangle, zone string, height int) image.Rectangle {
	if screen.Empty() {
		return screen
	}
	w, h := screen.Dx(), screen.Dy()
	switch zone {
	case "left":
		screen.Max.X = screen.Min.X + w/2
	case "right":
		screen.Min.X += w / 2
	case "top":
		screen.Max.Y = screen.Min.Y + h/2
	case "bottom":
		screen.Min.Y += h / 2
	case "center":
		screen = image.Rect(screen.Min.X+w/4, screen.Min.Y+h/4, screen.Max.X-w/4, screen.Max.Y-h/4)
	}
	if screen.Dx() < 2 || screen.Dy() < 2 {
		return image.Rectangle{}
	}
	return screen
}

// dayMode tells whether local time is morning (more energy) or night (more naps).
func dayMode(t time.Time) (morning, night bool) {
	if t.IsZero() {
		return false, false
	}
	h := float64(t.Hour()) + float64(t.Minute())/60
	return h >= 6 && h < 11, h >= 22 || h < 6
}

// PlaceToy asks the companion to fetch a toy at a desktop point.
func (f *Follower) PlaceToy(pos image.Point) {
	f.fetchActive = true
	f.fetchArrived = false
	f.fetchPos = pos
	f.fetchTimer = 0
	f.fetchNext = 0
	f.fetchKind = (f.fetchKind + 1) % 3
}

func (f *Follower) startHop(h float64) {
	if h <= 0 {
		return
	}
	f.hopElapsed, f.hopDur, f.hopH = 0, .42, h
}

// TrailPoint returns a point behind the companion along its heading. A second
// companion can follow this point to stay behind the first without overlapping.
func (f *Follower) TrailPoint(distance float64) image.Point {
	sn, cs := math.Sincos(f.heading)
	return image.Pt(int(math.Round(f.x-cs*distance)), int(math.Round(f.y-sn*distance)))
}

func (f *Follower) gestureFor(kind Action, seconds float64) {
	f.gesture = kind
	f.elapsed = 0
	f.duration = seconds
}

func (f *Follower) shake(dx, dt, k float64) {
	f.age += dt
	f.cooldown -= dt
	if f.age > .32 {
		f.flips = 0
		f.horizontal = 0
	}
	if dx == 0 {
		return
	}
	if f.horizontal == 0 {
		f.age = 0
	}
	if dx*f.horizontal < 0 {
		if math.Abs(f.horizontal) > 14*k {
			f.flips++
			f.age = 0
		}
		f.horizontal = 0
	}
	f.horizontal += dx
	if f.flips >= 5 && f.cooldown <= 0 {
		if f.speed > 890*k {
			f.gestureFor(Tumble, .64)
		} else {
			f.gestureFor(Purr, .86)
		}
		f.flips = 0
		f.cooldown = 2
	}
}

func toward(from, to, t float64) float64 {
	return from + math.Remainder(to-from, tau)*t
}

// Advance takes elapsed seconds and absolute desktop coordinates. It never
// moves, grabs or changes the real cursor. No clocks or OS calls in this loop.
func (f *Follower) Advance(dt float64, m Sample, s Settings) Scene {
	if !s.Valid() {
		s = Defaults()
	}
	scale := clamp(m.Scale, 1, 4)
	size := s.Size
	if s.FreeRoam {
		size = s.RoamSize
	}
	height := min(384, int(math.Round(float64(size)*scale)))
	k := float64(height) / UnitHeight
	morning, night := dayMode(m.Now)
	energy := 1.
	if morning {
		energy = 1.25
	} else if night {
		energy = .72
	}
	x, y := float64(m.Pointer.X), float64(m.Pointer.Y)
	// Free roam keeps one fixed screen: the chosen Screen setting, or the
	// screen where the companion started. Moving the pointer to another
	// monitor must not make it follow the pointer or leave its screen.
	screen := m.Screen
	if s.FreeRoam {
		if !m.Start.Empty() {
			screen = m.Start
		} else if f.ready && !f.roamScreen.Empty() {
			screen = f.roamScreen
		}
	}
	reset := !f.ready
	if !s.FreeRoam {
		reset = reset || dt > .75 || m.Scale != f.previous.Scale
	} else if f.ready && !screen.Empty() && (screen != f.roamScreen || s.RoamZone != f.roamZone) {
		// The Screen or roam area setting changed while roaming.
		reset = true
	}
	if reset {
		left := screen.Empty() || x < float64(screen.Max.X-height)
		angle := .80
		if left {
			angle = math.Pi - angle
		}
		if !m.Start.Empty() {
			x, y = float64(m.Start.Min.X+m.Start.Dx()/2), float64(m.Start.Min.Y+m.Start.Dy()/2)
		}
		if s.FreeRoam && !screen.Empty() {
			area := roamBounds(screen, s.RoamZone, height)
			if !area.Empty() {
				x, y = float64(area.Min.X+area.Dx()/2), float64(area.Min.Y+area.Dy()/2)
			} else {
				x, y = float64(screen.Min.X+screen.Dx()/2), float64(screen.Min.Y+screen.Dy()/2)
			}
		}
		// A toy placed before the first frame is kept across the initial reset.
		fetchActive, fetchArrived, fetchPos := f.fetchActive, f.fetchArrived, f.fetchPos
		fetchKind, fetchTimer, fetchNext := f.fetchKind, f.fetchTimer, f.fetchNext
		*f = Follower{ready: true, left: left, previous: m, x: x, y: y, aimX: x, aimY: y, heading: angle, want: angle, pressed: m.Pointer, wx: x, wy: y, lastRight: -1, hopElapsed: 1}
		f.fetchActive, f.fetchArrived, f.fetchPos = fetchActive, fetchArrived, fetchPos
		f.fetchKind, f.fetchTimer, f.fetchNext = fetchKind, fetchTimer, fetchNext
		if s.FreeRoam {
			f.roamScreen, f.roamZone = screen, s.RoamZone
		}
	}
	fetching := f.fetchActive
	curious := s.Curious && !s.FreeRoam && !fetching
	dt = clamp(dt, .001, .12)
	dx, dy, distance := 0., 0., 0.
	down := m.Buttons &^ f.previous.Buttons
	if !s.FreeRoam {
		// Pointer motion only matters when following the pointer.
		dx, dy = float64(m.Pointer.X-f.previous.Pointer.X), float64(m.Pointer.Y-f.previous.Pointer.Y)
		distance = math.Hypot(dx, dy)
		f.speed += (distance/dt - f.speed) * (1 - math.Exp(-dt*15))
	}
	f.idle += dt
	f.elapsed += dt
	f.clock += dt
	f.surprise -= dt
	// Free roam ignores the pointer completely: clicks, right clicks, wheel
	// and pointer movement must not interrupt or wake the companion.
	if !s.FreeRoam && !fetching && (distance > 0 || m.Buttons != 0 || down != 0) {
		if f.act == Sleep && distance < 8*k {
			f.gestureFor(Wake, .53)
		}
		f.idle = 0
	}
	if m.Scroll != 0 && s.Scroll && !s.FreeRoam && !fetching {
		// A wheel turn or two-finger touchpad scroll makes the companion roll.
		steps := max(1, s.ScrollSteps)
		if m.Scroll > 0 && f.scrollAccum < 0 || m.Scroll < 0 && f.scrollAccum > 0 {
			f.scrollAccum = 0
		}
		f.scrollAccum += float64(m.Scroll)
		f.idle = 0
		if int(math.Abs(f.scrollAccum)) >= steps {
			f.scrollAccum = 0
			if !s.Still && !f.drag && f.elapsed >= f.duration {
				f.gestureFor(Tumble, .64)
			}
		}
	} else if !s.Scroll || s.FreeRoam || fetching {
		f.scrollAccum = 0
	}
	if !s.FreeRoam && distance/dt > 1600*scale {
		f.fast += dt
	} else {
		f.fast = 0
	}
	if f.surprise <= 0 && f.fast > dt && !s.FreeRoam && !fetching && !s.Still && !f.drag && f.elapsed >= f.duration {
		// A sustained very fast pointer movement startles the companion.
		f.gestureFor(Reach, .4)
		f.surprise = 4
		f.fast = 0
	}
	if m.Buttons == 0 && !s.FreeRoam && !fetching {
		f.shake(dx, dt, k)
	} else {
		f.flips = 0
		f.horizontal = 0
	}
	if down != 0 && !s.FreeRoam && !fetching {
		if f.act == Sleep {
			// Any click wakes a sleeping companion before the gesture.
			f.gestureFor(Wake, .53)
			if down&Secondary != 0 {
				f.lastRight = f.clock
				f.lastRightPos = m.Pointer
			}
		} else if down&Middle != 0 {
			f.gestureFor(Purr, .86)
		} else if down&Secondary != 0 {
			// Two quick right clicks pet the companion; it sits and purrs.
			near := math.Hypot(float64(m.Pointer.X-f.lastRightPos.X), float64(m.Pointer.Y-f.lastRightPos.Y)) <= 10*scale
			if f.lastRight >= 0 && f.clock-f.lastRight < .45 && near {
				f.gestureFor(Purr, .86)
				f.lastRight = -1
			} else {
				f.lastRight = f.clock
				f.lastRightPos = m.Pointer
				f.gestureFor(Reach, .4)
			}
		} else {
			if down&Primary != 0 {
				f.pressed = m.Pointer
				f.drag = false
			}
			f.gestureFor(Tap, .32)
		}
	}
	if m.Buttons&Primary == 0 || fetching {
		f.drag = false
	} else if !s.FreeRoam && math.Hypot(float64(m.Pointer.X-f.pressed.X), float64(m.Pointer.Y-f.pressed.Y)) > 3*scale {
		f.drag = true
		f.duration = 0
	}
	if s.FreeRoam || fetching {
		f.drag = false
	}
	if f.gesture == Wake && f.speed > 220*scale {
		f.duration = 0
	}

	tx, ty := x, y
	roamPace := 0.
	if fetching {
		// Fetching a placed toy takes priority over the pointer and free roam.
		tx, ty = float64(f.fetchPos.X), float64(f.fetchPos.Y)
		f.idle = 0
		f.hopElapsed += dt
		if !f.fetchArrived {
			f.fetchTimer = 0
			if d := math.Hypot(tx-f.x, ty-f.y); d < 10*k {
				f.fetchArrived = true
				f.fetchNext = 0
				if !s.Still && f.elapsed >= f.duration {
					f.gestureFor(Tumble, .64)
				}
				f.startHop(14*k + float64(height)*.18)
			} else if d > 180*k {
				roamPace = 230 * k
			} else {
				roamPace = 120 * k
			}
		} else {
			f.fetchTimer += dt
			f.fetchNext -= dt
			if f.fetchNext <= 0 && f.hopElapsed >= f.hopDur && !s.Still {
				f.startHop(12*k + float64(height)*.15)
				f.fetchNext = .7 + .5*rand01(float64(f.wanderN)+f.fetchTimer)
			}
			if f.fetchTimer > 5.5 {
				f.fetchActive, f.fetchArrived, f.fetchTimer, f.fetchPos = false, false, 0, image.Point{}
				fetching = false
				tx, ty, roamPace = x, y, 0
			}
		}
	}
	if !fetching && s.FreeRoam && !screen.Empty() {
		// Rest, play and sleep stay in place; only travel moves to wx, wy.
		area := roamBounds(screen, s.RoamZone, height)
		if area.Empty() {
			area = screen
		}
		tx, ty = f.x, f.y
		seed := float64(s.Coat) + 1
		f.hopElapsed += dt
		roamWalk := float64(s.RoamWalk)
		if !f.roamInit {
			f.roamInit = true
			f.roamState = roamStateTravel
			f.roamTimer = roamWalk
			f.newRoamTarget(area, seed, height)
		}
		// Time of day changes the balance between travel, play and naps.
		restKeep, playMax, sleepMax := .32, .48, .64
		restDur, sleepDur, runChance := 1.0, 1.0, .5
		restSleepQ, restPlayQ, runQ := .20, .38, .55
		if morning {
			restKeep, playMax, sleepMax = .22, .45, .56
			restDur, sleepDur, runChance = .65, .7, .7
			restSleepQ, restPlayQ, runQ = .10, .36, .35
		} else if night {
			restKeep, playMax, sleepMax = .28, .34, .82
			restDur, sleepDur, runChance = 1.35, 1.8, .25
			restSleepQ, restPlayQ, runQ = .42, .52, .75
		}
		f.roamTimer -= dt
		pace := 0.
		switch f.roamState {
		case roamStateTravel:
			tx, ty = f.wx, f.wy
			if f.roamRun {
				pace = 290 * k
			} else {
				pace = 105 * k
			}
			if math.Hypot(tx-f.x, ty-f.y) < 8*k || f.roamTimer <= 0 {
				f.wanderN++
				n := float64(f.wanderN) + seed*7.31
				p, q := rand01(n), rand01(n+17.7)
				switch {
				case s.Still:
					f.roamState, f.roamTimer = roamStateRest, 2
				case p < restKeep:
					// Stop, look around and sometimes hop.
					f.roamState, f.roamTimer = roamStateRest, (1.4+1.8*q)*restDur
					f.roamNextHop = (.35 + .5*q) * restDur
					if q < .4 {
						f.startHop(14*k + float64(height)*.2)
					}
				case p < playMax && s.Toys:
					f.roamState, f.roamTimer, f.roamToy = roamStatePlay, (3.5+2*q)*restDur, 0
					f.roamNextHop, f.roamNextTrick = .3+.4*q, 1.2+q
				case p < sleepMax && !s.NoSleep:
					f.roamState, f.roamTimer = roamStateSleep, (5+5*q)*sleepDur
				default:
					f.newRoamTarget(area, seed, height)
					far := math.Hypot(f.wx-f.x, f.wy-f.y) > .35*math.Hypot(float64(area.Dx()), float64(area.Dy()))
					f.roamRun = q < runChance || far && q < .85
					f.roamTimer = roamWalk
				}
			}
		case roamStateRest:
			f.roamNextHop -= dt
			if f.roamNextHop <= 0 && f.hopElapsed >= f.hopDur && !s.Still {
				n := float64(f.wanderN) + seed*7.31 + f.roamTimer
				f.startHop(13*k + float64(height)*(.18+.12*rand01(n)))
				f.roamNextHop = (.7 + 1.1*rand01(n+5.1)) * restDur
			}
			if f.roamTimer <= 0 {
				f.wanderN++
				n := float64(f.wanderN) + seed*7.31 + 31.7
				q := rand01(n)
				switch {
				case q < restSleepQ && !s.NoSleep:
					f.roamState, f.roamTimer = roamStateSleep, (4+3*rand01(n+4))*sleepDur
				case q < restPlayQ && s.Toys:
					f.roamState, f.roamTimer, f.roamToy = roamStatePlay, (3.5+2*rand01(n+6))*restDur, 0
					f.roamNextHop, f.roamNextTrick = .3, 1.1
				default:
					f.roamState, f.roamTimer = roamStateTravel, roamWalk
					f.newRoamTarget(area, seed, height)
					f.roamRun = q > runQ
				}
			}
		case roamStatePlay:
			f.roamToy += dt
			f.roamNextHop -= dt
			f.roamNextTrick -= dt
			n := float64(f.wanderN) + seed*7.31
			if f.roamNextHop <= 0 && f.hopElapsed >= f.hopDur && !s.Still {
				f.startHop(15*k + float64(height)*.24)
				f.roamNextHop = (.65 + .8*rand01(n+f.roamToy)) * restDur
			}
			if f.roamNextTrick <= 0 && f.elapsed >= f.duration && !s.Still {
				f.gestureFor(Tumble, .64)
				f.roamNextTrick = 1.8 + 1.1*rand01(n+f.roamToy+9.3)
			}
			if f.roamTimer <= 0 {
				f.roamState, f.roamTimer = roamStateRest, (1+rand01(n+3.3))*restDur
				f.roamNextHop = .5
			}
		case roamStateSleep:
			if f.roamTimer <= 0 || s.NoSleep {
				f.roamState, f.roamTimer = roamStateRest, 1.2
				f.roamIdle = 0
			}
		}
		// A long rest with no travel ends in a nap.
		if f.roamState == roamStateTravel || f.roamState == roamStateSleep || s.Still {
			f.roamIdle = 0
		} else {
			f.roamIdle += dt
		}
		longRest := math.Max(15, float64(s.NapDelay)*2)
		if !s.NoSleep && !s.Still && f.roamState != roamStateSleep && f.roamIdle > longRest {
			f.roamState, f.roamTimer = roamStateSleep, 7*sleepDur
			f.roamIdle = 0
		}
		roamPace = pace
		if roamPace > 0 {
			// Travelling keeps the companion active; it rests and plays in pauses.
			f.idle = 0
		}
	}
	if s.FreeRoam || fetching {
		// Free roam and fetching face their target directly, never the pointer.
		ax, ay := tx-f.x, (ty-f.y)/Pitch
		if d := math.Hypot(ax, ay); d > .001 {
			f.want = math.Atan2(ay, ax)
			if math.Abs(ax) > .24*d {
				f.left = ax < 0
			}
		}
	} else {
		// A short dead band lets slow, vertical and slightly jittery movements
		// have a stable heading. Correct for perspective in the ground plane.
		ax, ay := tx-f.aimX, (ty-f.aimY)/Pitch
		d := math.Hypot(ax, ay)
		if d > 6*k {
			f.aimX = x - ax/d*6*k
			f.aimY = y - ay/d*6*k*Pitch
			f.want = math.Atan2(ay, ax)
			if math.Abs(ax) > .24*d {
				f.left = ax < 0
			}
		}
	}
	f.previous = m
	nearTop := false
	if !screen.Empty() {
		nearTop = ty-float64(screen.Min.Y) < float64(height)
		if !s.FreeRoam {
			if tx-float64(screen.Min.X) < float64(height) {
				f.left = true
				f.want = math.Pi - .76
			} else if float64(screen.Max.X)-tx < float64(height) {
				f.left = false
				f.want = .76
			}
		}
	}
	gesturing := f.elapsed < f.duration
	if curious && !gesturing && !f.drag && !nearTop {
		// Curious mode keeps looking at the pointer when the body rests.
		if ax, ay := tx-f.x, (ty-f.y)/Pitch; math.Hypot(ax, ay) > .001 {
			f.want = math.Atan2(ay, ax)
			if math.Abs(ax) > .24*math.Hypot(ax, ay) {
				f.left = ax < 0
			}
		}
	} else if !s.FreeRoam && (f.idle > .24 || s.Still || nearTop || gesturing || f.drag) {
		f.want = .81
		if nearTop {
			f.want = .39
		}
		if f.left {
			f.want = math.Pi - f.want
		}
	}
	turnRate := 17.
	if f.idle > .24 {
		turnRate = 8
	}
	f.heading = toward(f.heading, f.want, 1-math.Exp(-dt*turnRate))
	if f.drag || s.Still || (!s.FreeRoam && down != 0) || math.Abs(math.Remainder(f.heading-f.want, tau)) < .003 {
		f.heading = f.want
	}
	if (s.FreeRoam || fetching) && roamPace > 0 {
		// Turn in place when the next target is behind. Walk and run only
		// when the body faces the direction of travel.
		align := math.Cos(math.Remainder(f.heading-f.want, tau))
		if align < .2 {
			roamPace = 0
		} else if align < .9 {
			roamPace *= (align - .2) / .7
		}
	}

	// A drag or press always catches up to the exact sampled location,
	// regardless of the follow speed. Do not interpolate over a screen change.
	ex, ey := tx-f.x, ty-f.y
	lag := math.Hypot(ex, ey)
	t := 1.
	if s.FreeRoam || fetching {
		t = 0
		if roamPace > 0 && lag > .35 {
			t = math.Min(1, dt*roamPace/lag)
		}
	} else if s.Speed < 100 && !f.drag && !s.Still && m.Buttons == 0 && !gesturing && lag > .35 {
		rate, limit := 7+.25*float64(s.Speed), 500+21.56*float64(s.Speed)
		t = math.Min(1-math.Exp(-rate*dt), dt*limit*scale/lag)
		t = math.Max(t, 1-5*float64(height)/lag)
	}
	f.x += ex * t
	f.y += ey * t
	toyDelay := float64(s.ToyDelay)
	if toyDelay < 3 {
		toyDelay = 10
	}
	napDelay := float64(s.NapDelay)
	if napDelay < 3 {
		napDelay = 7
	}
	sleepAt := napDelay
	if s.Toys && sleepAt < toyDelay+10 {
		sleepAt = toyDelay + 10
	}
	if night {
		sleepAt = max(3, min(sleepAt, napDelay*.55))
	} else if morning {
		sleepAt *= 1.4
	}
	action, cycles := Idle, .36
	switch {
	case s.Still:
	case gesturing:
		action = f.gesture
	case fetching && !f.fetchArrived && roamPace > 200*k:
		action, cycles = Run, clamp(roamPace/(180*k), 2.1, 4.6)
	case fetching && !f.fetchArrived:
		action, cycles = Walk, clamp(roamPace/(120*k), .75, 2.55)
	case fetching:
		action, cycles = Idle, .45
	case s.FreeRoam && f.roamState == roamStateSleep:
		action, cycles = Sleep, .32
	case s.FreeRoam && f.roamState == roamStatePlay:
		action, cycles = Idle, .45
	case s.FreeRoam && roamPace > 200*k:
		action, cycles = Run, clamp(roamPace/(180*k), 2.1, 4.6)
	case s.FreeRoam && roamPace > 0:
		action, cycles = Walk, clamp(roamPace/(120*k), .75, 2.55)
	case s.FreeRoam:
		action, cycles = Idle, .36
	case f.drag:
		action, cycles = Grab, clamp(f.speed/(125*k), .36, 3.5)
	case s.Toys && !s.Still && f.idle > toyDelay && (s.NoSleep || f.idle < sleepAt):
		action, cycles = Idle, .45
	case !s.NoSleep && f.idle > sleepAt:
		action, cycles = Sleep, .32
	case f.speed > 410*k/energy || lag > 50*k/energy:
		action, cycles = Run, clamp(f.speed/(180*k), 2.1, 4.6)
	case f.speed > 8*k || lag > 2*k:
		action, cycles = Walk, clamp(f.speed/(120*k), .75, 2.55)
	}
	if action == Walk || action == Run {
		cycles *= energy
	}
	if action != f.act && !(moving(action) && moving(f.act)) {
		f.phase = 0
	}
	f.act = action
	f.phase = math.Mod(f.phase+dt*cycles, 1)
	phase := f.phase
	if gesturing {
		phase = f.elapsed / f.duration
	}
	if s.Still {
		phase = 0
	}
	// Stable quantization allows exact reuse of idle frames between samples.
	if action == Idle || action == Sleep {
		phase = math.Floor(phase*36) / 36
	}
	h := math.Round(f.heading*90) / 90
	pose := Pose{Action: action, Phase: phase, Heading: h, Coat: s.Coat}
	gap := float64(s.Gap) * scale
	if curious {
		gap = 0
	}
	build := s.Coat.build()
	reach := (35+build.HeadX+build.Ahead)*k + gap
	vertical := -gap * .34
	if action == Grab || action == Tap {
		ahead, up := build.Touch() // the paws or beak land on the hotspot
		reach, vertical = ahead*k, up*k
	}
	if nearTop {
		reach = math.Max(reach, 40*k)
	}
	sn, cs := math.Sincos(h)
	// The head leans over a cursor travelling straight upward. Keep the
	// hotspot clear of its silhouette even while the cat is facing away.
	if sn < 0 {
		reach += k * math.Pow(-sn, 3) * (55 + build.Above)
	}
	hop := 0.
	if f.hopDur > 0 && f.hopElapsed < f.hopDur {
		t := f.hopElapsed / f.hopDur
		hop = 4 * t * (1 - t) * f.hopH
	}
	origin := image.Pt(int(math.Round(f.x-cs*reach)), int(math.Round(f.y-sn*reach*Pitch+vertical-hop)))
	toy := false
	toyPhase := 0.
	if f.fetchActive {
		toyPhase = f.clock
	} else if s.FreeRoam {
		if f.roamState == roamStatePlay && !s.Still {
			toy = true
			toyPhase = f.roamToy
		}
	} else {
		toy = s.Toys && !s.Still && f.idle > toyDelay && action == Idle && !f.drag && !gesturing
		if toy {
			toyPhase = f.idle - toyDelay
		}
	}
	toyKind := 0
	if toy {
		if !f.toyWas {
			f.toyKind = (f.toyKind + 1) % 3
		}
		toyKind = f.toyKind
	}
	f.toyWas = toy
	return Scene{Pose: pose, Origin: origin, Screen: screen, Height: height, Toy: toy, ToyPhase: toyPhase, ToyKind: toyKind,
		FetchToy: f.fetchActive, FetchPos: f.fetchPos, FetchKind: f.fetchKind}
}
func moving(a Action) bool { return a == Run || a == Walk || a == Grab }
