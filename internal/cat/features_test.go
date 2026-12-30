package cat

import (
	"image"
	"testing"
)

func TestShortcutParsingAndDDETrigger(t *testing.T) {
	for _, text := range []string{"Ctrl+Alt+Shift+C", "Meta+F5", "Alt+Left", "Ctrl+space", "Ctrl+Shift+PageDown"} {
		s, ok := ParseShortcut(text)
		if !ok {
			t.Fatalf("valid shortcut %q rejected", text)
		}
		if _, ok := ParseShortcut(s.String()); !ok {
			t.Fatalf("canonical form %q rejected", s.String())
		}
		if s.DDETrigger() == "" {
			t.Fatalf("empty DDE trigger for %q", text)
		}
	}
	for _, text := range []string{"", "C", "Shift+C", "Ctrl+", "Ctrl+F25", "Ctrl+é"} {
		if _, ok := ParseShortcut(text); ok {
			t.Errorf("invalid shortcut %q accepted", text)
		}
	}
	s, _ := ParseShortcut("Ctrl+Alt+Shift+C")
	if got := s.DDETrigger(); got != "<Control><Alt><Shift>C" {
		t.Fatalf("DDE trigger is %q", got)
	}
	d, ok := Defaults().Shortcut, ValidShortcut(Defaults().Shortcut)
	if !ok || d == "Ctrl+Alt+C" {
		t.Fatalf("default shortcut %q conflicts with the Deepin screenshot OCR shortcut", d)
	}
}

func TestMarkerImages(t *testing.T) {
	for _, kind := range []string{"dot", "ring", "paw", "off", "bogus"} {
		img := MarkerImage(kind, 400, "#ff4d8d")
		if kind == "off" || kind == "bogus" {
			if img != nil {
				t.Errorf("%s should not draw a marker", kind)
			}
			continue
		}
		if img == nil || img.Rect != (image.Rect(0, 0, 64, 64)) {
			t.Fatalf("%s: unexpected image bounds %v", kind, img)
		}
		nonEmpty := false
		for i := 3; i < len(img.Pix); i += 4 {
			if img.Pix[i] != 0 {
				nonEmpty = true
				break
			}
		}
		if !nonEmpty {
			t.Errorf("%s marker is empty", kind)
		}
	}
	if !ValidMarkerColor("#ff4d8d") || ValidMarkerColor("pink") || ValidMarkerColor("#fff") {
		t.Fatal("marker colour validation is wrong")
	}
}
