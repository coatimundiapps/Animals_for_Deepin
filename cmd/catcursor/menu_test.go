package main

import (
	"catcursor/internal/cat"
	"encoding/json"
	"image"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func english(t *testing.T) {
	t.Helper()
	t.Setenv("LC_ALL", "en_US.UTF-8")
	t.Setenv("LC_MESSAGES", "en_US.UTF-8")
	t.Setenv("LANG", "en_US.UTF-8")
}

func TestMenuSavesPreferences(t *testing.T) {
	english(t)
	a := app{settings: cat.Defaults(), config: filepath.Join(t.TempDir(), "prefs", "preferences.json")}
	for _, item := range []int{coatFirst + int(cat.Ginger), sizeFirst + 3, gapFirst, speedFirst + 2, nap, still, toggle} {
		if a.choose(item) {
			t.Error("early exit")
		}
	}
	data, err := os.ReadFile(a.config)
	if err != nil {
		t.Fatal(err)
	}
	var saved cat.Settings
	if err = json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	if saved != a.settings || saved.Coat != cat.Ginger || saved.Size != 104 || saved.Gap != 1 || saved.Speed != 100 || !saved.NoSleep || !saved.Still || !a.paused {
		t.Error("menu did not round trip")
	}
	a.choose(reset)
	if a.settings != cat.Defaults() || !a.choose(quit) {
		t.Error("reset or quit failed")
	}
}

func TestMenuListsEveryAnimal(t *testing.T) {
	english(t)
	a := app{settings: cat.Defaults(), config: ""}
	used := map[int]bool{toggle: true, nap: true, still: true, reset: true, quit: true, settingsWindow: true, nextAnimal: true, prevAnimal: true, placeToy: true}
	for _, g := range a.groups() {
		for i := range g.labels {
			if used[g.base+i] {
				t.Errorf("menu id %d is used twice", g.base+i)
			}
			used[g.base+i] = true
		}
	}
	names := a.groups()[0].labels
	if len(names) != cat.Coats || len(names) != 34 {
		t.Fatalf("menu lists %d animals", len(names))
	}
	for i, name := range names {
		a.choose(coatFirst + i)
		if int(a.settings.Coat) != i || !a.settings.Valid() || a.settings.Coat.Name() != name {
			t.Errorf("menu cannot choose %s", name)
		}
	}
	if a.pauseTitle() != "Pause turtle" {
		t.Error("pause does not name the animal")
	}
}

func TestMenuTranslations(t *testing.T) {
	a := app{settings: cat.Defaults(), config: filepath.Join(t.TempDir(), "preferences.json")}
	want := map[string]string{
		"en": "Settings…", "fr": "Réglages…", "de": "Einstellungen…",
		"es": "Configuración…", "ja": "設定…", "pt": "Configurações…",
		"th": "การตั้งค่า…", "zh": "设置…",
	}
	for lang, label := range want {
		a.settings.Language = lang
		if got := a.groups()[0].labels[0]; got != AnimalName(lang, cat.Coati) {
			t.Errorf("%s: first animal is %q", lang, got)
		}
		if got := T(EffectiveLanguage(a.settings.Language), "settings"); got != label {
			t.Errorf("%s: settings label is %q", lang, got)
		}
		for _, g := range a.groups() {
			if len(g.labels) == 0 || g.title == "" {
				t.Errorf("%s: empty menu group", lang)
			}
		}
	}
	a.settings.Language = "fr"
	a.settings.Coat = cat.Ginger
	if got := a.pauseTitle(); got != "Mettre chat en pause" {
		t.Errorf("French pause title is %q", got)
	}
	a.settings.Coat = cat.Coati
	if got := a.pauseTitle(); got != "Mettre coati en pause" {
		t.Errorf("French coati pause title is %q", got)
	}
	a.settings.Language = "de"
	if a.pauseTitle() != "coati pausieren" {
		t.Errorf("German pause title is %q", a.pauseTitle())
	}
}

type dummy struct {
	visible       bool
	draws, hides  int
	buttons       uint8
	present       bool
	pt            image.Point
	img           *image.RGBA
	top           image.Point
	typingNow     bool
	shortcut      string
	shortcutHits  []bool
	markerImg     *image.RGBA
	markerTop     image.Point
	markerDraws   int
	markerHides   int
	markerVisible bool
}

func (d *dummy) sample() (cat.Sample, bool, error) {
	pt := d.pt
	if pt == (image.Point{}) {
		pt = image.Pt(400, 400)
	}
	return cat.Sample{Pointer: pt, Scale: 1, Buttons: d.buttons}, d.visible, nil
}
func (d *dummy) paint(img *image.RGBA, top image.Point, _ bool) error {
	d.draws++
	d.img, d.top = img, top
	return nil
}
func (d *dummy) hide()                   { d.hides++ }
func (d *dummy) close()                  {}
func (d *dummy) typing() bool            { return d.typingNow }
func (d *dummy) setShortcut(text string) { d.shortcut = text }
func (d *dummy) takeShortcut() bool {
	if len(d.shortcutHits) == 0 {
		return false
	}
	hit := d.shortcutHits[0]
	d.shortcutHits = d.shortcutHits[1:]
	return hit
}
func (d *dummy) showMarker(img *image.RGBA, top image.Point) {
	d.markerImg, d.markerTop = img, top
	d.markerDraws++
	d.markerVisible = true
}
func (d *dummy) hideMarker() {
	d.markerHides++
	d.markerVisible = false
}
func TestVisibility(t *testing.T) {
	a := app{settings: cat.Defaults()}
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
	a.choose(toggle)
	tick()
	tick()
	a.choose(toggle)
	tick()
	o.visible = false
	tick()
	tick()
	if o.draws != 2 || o.hides != 2 || a.shown {
		t.Fatalf("unexpected visibility: %+v", o)
	}
}

func TestStatusTranslations(t *testing.T) {
	for _, lang := range cat.Languages {
		for _, key := range []string{"status_active", "status_sleeping", "status_paused", "status_placing", "status_presenting", "status_discreet"} {
			if T(lang, key) == key {
				t.Errorf("%s: missing translation for %s", lang, key)
			}
		}
	}
}

func TestUnchangedSceneDrawsOnlyOnce(t *testing.T) {
	a := app{settings: cat.Defaults()}
	a.settings.Still = true
	o := &dummy{visible: true}
	now := time.Now()
	for i := 0; i < 8; i++ {
		now = now.Add(time.Second / 60)
		if _, err := a.tick(o, now); err != nil {
			t.Fatal(err)
		}
	}
	if o.draws != 1 {
		t.Fatalf("still companion drew %d frames, want 1", o.draws)
	}
}

func TestMenuNextPreviousAnimal(t *testing.T) {
	english(t)
	a := app{settings: cat.Defaults(), config: ""}
	a.choose(nextAnimal)
	if a.settings.Coat != cat.Coat(1) {
		t.Fatalf("next animal gave %v", a.settings.Coat)
	}
	a.choose(prevAnimal)
	a.choose(prevAnimal)
	if int(a.settings.Coat) != cat.Coats-1 {
		t.Fatalf("previous animal wrapped to %d", a.settings.Coat)
	}
}

func TestAllMenuTranslationsComplete(t *testing.T) {
	en := stringsByLanguage["en"]
	for _, lang := range cat.Languages {
		table := stringsByLanguage[lang]
		if len(table) != len(en) {
			t.Errorf("%s has %d menu texts, want %d", lang, len(table), len(en))
		}
		for key := range en {
			if got, ok := table[key]; !ok || got == "" {
				t.Errorf("%s: missing menu text %s", lang, key)
			}
		}
	}
	for _, lang := range cat.Languages {
		for i := 0; i < cat.Coats; i++ {
			if got := AnimalName(lang, cat.Coat(i)); got == "" {
				t.Errorf("%s: empty name for coat %d", lang, i)
			}
		}
		if len(animalNamesByLanguage[lang]) != 0 && len(animalNamesByLanguage[lang]) != cat.Coats {
			t.Errorf("%s has %d animal names, want %d", lang, len(animalNamesByLanguage[lang]), cat.Coats)
		}
	}
}

func (d *dummy) presenting() bool { return d.present }

func TestPresentationModePausesAndResumes(t *testing.T) {
	english(t)
	a := app{settings: cat.Defaults()}
	o := &dummy{visible: true}
	now := time.Now()
	tick := func() {
		now = now.Add(time.Second / 60)
		if _, err := a.tick(o, now); err != nil {
			t.Fatal(err)
		}
	}
	tick()
	if !a.shown || a.statusKey != "active" {
		t.Fatalf("companion did not start: shown=%v status=%q", a.shown, a.statusKey)
	}
	o.present = true
	tick()
	if a.shown || o.hides == 0 || a.statusKey != "presenting" {
		t.Fatalf("meeting did not pause: shown=%v hides=%d status=%q", a.shown, o.hides, a.statusKey)
	}
	o.present = false
	tick()
	if !a.shown || a.statusKey != "active" {
		t.Fatalf("companion did not resume after meeting: shown=%v status=%q", a.shown, a.statusKey)
	}
	a.settings.PresentMode = false
	o.present = true
	hides := o.hides
	tick()
	if !a.shown || o.hides != hides {
		t.Fatal("disabled presentation mode still paused")
	}
}

func TestPlaceToyAction(t *testing.T) {
	english(t)
	a := app{settings: cat.Defaults(), config: ""}
	o := &dummy{visible: true}
	now := time.Now()
	a.choose(placeToy)
	if !a.placingToy || a.statusKey != "placing" {
		t.Fatal("place toy action did not arm placement")
	}
	o.buttons = cat.Primary
	now = now.Add(time.Second / 60)
	if _, err := a.tick(o, now); err != nil {
		t.Fatal(err)
	}
	if a.placingToy || !a.lastScene.FetchToy || a.lastScene.FetchPos != o.pointer() {
		t.Fatalf("click did not place toy: placing=%v scene=%+v", a.placingToy, a.lastScene)
	}
}

func (d *dummy) pointer() image.Point { return image.Pt(400, 400) }

func TestSecondCompanionSharesSize(t *testing.T) {
	english(t)
	a := app{settings: cat.Defaults()}
	a.settings.Size = 104
	a.settings.SecondCoat = int(cat.Black)
	o := &dummy{visible: true}
	now := time.Now()
	for i := 0; i < 2; i++ {
		now = now.Add(time.Second / 60)
		if _, err := a.tick(o, now); err != nil {
			t.Fatal(err)
		}
	}
	if a.lastScene.Height != 104 || a.lastScene2.Height != 104 {
		t.Fatalf("companion heights: %d and %d, want 104 and 104", a.lastScene.Height, a.lastScene2.Height)
	}
	a.settings.FreeRoam = true
	a.settings.RoamSize = 78
	a.follower, a.second = cat.Follower{}, cat.Follower{}
	for i := 0; i < 2; i++ {
		now = now.Add(time.Second / 60)
		if _, err := a.tick(o, now); err != nil {
			t.Fatal(err)
		}
	}
	if a.lastScene.Height != 78 || a.lastScene2.Height != 78 {
		t.Fatalf("roam heights: %d and %d, want 78 and 78", a.lastScene.Height, a.lastScene2.Height)
	}
}

func TestSecondCompanionNotClipped(t *testing.T) {
	english(t)
	a := app{settings: cat.Defaults()}
	a.settings.Size = 104
	a.settings.SecondCoat = int(cat.Black)
	o := &dummy{visible: true}
	now := time.Now()
	check := func() {
		now = now.Add(time.Second / 60)
		if _, err := a.tick(o, now); err != nil {
			t.Fatal(err)
		}
		if o.img == nil {
			t.Fatal("nothing painted")
		}
		fr1 := a.renderer.Render(a.lastScene.Pose, a.lastScene.Height)
		fr2 := a.renderer2.Render(a.lastScene2.Pose, a.lastScene2.Height)
		screen := a.lastScene.Screen
		r1 := fr1.Image.Rect.Add(fr1.Place(a.lastScene.Origin, screen).Sub(o.top))
		r2 := fr2.Image.Rect.Add(fr2.Place(a.lastScene2.Origin, screen).Sub(o.top))
		if !r1.In(o.img.Rect) || !r2.In(o.img.Rect) {
			t.Fatalf("companion clipped: canvas %v, first %v, second %v", o.img.Rect, r1, r2)
		}
	}
	for i := 0; i < 45; i++ {
		o.pt = image.Pt(100+i*20, 400)
		check()
	}
	for i := 0; i < 45; i++ {
		o.pt = image.Pt(1000-i*20, 400)
		check()
	}
	for i := 0; i < 45; i++ {
		o.pt = image.Pt(400, 100+i*12)
		check()
	}
}

func TestPresentationMatch(t *testing.T) {
	yes := [][2]string{
		{"zoom", "Zoom Meeting"},
		{"Microsoft Teams", "Meeting"},
		{"google-chrome", "Meet - abc-defg-hij - Google Chrome"},
		{"firefox", "Screen sharing - Firefox"},
		{"xdg-desktop-portal", "Share screen"},
		{"obs", "OBS"},
		{"deepin-meeting", "Réunion"},
	}
	for _, c := range yes {
		if !presentationMatch(c[0], c[1]) {
			t.Errorf("not detected: %v", c)
		}
	}
	no := [][2]string{
		{"catcursor", "Animals cursor for Deepin"},
		{"firefox", "Le Monde - Firefox"},
		{"org.gnome.Nautilus", "Home"},
		{"", ""},
	}
	for _, c := range no {
		if presentationMatch(c[0], c[1]) {
			t.Errorf("false positive: %v", c)
		}
	}
}
