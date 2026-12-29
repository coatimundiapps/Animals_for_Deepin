package cat

import (
	"bytes"
	"image"
	"testing"
	"time"
)

func TestSeasonalAccessoryAndThemes(t *testing.T) {
	if SeasonalAccessory(time.Date(2026, time.January, 5, 0, 0, 0, 0, time.UTC)) != 1 {
		t.Error("winter should give the hat")
	}
	if SeasonalAccessory(time.Date(2026, time.October, 5, 0, 0, 0, 0, time.UTC)) != 2 {
		t.Error("autumn should give the leaf")
	}
	if SeasonalAccessory(time.Date(2026, time.June, 5, 0, 0, 0, 0, time.UTC)) != 0 {
		t.Error("summer should have no accessory")
	}
	for name, want := range map[string]uint8{"": 0, "warm": 1, "cool": 2, "pastel": 3, "mono": 4, "bogus": 0} {
		if got := ColorThemeIndex(name); got != want {
			t.Errorf("ColorThemeIndex(%q) = %d, want %d", name, got, want)
		}
	}
	s := Defaults()
	s.CoatTheme = "bogus"
	if s.Valid() {
		t.Error("unknown coat theme should be invalid")
	}
	for _, theme := range []string{"", "warm", "cool", "pastel", "mono"} {
		s.CoatTheme = theme
		if !s.Valid() {
			t.Errorf("coat theme %q should be valid", theme)
		}
	}
}

func TestAccessoryAndPaletteChangePixels(t *testing.T) {
	for _, coat := range []Coat{Coati, Black, Ginger} {
		for _, p := range []Pose{
			{Action: Idle, Phase: .2, Heading: .4, Coat: coat, Accessory: 1},
			{Action: Idle, Phase: .2, Heading: .4, Coat: coat, Accessory: 2},
			{Action: Idle, Phase: .2, Heading: .4, Coat: coat, Palette: 1},
			{Action: Idle, Phase: .2, Heading: .4, Coat: coat, Palette: 2},
			{Action: Idle, Phase: .2, Heading: .4, Coat: coat, Palette: 3},
			{Action: Idle, Phase: .2, Heading: .4, Coat: coat, Palette: 4},
		} {
			var r Renderer
			base := r.Render(Pose{Action: p.Action, Phase: p.Phase, Heading: p.Heading, Coat: p.Coat}, 56)
			before := append([]byte(nil), base.Image.Pix...)
			got := r.Render(p, 56)
			same := len(before) == len(got.Image.Pix)
			for i := range before {
				if i >= len(got.Image.Pix) || before[i] != got.Image.Pix[i] {
					same = false
					break
				}
			}
			if same {
				t.Errorf("coat %d accessory %d palette %d did not change pixels", coat, p.Accessory, p.Palette)
			}
			if got.Ink.Empty() || !got.Ink.In(got.Image.Rect) {
				t.Errorf("coat %d accessory %d palette %d has bad ink %v", coat, p.Accessory, p.Palette, got.Ink)
			}
			for i := 0; i < len(got.Image.Pix); i += 4 {
				q := got.Image.Pix[i : i+4]
				if max(q[0], q[1], q[2]) > q[3] {
					t.Fatalf("unpremultiplied pixel for coat %d accessory %d palette %d", coat, p.Accessory, p.Palette)
				}
			}
		}
	}
}

func TestToyTileAndThemedIcons(t *testing.T) {
	tile, anchor := ToyTile(56, .4, ToyBall)
	if tile.Rect.Dx() < 100 || tile.Rect.Dy() < 70 || anchor.X <= 0 || anchor.Y <= 0 {
		t.Fatalf("bad toy tile %v anchor %v", tile.Rect, anchor)
	}
	opaque := false
	for i := 3; i < len(tile.Pix); i += 4 {
		if tile.Pix[i] != 0 {
			opaque = true
			break
		}
	}
	if !opaque {
		t.Fatal("empty toy tile")
	}
	light := PNG(IconTheme(Coati, 64, false))
	dark := PNG(IconTheme(Coati, 64, true))
	if len(light) < 200 || len(dark) < 200 || string(light) == string(dark) {
		t.Fatal("light and dark tray icons should differ")
	}
	if _, _, err := image.Decode(bytes.NewReader(dark)); err != nil {
		t.Fatalf("dark tray icon is not a valid PNG: %v", err)
	}
}
