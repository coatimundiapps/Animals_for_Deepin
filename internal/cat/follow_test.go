package cat

import (
	"image"
	"math"
	"testing"
	"time"
)

const dt = 1. / 60

func middle() Sample {
	return Sample{Pointer: image.Pt(600, 400), Screen: image.Rect(0, 0, 1200, 800), Scale: 1}
}
func TestActions(t *testing.T) {
	var f Follower
	s, m := Defaults(), middle()
	check := func(action Action, n int) {
		t.Helper()
		var sc Scene
		for i := 0; i < n; i++ {
			sc = f.Advance(dt, m, s)
		}
		if sc.Pose.Action != action {
			t.Fatalf("got action %v, want %v", sc.Pose.Action, action)
		}
	}
	check(Idle, 2)
	check(Idle, 590) // toy plays after 10 s
	check(Idle, 590) // toy plays until 20 s
	check(Sleep, 30)
	m.Pointer.X++
	check(Wake, 1)
	check(Idle, 60)
	m.Buttons = Primary
	check(Tap, 1)
	m.Pointer.X += 2
	check(Tap, 1)
	m.Pointer.X += 4
	check(Grab, 1)
	check(Grab, 460)
	m.Buttons = 0
	check(Idle, 30)
	m.Buttons = Secondary
	check(Reach, 1)
	m.Buttons = 0
	check(Idle, 40)
	m.Buttons = Middle
	check(Purr, 1)
	m.Buttons = 0
	s.NoSleep = true
	check(Idle, 540)
	m.Pointer.Y += 4
	check(Walk, 1)
	m.Pointer.X += 100
	check(Run, 1)
	s.Still = true
	m.Buttons = Primary
	check(Idle, 1)
	first := f.Advance(dt, m, s)
	if first != f.Advance(dt, m, s) {
		t.Error("reduced-motion cat moved at rest")
	}
}

func TestGrabStaysAtHotspot(t *testing.T) {
	for _, scale := range []float64{1, 1.25, 2} {
		for i := range Heights {
			for speed := 0; speed < 3; speed++ {
				var f Follower
				s, m := Defaults(), middle()
				m.Scale = scale
				s.Size = Heights[i]
				s.Gap = 32
				s.Speed = Speeds[speed]
				f.Advance(dt, m, s)
				m.Buttons = Primary
				f.Advance(dt, m, s)
				for _, p := range []image.Point{{750, 430}, {350, 350}, {800, 600}, {680, 480}} {
					m.Pointer = p
					sc := f.Advance(dt, m, s)
					if sc.Pose.Action != Grab {
						t.Fatal("drag lost")
					}
					k := float64(sc.Height) / UnitHeight
					sn, cs := math.Sincos(sc.Pose.Heading)
					ahead, up := s.Coat.build().Touch()
					px := float64(sc.Origin.X) + ahead*k*cs
					py := float64(sc.Origin.Y) + (ahead*sn*Pitch-up)*k
					if math.Hypot(px-float64(p.X), py-float64(p.Y)) > k*2+.8 {
						t.Fatalf("paw slipped at scale %v and speed %v", scale, speed)
					}
				}
			}
		}
	}
}

func TestChaseAndShake(t *testing.T) {
	m := middle()
	for speed := 0; speed < 3; speed++ {
		var f Follower
		s := Defaults()
		s.Speed = Speeds[speed]
		f.Advance(dt, m, s)
		m.Pointer.X += 130
		f.Advance(dt, m, s)
		if (f.x == float64(m.Pointer.X)) != (speed == 2) {
			t.Fatalf("unexpected delay at speed %d", speed)
		}
		for i := 0; i < 180; i++ {
			f.Advance(dt, m, s)
		}
		if f.x != float64(m.Pointer.X) {
			t.Error("did not settle")
		}
		m.Pointer.X -= 130
	}
	for _, a := range []Action{Purr, Tumble} {
		var f Follower
		s := Defaults()
		for i := 0; i < 120; i++ {
			f.Advance(dt, m, s)
		}
		step := 4
		if a == Tumble {
			step = 35
		}
		var sc Scene
		for i := 0; i < 6; i++ {
			for j := 0; j < 5; j++ {
				m.Pointer.X += step
				sc = f.Advance(dt, m, s)
			}
			step = -step
		}
		if sc.Pose.Action != a {
			t.Fatalf("shake returned %d, expected %d", sc.Pose.Action, a)
		}
	}
}

func TestNegativeAndScaledDisplays(t *testing.T) {
	var f Follower
	var r Renderer
	for _, screen := range []image.Rectangle{image.Rect(-1920, -200, 0, 880), image.Rect(0, 0, 2560, 1440)} {
		for _, p := range []image.Point{screen.Min, screen.Max.Sub(image.Pt(1, 1)), image.Pt(screen.Min.X, screen.Max.Y-1), image.Pt(screen.Max.X-1, screen.Min.Y)} {
			m := Sample{Screen: screen, Pointer: p, Scale: 1.5}
			sc := f.Advance(dt, m, Defaults())
			// Corner-to-corner travel within one display is a normal chase.
			for i := 0; i < 60; i++ {
				sc = f.Advance(dt, m, Defaults())
			}
			fr := r.Render(sc.Pose, sc.Height)
			pos := fr.Place(sc.Origin, screen)
			if !fr.Ink.Add(pos).In(screen) {
				t.Errorf("cat outside %v at %v", screen, p)
			}
			if math.Hypot(float64(pos.X+fr.Origin.X-p.X), float64(pos.Y+fr.Origin.Y-p.Y)) > 150 {
				t.Error("cat lost on screen change")
			}
		}
	}
}

func TestScrollTumble(t *testing.T) {
	var f Follower
	s, m := Defaults(), middle()
	f.Advance(dt, m, s)
	m.Scroll = 1
	sc := f.Advance(dt, m, s)
	if sc.Pose.Action != Tumble {
		t.Fatalf("scroll gave action %v, want Tumble", sc.Pose.Action)
	}
	m.Scroll = 0
	sc = f.Advance(dt, m, s)
	if sc.Pose.Action != Tumble {
		t.Fatalf("roll stopped early: %v", sc.Pose.Action)
	}
}

func TestScrollDisabled(t *testing.T) {
	var f Follower
	s, m := Defaults(), middle()
	s.Scroll = false
	f.Advance(dt, m, s)
	m.Scroll = 1
	sc := f.Advance(dt, m, s)
	if sc.Pose.Action == Tumble {
		t.Fatal("disabled scroll reaction still tumbled")
	}
}

func TestScrollSteps(t *testing.T) {
	var f Follower
	s, m := Defaults(), middle()
	s.ScrollSteps = 3
	f.Advance(dt, m, s)
	m.Scroll = 1
	for i := 0; i < 2; i++ {
		sc := f.Advance(dt, m, s)
		if sc.Pose.Action == Tumble {
			t.Fatalf("tumbled after %d of 3 wheel steps", i+1)
		}
	}
	if sc := f.Advance(dt, m, s); sc.Pose.Action != Tumble {
		t.Fatalf("third wheel step gave %v, want Tumble", sc.Pose.Action)
	}
}

func TestClickWakesSleeping(t *testing.T) {
	var f Follower
	s, m := Defaults(), middle()
	f.Advance(dt, m, s)
	for i := 0; i < 1300; i++ {
		f.Advance(dt, m, s)
	}
	if f.act != Sleep {
		t.Fatal("companion did not fall asleep")
	}
	m.Buttons = Primary
	if sc := f.Advance(dt, m, s); sc.Pose.Action != Wake {
		t.Fatalf("click while sleeping gave %v, want Wake", sc.Pose.Action)
	}
}

func TestFreeRoamMovesAlone(t *testing.T) {
	var f Follower
	s, m := Defaults(), middle()
	s.FreeRoam = true
	x0 := 0.0
	moved := false
	for i := 0; i < 180; i++ {
		sc := f.Advance(dt, m, s)
		if i == 2 {
			x0 = f.x
		}
		if f.x != x0 && sc.Pose.Action == Walk || sc.Pose.Action == Run {
			moved = true
		}
	}
	if !moved {
		t.Fatal("free roam companion did not move without pointer movement")
	}
}

func TestDoubleRightClickPets(t *testing.T) {
	var f Follower
	s, m := Defaults(), middle()
	f.Advance(dt, m, s)
	m.Buttons = Secondary
	if sc := f.Advance(dt, m, s); sc.Pose.Action != Reach {
		t.Fatalf("first right click gave %v, want Reach", sc.Pose.Action)
	}
	m.Buttons = 0
	f.Advance(dt, m, s)
	m.Buttons = Secondary
	if sc := f.Advance(dt, m, s); sc.Pose.Action != Purr {
		t.Fatalf("double right click gave %v, want Purr", sc.Pose.Action)
	}
}

func TestTrailPointFollowsBehind(t *testing.T) {
	var f Follower
	s, m := Defaults(), middle()
	f.Advance(dt, m, s)
	p := f.TrailPoint(0)
	q := f.TrailPoint(60)
	if p == q {
		t.Fatal("trail point ignores the requested distance")
	}
	if d := math.Hypot(float64(p.X-q.X), float64(p.Y-q.Y)); math.Abs(d-60) > 2 {
		t.Fatalf("trail point is %0.1f px away, want 60", d)
	}
}

func TestSettingsDefaultsValid(t *testing.T) {
	s := Defaults()
	if !s.Valid() {
		t.Fatal("default settings are not valid")
	}
	if s.ToyDelay != 10 || s.NapDelay != 7 || s.Volume != 60 || s.ScrollSteps != 1 || s.RoamSize != 56 || s.SecondCoat != -1 || s.Screen != -1 || !s.Toys || !s.Scroll || !s.HideFullscreen || !s.Autostart || s.Theme != "" {
		t.Fatalf("unexpected defaults: %+v", s)
	}
}

func TestFreeRoamVariety(t *testing.T) {
	var f Follower
	s, m := Defaults(), middle()
	s.FreeRoam = true
	s.RoamSize = 90
	seen := map[Action]bool{}
	toy, hop, moved := false, false, false
	start := f.Advance(dt, m, s)
	origin := start.Origin
	for i := 0; i < 60*180; i++ {
		sc := f.Advance(dt, m, s)
		seen[sc.Pose.Action] = true
		if sc.Toy {
			toy = true
		}
		if f.hopDur > 0 && f.hopElapsed < f.hopDur {
			hop = true
		}
		if sc.Height != 90 {
			t.Fatalf("roam size is %d, want 90", sc.Height)
		}
		if sc.Origin != origin {
			moved = true
		}
	}
	for _, a := range []Action{Idle, Walk, Run, Sleep} {
		if !seen[a] {
			t.Errorf("free roam never did action %v", a)
		}
	}
	if !toy || !hop || !moved {
		t.Fatalf("free roam too simple: toy=%v hop=%v moved=%v", toy, hop, moved)
	}
}

func TestFreeRoamStaysOnScreenAndClickDoesNotJump(t *testing.T) {
	var f Follower
	s, m := Defaults(), middle()
	s.FreeRoam = true
	s.RoamSize = 70
	first := m.Screen
	sc := f.Advance(dt, m, s)
	if sc.Screen != first {
		t.Fatalf("free roam started on %v, want %v", sc.Screen, first)
	}
	m.Screen = image.Rect(1920, 0, 3200, 1080)
	m.Pointer = image.Pt(2500, 500)
	// Let the companion travel for a while, then click and move the pointer
	// to another monitor. It must stay on its screen and never jump.
	for i := 0; i < 120; i++ {
		m.Pointer = image.Pt(2500+i*10, 500+int(200*math.Sin(float64(i))))
		sc = f.Advance(dt, m, s)
		if sc.Screen != first {
			t.Fatalf("free roam moved to screen %v after pointer moved", sc.Screen)
		}
	}
	before := image.Pt(int(math.Round(f.x)), int(math.Round(f.y)))
	m.Buttons = Primary
	for i := 0; i < 8; i++ {
		sc = f.Advance(dt, m, s)
		after := image.Pt(int(math.Round(f.x)), int(math.Round(f.y)))
		if abs(after.X-before.X) > 8 || abs(after.Y-before.Y) > 8 {
			t.Fatalf("click jumped from %v to %v (action %v)", before, after, sc.Pose.Action)
		}
		if sc.Pose.Action == Tap || sc.Pose.Action == Reach || sc.Pose.Action == Purr || sc.Pose.Action == Wake {
			t.Fatalf("click made the companion react with %v", sc.Pose.Action)
		}
		before = after
	}
	m.Buttons = 0
	// A sleeping companion keeps sleeping and stays in place when clicked.
	for i := 0; i < 60*120; i++ {
		sc = f.Advance(dt, m, s)
		if f.roamState == roamStateSleep && sc.Pose.Action == Sleep {
			break
		}
	}
	before = image.Pt(int(math.Round(f.x)), int(math.Round(f.y)))
	m.Buttons = Primary
	sc = f.Advance(dt, m, s)
	after := image.Pt(int(math.Round(f.x)), int(math.Round(f.y)))
	if abs(after.X-before.X) > 2 || abs(after.Y-before.Y) > 2 {
		t.Fatalf("waking click moved the companion from %v to %v", before, after)
	}
	if sc.Pose.Action != Sleep {
		t.Fatalf("click woke the sleeping companion: %v", sc.Pose.Action)
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func TestFreeRoamIgnoresClicksAndWheel(t *testing.T) {
	var f Follower
	s, m := Defaults(), middle()
	s.FreeRoam = true
	s.Toys = false
	s.NoSleep = true
	m.Scroll = 0
	for i := 0; i < 30; i++ {
		f.Advance(dt, m, s)
	}
	bad := func(sc Scene, kind string) {
		switch sc.Pose.Action {
		case Tap, Reach, Purr, Wake, Tumble:
			t.Fatalf("%s made the free roam companion react with %v", kind, sc.Pose.Action)
		}
	}
	for _, btn := range []uint8{Primary, Secondary, Middle} {
		m.Buttons = btn
		for i := 0; i < 20; i++ {
			m.Pointer = image.Pt(100+i, 100+i)
			bad(f.Advance(dt, m, s), "mouse button")
		}
		m.Buttons = 0
		bad(f.Advance(dt, m, s), "mouse button release")
	}
	// Two quick right clicks used to pet the companion.
	for i := 0; i < 2; i++ {
		m.Buttons = Secondary
		bad(f.Advance(dt, m, s), "double right click")
		m.Buttons = 0
		bad(f.Advance(dt, m, s), "double right click release")
	}
	m.Scroll = 2
	bad(f.Advance(dt, m, s), "wheel")
	m.Scroll = 0
	bad(f.Advance(dt, m, s), "wheel end")
}

func TestFreeRoamNeverWalksBackward(t *testing.T) {
	var f Follower
	s, m := Defaults(), middle()
	s.FreeRoam = true
	s.RoamSize = 64
	px, py := 0.0, 0.0
	moving := 0
	for i := 0; i < 60*180; i++ {
		m.Pointer = image.Pt(100+(i*37)%900, 100+(i*53)%600)
		sc := f.Advance(dt, m, s)
		if i > 0 && (f.act == Walk || f.act == Run) {
			dx, dy := f.x-px, f.y-py
			dist := math.Hypot(dx, dy)
			if dist > .05 {
				moving++
				// The ground plane is flattened on screen, so compare the
				// pose heading with the travel direction corrected by Pitch.
				moveHeading := math.Atan2(dy/Pitch, dx)
				if dot := math.Cos(sc.Pose.Heading - moveHeading); dot < .15 {
					t.Fatalf("moved backward at frame %d: dot %.2f action %v", i, dot, f.act)
				}
			}
		}
		px, py = f.x, f.y
	}
	if moving < 60*10 {
		t.Fatalf("free roam hardly moved: %d frames", moving)
	}
}

func TestCuriousModeStaysCloser(t *testing.T) {
	base := Defaults()
	base.Toys, base.NoSleep = false, true
	m := middle()
	m.Pointer = image.Pt(760, 400)
	var normal, curious Follower
	var a, b Scene
	for i := 0; i < 120; i++ {
		a = normal.Advance(dt, m, base)
		s := base
		s.Curious = true
		b = curious.Advance(dt, m, s)
	}
	da := math.Hypot(float64(a.Origin.X-m.Pointer.X), float64(a.Origin.Y-m.Pointer.Y))
	db := math.Hypot(float64(b.Origin.X-m.Pointer.X), float64(b.Origin.Y-m.Pointer.Y))
	if db >= da {
		t.Fatalf("curious mode distance %.2f is not closer than normal %.2f", db, da)
	}
}

func TestCuriousModeDoesNotChangeFreeRoam(t *testing.T) {
	m := middle()
	base := Defaults()
	base.FreeRoam, base.Toys = true, false
	base.NoSleep = true
	var a, b Follower
	for i := 0; i < 600; i++ {
		sa := a.Advance(dt, m, base)
		s := base
		s.Curious = true
		sb := b.Advance(dt, m, s)
		if sa != sb {
			t.Fatalf("curious changed free roam at tick %d", i)
		}
	}
}

func TestRoamWalkSettings(t *testing.T) {
	s := Defaults()
	for _, bad := range []int{1, 31, 0, -5} {
		s.RoamWalk = bad
		if s.Valid() {
			t.Fatalf("RoamWalk %d should be invalid", bad)
		}
	}
	s = Defaults()
	for _, good := range []int{2, 8, 30} {
		s.RoamWalk = good
		if !s.Valid() {
			t.Fatalf("RoamWalk %d should be valid", good)
		}
	}
	m := middle()
	run := func(walk int) int {
		var f Follower
		s, m := Defaults(), m
		s.FreeRoam, s.Toys, s.NoSleep, s.RoamWalk = true, false, true, walk
		for i := 0; i < 60*60; i++ {
			f.Advance(dt, m, s)
		}
		return f.wanderN
	}
	if fast, slow := run(2), run(30); fast <= slow {
		t.Fatalf("short walk pause gave %d targets, long pause gave %d", fast, slow)
	}
}

func TestTimeOfDayReactions(t *testing.T) {
	if m, n := dayMode(time.Date(2026, 6, 1, 9, 0, 0, 0, time.Local)); !m || n {
		t.Fatal("9:00 should be morning")
	}
	if m, n := dayMode(time.Date(2026, 6, 1, 23, 0, 0, 0, time.Local)); m || !n {
		t.Fatal("23:00 should be night")
	}
	if m, n := dayMode(time.Time{}); m || n {
		t.Fatal("zero time should disable reactions")
	}
	var day, night Follower
	s := Defaults()
	countdown := func(f *Follower, now time.Time) Action {
		m := middle()
		m.Now = now
		var sc Scene
		for i := 0; i < 300; i++ {
			sc = f.Advance(dt, m, s)
		}
		return sc.Pose.Action
	}
	if got := countdown(&night, time.Date(2026, 6, 1, 23, 0, 0, 0, time.Local)); got != Sleep {
		t.Fatalf("night after 5 s idle: got %v, want sleep", got)
	}
	if got := countdown(&day, time.Date(2026, 6, 1, 10, 0, 0, 0, time.Local)); got == Sleep {
		t.Fatal("morning should have more energy than night")
	}
}

func TestFetchPlacedToy(t *testing.T) {
	var f Follower
	s, m := Defaults(), middle()
	f.Advance(dt, m, s)
	target := image.Pt(850, 420)
	f.PlaceToy(target)
	arrived, sawToy := false, false
	var sc Scene
	for i := 0; i < 6*60; i++ {
		sc = f.Advance(dt, m, s)
		if !sc.FetchToy || sc.FetchPos != target {
			t.Fatalf("fetch at frame %d lost its target: %+v", i, sc)
		}
		if sc.Toy {
			t.Fatal("relative toy should not replace a placed toy")
		}
		if sc.Pose.Action == Tumble {
			arrived = true
		}
		sawToy = true
	}
	if !sawToy || !arrived {
		t.Fatal("companion did not reach and play with the placed toy")
	}
	for i := 0; i < 7*60; i++ {
		sc = f.Advance(dt, m, s)
	}
	if sc.FetchToy || !sc.FetchPos.Eq(image.Point{}) {
		t.Fatalf("fetch did not end: %+v", sc)
	}
}

func TestRoamBoundsAndSecondSettings(t *testing.T) {
	screen := image.Rect(0, 0, 1200, 800)
	cases := map[string]image.Rectangle{
		"":       screen,
		"left":   image.Rect(0, 0, 600, 800),
		"right":  image.Rect(600, 0, 1200, 800),
		"top":    image.Rect(0, 0, 1200, 400),
		"bottom": image.Rect(0, 400, 1200, 800),
		"center": image.Rect(300, 200, 900, 600),
	}
	for zone, want := range cases {
		if got := roamBounds(screen, zone, 56); got != want {
			t.Errorf("zone %q: got %v, want %v", zone, got, want)
		}
	}
	var f Follower
	s, m := Defaults(), middle()
	s.FreeRoam = true
	s.RoamZone = "left"
	for i := 0; i < 120; i++ {
		f.Advance(dt, m, s)
		if f.wx > 600 {
			t.Fatalf("free roam left target %v", f.wx)
		}
	}
	s.RoamZone = "right"
	if !s.Valid() {
		t.Fatal("valid roam zone rejected")
	}
	s = Defaults()
	s.RoamZone = "corner"
	if s.Valid() {
		t.Fatal("unknown roam zone accepted")
	}
}
