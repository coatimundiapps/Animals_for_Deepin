package main

import (
	"catcursor/internal/cat"
	"github.com/jezek/xgb"
	"github.com/jezek/xgb/shape"
	x "github.com/jezek/xgb/xproto"
	"image"
	"os"
	"testing"
	"time"
)

func TestXWindow(t *testing.T) {
	if os.Getenv("CAT_CURSOR_NATIVE_TEST") != "1" {
		t.Skip("requires a private X display")
	}
	a := app{smoke: true}
	for _, alpha := range []bool{false, true} {
		if alpha {
			// Owning the compositor selection forces the ARGB code path on a
			// disposable server. This never runs on a normal desktop.
			if os.Getenv("DISPLAY") != ":73" || os.Getenv("CAT_CURSOR_TEST_XVFB") != "1" {
				continue
			}
			c, err := xgb.NewConn()
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()
			name := "_NET_WM_CM_S0"
			sel, err := x.InternAtom(c, false, uint16(len(name)), name).Reply()
			if err != nil {
				t.Fatal(err)
			}
			if previous, e := x.GetSelectionOwner(c, sel.Atom).Reply(); e != nil || previous.Owner != 0 {
				t.Fatal("test needs a bare virtual X server")
			}
			if err = x.SetSelectionOwnerChecked(c, x.Setup(c).DefaultScreen(c).Root, sel.Atom, x.TimeCurrentTime).Check(); err != nil {
				t.Fatal(err)
			}
		}
		o, err := a.open()
		if err != nil {
			t.Fatal(err)
		}
		w := o.(*xOverlay)
		if w.alpha != alpha {
			t.Errorf("did not exercise expected compositor path %v", alpha)
		}
		m, visible, err := o.sample()
		if err != nil || !visible {
			t.Fatalf("pointer sample: %v", err)
		}
		var r cat.Renderer
		for _, h := range []int{38, 56, 208, 384, 56} {
			f := r.Render(cat.Pose{Action: cat.Walk, Phase: .5, Heading: 2.31, Coat: cat.Black}, h)
			p := f.Ink.Min.Add(f.Ink.Max).Div(2)
			top := m.Pointer.Sub(p)
			if err = o.paint(f.Image, top, true); err != nil {
				t.Fatal(err)
			}
			input, err := shape.GetRectangles(w.conn, w.win, shape.SkInput).Reply()
			if err != nil || len(input.Rectangles) > 0 {
				t.Fatalf("input region not empty: %v", err)
			}
			pointer, err := x.QueryPointer(w.conn, w.root).Reply()
			if err != nil || pointer.Child == w.win {
				t.Fatalf("overlay intercepts input: %v", err)
			}
			g, err := x.GetGeometry(w.conn, x.Drawable(w.win)).Reply()
			if err != nil || int(g.Width) != 2*h || image.Pt(int(g.X), int(g.Y)) != top {
				t.Fatalf("window dimensions incorrect at %d: geometry %+v at %d,%d want %d x %d at %+v (%v)", h, g, g.X, g.Y, 2*h, 2*h, top, err)
			}
			if _, _, err := o.sample(); err != nil {
				t.Fatal(err)
			}
			o.hide()
			attr, err := x.GetWindowAttributes(w.conn, w.win).Reply()
			if err != nil || attr.MapState != x.MapStateUnmapped {
				t.Fatal("pause did not unmap overlay")
			}
		}
		o.close()
	}
}

func TestOverlayToyAndPresentation(t *testing.T) {
	if os.Getenv("CAT_CURSOR_NATIVE_TEST") != "1" {
		t.Skip("requires a private X display")
	}
	a := app{smoke: true}
	o, err := a.open()
	if err != nil {
		t.Fatal(err)
	}
	defer o.close()
	w := o.(*xOverlay)
	ts, ok := o.(toySurface)
	if !ok {
		t.Fatal("overlay cannot show a placed toy")
	}
	tile, _ := cat.ToyTile(56, .5, cat.ToyBall)
	top := image.Pt(30, 40)
	ts.showToy(tile, top)
	g, err := x.GetGeometry(w.conn, x.Drawable(w.toy)).Reply()
	if err != nil || int(g.Width) != tile.Rect.Dx() || int(g.Height) != tile.Rect.Dy() || image.Pt(int(g.X), int(g.Y)) != top {
		t.Fatalf("toy window geometry: %+v %v", g, err)
	}
	input, err := shape.GetRectangles(w.conn, w.toy, shape.SkInput).Reply()
	if err != nil || len(input.Rectangles) > 0 {
		t.Fatalf("toy window intercepts input: %v", err)
	}
	ts.hideToy()
	attr, err := x.GetWindowAttributes(w.conn, w.toy).Reply()
	if err != nil || attr.MapState != x.MapStateUnmapped {
		t.Fatal("toy window did not hide")
	}
	c := w.conn
	fake, err := x.NewWindowId(c)
	if err != nil {
		t.Fatal(err)
	}
	if err = x.CreateWindowChecked(c, 0, fake, w.root, 0, 0, 10, 10, 0, x.WindowClassInputOutput, 0, 0, nil).Check(); err != nil {
		t.Fatal(err)
	}
	defer x.DestroyWindow(c, fake)
	class := []byte("zoom\x00Zoom\x00")
	x.ChangeProperty(c, x.PropModeReplace, fake, x.AtomWmClass, x.AtomString, 8, uint32(len(class)), class)
	list := []byte{byte(fake), byte(fake >> 8), byte(fake >> 16), byte(fake >> 24)}
	x.ChangeProperty(c, x.PropModeReplace, w.root, w.atomClientList, x.AtomWindow, 32, 1, list)
	w.lastPresent = time.Time{}
	if !o.(presenter).presenting() {
		t.Fatal("meeting window was not detected")
	}
	x.DeleteProperty(c, w.root, w.atomClientList)
	w.lastPresent = time.Time{}
	if o.(presenter).presenting() {
		t.Fatal("session did not resume after the meeting window closed")
	}
}

func TestX11MarkerAndShortcutGrab(t *testing.T) {
	if os.Getenv("CAT_CURSOR_NATIVE_TEST") != "1" {
		t.Skip("requires a private X display")
	}
	a := app{smoke: true}
	o, err := a.open()
	if err != nil {
		t.Fatal(err)
	}
	defer o.close()
	w := o.(*xOverlay)
	ms, ok := o.(markSurface)
	if !ok {
		t.Fatal("overlay cannot show a pointer marker")
	}
	img := cat.MarkerImage("paw", 16, "#ff4d8d")
	top := image.Pt(120, 80)
	ms.showMarker(img, top)
	g, err := x.GetGeometry(w.conn, x.Drawable(w.marker)).Reply()
	if err != nil || int(g.Width) != 16 || int(g.Height) != 16 || image.Pt(int(g.X), int(g.Y)) != top {
		t.Fatalf("marker window geometry: %+v %v", g, err)
	}
	input, err := shape.GetRectangles(w.conn, w.marker, shape.SkInput).Reply()
	if err != nil || len(input.Rectangles) > 0 {
		t.Fatalf("marker window intercepts input: %v", err)
	}
	ms.hideMarker()
	attr, err := x.GetWindowAttributes(w.conn, w.marker).Reply()
	if err != nil || attr.MapState != x.MapStateUnmapped {
		t.Fatal("marker window did not hide")
	}
	w.setShortcut("Ctrl+Alt+Shift+C")
	if !w.shortcutGrab || w.shortcutKey == 0 {
		t.Fatal("X11 shortcut grab was not installed")
	}
	if w.takeShortcut() {
		t.Fatal("shortcut fired without a key press")
	}
	w.setShortcut("")
	if w.shortcutGrab {
		t.Fatal("X11 shortcut grab was not released")
	}
}
