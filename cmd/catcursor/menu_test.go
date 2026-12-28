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
	used := map[int]bool{toggle: true, nap: true, still: true, reset: true, quit: true, settingsWindow: true}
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
	visible      bool
	draws, hides int
}

func (d *dummy) sample() (cat.Sample, bool, error) {
	return cat.Sample{Pointer: image.Pt(400, 400), Scale: 1}, d.visible, nil
}
func (d *dummy) paint(*image.RGBA, image.Point, bool) error { d.draws++; return nil }
func (d *dummy) hide()                                      { d.hides++ }
func (d *dummy) close()                                     {}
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
