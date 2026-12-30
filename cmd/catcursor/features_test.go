package main

import (
	"image"
	"testing"
	"time"

	"catcursor/internal/cat"
)

func TestGlobalShortcutTogglesCompanion(t *testing.T) {
	english(t)
	a := app{settings: cat.Defaults()}
	o := &dummy{visible: true, shortcutHits: []bool{false, true, true}}
	now := time.Now()
	tick := func() {
		now = now.Add(time.Second / 60)
		if _, err := a.tick(o, now); err != nil {
			t.Fatal(err)
		}
	}
	tick()
	if o.shortcut != "Ctrl+Alt+Shift+C" {
		t.Fatalf("shortcut registered as %q", o.shortcut)
	}
	if !a.shown || a.paused {
		t.Fatal("companion should start visible and running")
	}
	tick()
	if !a.paused || a.shown || o.hides == 0 {
		t.Fatalf("shortcut did not pause: paused=%v shown=%v hides=%d", a.paused, a.shown, o.hides)
	}
	tick()
	if a.paused || !a.shown {
		t.Fatalf("shortcut did not resume: paused=%v shown=%v", a.paused, a.shown)
	}
	a.settings.ShortcutEnabled = false
	tick()
	if o.shortcut != "" {
		t.Fatalf("disabled shortcut still registered as %q", o.shortcut)
	}
}

func TestTypingHidesWithoutResettingFollower(t *testing.T) {
	english(t)
	a := app{settings: cat.Defaults()}
	a.settings.HideTyping = true
	o := &dummy{visible: true}
	now := time.Now()
	tick := func() {
		now = now.Add(time.Second / 60)
		if _, err := a.tick(o, now); err != nil {
			t.Fatal(err)
		}
	}
	tick()
	tick()
	before := a.follower
	o.typingNow = true
	tick()
	if a.shown || o.hides == 0 || a.statusKey != "discreet" {
		t.Fatalf("typing did not hide discreetly: shown=%v hides=%d status=%q", a.shown, o.hides, a.statusKey)
	}
	if a.follower != before {
		t.Fatal("typing reset the follower")
	}
	o.typingNow = false
	tick()
	if !a.shown || a.statusKey != "active" {
		t.Fatalf("companion did not resume after typing: shown=%v status=%q", a.shown, a.statusKey)
	}
	a.settings.HideTyping = false
	o.typingNow = true
	hides := o.hides
	tick()
	if !a.shown || o.hides != hides {
		t.Fatal("disabled typing mode still paused")
	}
}

func TestPointerMarkerVisibilityAndGeometry(t *testing.T) {
	english(t)
	a := app{settings: cat.Defaults()}
	a.settings.HidePointer = true
	o := &dummy{visible: true, pt: image.Pt(400, 300)}
	now := time.Now()
	tick := func() {
		now = now.Add(time.Second / 60)
		if _, err := a.tick(o, now); err != nil {
			t.Fatal(err)
		}
	}
	tick()
	if !a.markerShown || !o.markerVisible || o.markerImg == nil {
		t.Fatal("automatic marker should show when the pointer is hidden")
	}
	n := o.markerImg.Rect.Dx()
	if n != 12 || o.markerTop != image.Pt(400-n/2, 300-n/2) {
		t.Fatalf("marker geometry: size=%d top=%v", n, o.markerTop)
	}
	a.settings.PointerMark = "ring"
	a.settings.PointerMarkSize = 99
	tick()
	if o.markerImg.Rect.Dx() != 32 {
		t.Fatalf("marker size was not clamped to 32: %d", o.markerImg.Rect.Dx())
	}
	a.settings.PointerMark = "off"
	tick()
	if a.markerShown || o.markerVisible || o.markerHides == 0 {
		t.Fatal("off marker is still visible")
	}
	a.settings.PointerMark = "paw"
	o.typingNow = true
	a.settings.HideTyping = true
	tick()
	if a.markerShown || o.markerVisible {
		t.Fatal("marker remained visible while typing hid the companion")
	}
}
