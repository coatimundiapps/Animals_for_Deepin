//go:build linux

package main

// Wayland backend prototype for Deepin/Treeland. It creates click-through
// overlay surfaces with wlr-layer-shell and reads pointer state from an older
// DDE seat protocol, XWayland plus a relative input-device reader, or the
// reader alone.

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"image"
	"math"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"catcursor/internal/cat"
	"github.com/jezek/xgb"
	"github.com/jezek/xgb/screensaver"
	"github.com/jezek/xgb/xinerama"
	x "github.com/jezek/xgb/xproto"
	"golang.org/x/sys/unix"
)

type wlOutput struct {
	objID, name  uint32
	x, y         int
	transform    int
	scale        int
	modeW, modeH int
	hasMode      bool
	done         bool
}

func (o *wlOutput) logicalSize() (int, int) {
	w, h := o.modeW, o.modeH
	if o.transform == 5 || o.transform == 6 || o.transform == 7 {
		w, h = h, w
	}
	s := max(1, o.scale)
	return w / s, h / s
}

func (o *wlOutput) rect() image.Rectangle {
	w, h := o.logicalSize()
	return image.Rect(o.x, o.y, o.x+w, o.y+h)
}

type wlBuffer struct {
	id         uint32
	mem        []byte
	width      int
	height     int
	stride     int
	busy, dead bool
	destroyed  bool
}

type wlWindow struct {
	o              *waylandOverlay
	surface, layer uint32
	output         *wlOutput
	configured     bool
	mapped         bool
	width, height  int
	layerW, layerH int
	margins        image.Point
	buffers        []*wlBuffer
}

type waylandOverlay struct {
	c                        *wlConn
	registry, compositor     uint32
	shm, layerShell          uint32
	outputs                  []*wlOutput
	preferredScreen          int
	mainWin, markWin, toyWin *wlWindow
	// pointer sources
	ddeSeat, ddePointer uint32
	ddeX, ddeY          float64
	ddeButtons          uint8
	ddeSeen             bool
	x11                 *x11WaylandPointer
	evdev               *evdevMouse
	evAnchor            image.Point
	evGain              float64
	lastX11Pointer      image.Point
	evdevLogged         bool
	// Wayland pointer sensor (wl_seat/wl_pointer) used for brief absolute
	// position calibrations. The compositor never exposes the pointer
	// global position to regular clients on Treeland, so this transient
	// full-screen layer surface is the only way to read it.
	seatID, pointerID uint32
	calibActive       bool
	calibHit          bool
	calibPoint        image.Point
	calibSurfaces     map[uint32]*wlOutput
	calibMovesAtStart uint64
	calibLastDone     time.Time
	// shortcuts and typing
	globals   []wlGlobal
	shortcuts globalShortcuts
	closed    bool
}

func openWaylandOverlay() (overlay, error) {
	c, err := dialWayland()
	if err != nil {
		return nil, fmt.Errorf("connect Wayland: %w", err)
	}
	w := &waylandOverlay{c: c, preferredScreen: -1}
	if err := w.init(); err != nil {
		c.close()
		return nil, err
	}
	return w, nil
}

func (o *waylandOverlay) init() error {
	c := o.c
	c.onError = func(obj uint32, code uint32, msg string) {
		logError("wayland: error object=%d code=%d: %s", obj, code, msg)
	}
	o.registry = c.newObj(func(op uint16, r *wireReader) {
		if op != 0 {
			return
		}
		name, _ := r.u32()
		iface, _ := r.str()
		ver, _ := r.u32()
		o.globals = append(o.globals, wlGlobal{name: name, iface: iface, version: int(ver)})
	})
	if err := c.send(1, 1, new(wireBuf).u32(o.registry).b); err != nil {
		return err
	}
	if err := c.sync(); err != nil {
		return err
	}
	var compVer, layerVer, shmVer int
	var outputs []wlGlobal
	var ddeSeat wlGlobal
	hasDDE := false
	for _, g := range o.globals {
		switch g.iface {
		case "wl_compositor":
			compVer = g.version
		case "wl_shm":
			shmVer = g.version
		case "zwlr_layer_shell_v1":
			layerVer = g.version
		case "wl_output":
			outputs = append(outputs, g)
		case "dde_seat":
			ddeSeat, hasDDE = g, true
		}
	}
	if compVer == 0 || shmVer == 0 {
		return fmt.Errorf("Wayland compositor is missing wl_compositor or wl_shm")
	}
	if layerVer == 0 {
		return fmt.Errorf("Wayland compositor does not support wlr-layer-shell; use the X11 session or X11 backend")
	}
	o.compositor = c.newObj(func(op uint16, r *wireReader) {})
	if err := c.send(o.registry, 0, new(wireBuf).u32(globalName(o.globals, "wl_compositor")).str("wl_compositor").u32(uint32(min(compVer, 4))).u32(o.compositor).b); err != nil {
		return err
	}
	o.shm = c.newObj(func(op uint16, r *wireReader) {})
	if err := c.send(o.registry, 0, new(wireBuf).u32(globalName(o.globals, "wl_shm")).str("wl_shm").u32(uint32(min(shmVer, 1))).u32(o.shm).b); err != nil {
		return err
	}
	o.layerShell = c.newObj(func(op uint16, r *wireReader) {})
	if err := c.send(o.registry, 0, new(wireBuf).u32(globalName(o.globals, "zwlr_layer_shell_v1")).str("zwlr_layer_shell_v1").u32(uint32(min(layerVer, 4))).u32(o.layerShell).b); err != nil {
		return err
	}
	for _, g := range outputs {
		out := &wlOutput{name: g.name, scale: 1}
		ver := int(g.version)
		if ver > 2 {
			ver = 2
		}
		if ver < 1 {
			ver = 1
		}
		out.objID = c.newObj(func(op uint16, r *wireReader) {})
		// The handler needs the output pointer, so replace it after allocation.
		func(out *wlOutput) {
			c.objs[out.objID] = func(op uint16, r *wireReader) {
				switch op {
				case 0: // geometry
					xv, _ := r.i32()
					yv, _ := r.i32()
					r.i32()
					r.i32()
					r.i32()
					r.str()
					r.str()
					tr, _ := r.i32()
					out.x, out.y, out.transform = int(xv), int(yv), int(tr)
				case 1: // mode
					flags, _ := r.u32()
					w, _ := r.i32()
					h, _ := r.i32()
					r.i32()
					if flags&1 != 0 {
						out.modeW, out.modeH, out.hasMode = int(w), int(h), true
					}
				case 2: // done
					out.done = true
				case 3: // scale
					s, _ := r.i32()
					if s > 0 {
						out.scale = int(s)
					}
				}
			}
		}(out)
		if err := c.send(o.registry, 0, new(wireBuf).u32(g.name).str("wl_output").u32(uint32(ver)).u32(out.objID).b); err != nil {
			return err
		}
		o.outputs = append(o.outputs, out)
	}
	if hasDDE {
		o.ddeSeat = c.newObj(func(op uint16, r *wireReader) {
			if op == 0 {
				o.ddePointer = 0
			}
		})
		if err := c.send(o.registry, 0, new(wireBuf).u32(ddeSeat.name).str("dde_seat").u32(1).u32(o.ddeSeat).b); err != nil {
			return err
		}
		ptr := c.newObj(func(op uint16, r *wireReader) { o.ddePointerEvent(op, r) })
		o.ddePointer = ptr
		if err := c.send(o.ddeSeat, 0, new(wireBuf).u32(ptr).b); err != nil {
			return err
		}
	}
	if err := c.sync(); err != nil {
		return err
	}
	for _, out := range o.outputs {
		if !out.hasMode {
			// Older outputs may not send a mode before sync; keep a safe
			// fallback so the overlay still works on a single screen.
			out.modeW, out.modeH = 1920, 1080
		}
		out.done = true
	}
	if len(o.outputs) == 0 {
		return fmt.Errorf("Wayland compositor reported no output")
	}
	sort.SliceStable(o.outputs, func(i, j int) bool {
		if o.outputs[i].x != o.outputs[j].x {
			return o.outputs[i].x < o.outputs[j].x
		}
		return o.outputs[i].y < o.outputs[j].y
	})
	o.mainWin = &wlWindow{o: o}
	o.markWin = &wlWindow{o: o}
	o.toyWin = &wlWindow{o: o}
	// Pointer source: DDE seat protocol when present; otherwise XWayland for
	// absolute position and typing, plus a relative /dev/input reader because
	// Treeland's XWayland pointer does not move over native Wayland surfaces.
	if !hasDDE {
		if p, err := newX11WaylandPointer(); err == nil {
			o.x11 = p
		} else if os.Getenv("DISPLAY") != "" {
			logError("wayland: XWayland pointer unavailable: %v", err)
		}
		o.evGain = 1
		o.evdev = startEvdevMouse(o.outputs[0].rect())
		if o.x11 == nil {
			logError("wayland: global pointer API unavailable; using a relative mouse and touchpad fallback starting at the screen centre")
		} else {
			logError("wayland: pointer uses XWayland with a relative mouse and touchpad fallback")
		}
		o.bindPointerSensor()
		screen := o.outputs[0].rect()
		anchor := image.Point{}
		calibrated := false
		if pos, ok := o.calibratePointer(1500 * time.Millisecond); ok {
			anchor, calibrated = pos, true
		}
		if o.x11 != nil {
			// Record the current (possibly stale) XWayland position so the
			// first tick does not overwrite the calibrated anchor; a later
			// XWayland change means the pointer is over an X11 window.
			if s, ok, err := o.x11.sample(); err == nil && ok {
				o.lastX11Pointer = s.Pointer
				if !calibrated && s.Pointer != (image.Point{}) {
					anchor = s.Pointer
				}
			}
		}
		if anchor == (image.Point{}) {
			anchor = screen.Min.Add(screen.Max).Div(2)
		}
		o.evdev.setPosition(anchor)
		o.evAnchor = anchor
		o.calibMovesAtStart = o.evdev.motionCount()
		o.calibLastDone = time.Now()
		if calibrated {
			logError("wayland: pointer position calibrated at startup")
		} else {
			logError("wayland: pointer calibration unavailable; using the best known position")
		}
	}
	o.shortcuts = chooseWaylandShortcuts()
	logError("wayland: prototype backend started with %d output(s); hiding the system pointer is not supported", len(o.outputs))
	return nil
}

type wlGlobal struct {
	name    uint32
	iface   string
	version int
}

// globals is stored on the overlay through init's registry callback. It is
// declared separately to keep the registry handler small.
func globalName(gs []wlGlobal, iface string) uint32 {
	for _, g := range gs {
		if g.iface == iface {
			return g.name
		}
	}
	return 0
}

func (o *waylandOverlay) ddePointerEvent(op uint16, r *wireReader) {
	switch op {
	case 0: // motion
		xv, ok1 := r.fixed()
		yv, ok2 := r.fixed()
		if ok1 && ok2 {
			o.ddeX, o.ddeY, o.ddeSeen = xv, yv, true
		}
	case 1: // button
		xv, _ := r.fixed()
		yv, _ := r.fixed()
		btn, _ := r.u32()
		state, _ := r.u32()
		o.ddeX, o.ddeY, o.ddeSeen = xv, yv, true
		var bit uint8
		switch btn {
		case 272:
			bit = cat.Primary
		case 273:
			bit = cat.Secondary
		case 274:
			bit = cat.Middle
		}
		if bit != 0 {
			if state == 1 {
				o.ddeButtons |= bit
			} else {
				o.ddeButtons &^= bit
			}
		}
	}
}

func (o *waylandOverlay) setPreferredScreen(index int) { o.preferredScreen = index }

func (o *waylandOverlay) outputForPoint(p image.Point) *wlOutput {
	var best *wlOutput
	bestArea := -1
	for _, out := range o.outputs {
		r := out.rect()
		if p.In(r) {
			return out
		}
		ir := r.Intersect(image.Rect(p.X-1, p.Y-1, p.X+1, p.Y+1))
		if a := ir.Dx() * ir.Dy(); a > bestArea {
			best, bestArea = out, a
		}
	}
	if best != nil {
		return best
	}
	if len(o.outputs) > 0 {
		return o.outputs[0]
	}
	return nil
}

func (o *waylandOverlay) screenForPoint(p image.Point) image.Rectangle {
	if out := o.outputForPoint(p); out != nil {
		return out.rect()
	}
	return image.Rectangle{}
}

func (o *waylandOverlay) sample() (cat.Sample, bool, error) {
	if o.closed {
		return cat.Sample{}, false, end
	}
	if err := o.c.dispatchPending(); err != nil {
		return cat.Sample{}, false, err
	}
	o.maybeRecalibrate()
	m := cat.Sample{Scale: 1}
	if o.preferredScreen >= 0 {
		if o.preferredScreen < len(o.outputs) {
			m.Start = o.outputs[o.preferredScreen].rect()
		} else if o.preferredScreen == 0 && len(o.outputs) > 0 {
			m.Start = o.outputs[0].rect()
		}
	}
	switch {
	case o.ddePointer != 0:
		// Ask for the current global pointer position.
		if err := o.c.send(o.ddePointer, 0, nil); err != nil {
			return cat.Sample{}, false, err
		}
		if err := o.c.dispatchPending(); err != nil {
			return cat.Sample{}, false, err
		}
		if o.ddeSeen {
			m.Pointer = image.Pt(int(o.ddeX), int(o.ddeY))
		} else {
			s := o.screenForPoint(image.Point{})
			if s.Empty() {
				s = o.outputs[0].rect()
			}
			m.Pointer = s.Min.Add(s.Max).Div(2)
		}
		m.Buttons = o.ddeButtons
		m.Screen = o.screenForPoint(m.Pointer)
	case o.x11 != nil:
		s, ok, err := o.x11.sample()
		if err != nil {
			logError("wayland: XWayland pointer lost: %v", err)
			o.x11 = nil
		}
		if o.x11 != nil && ok {
			m = s
			m.Scale = 1
			if o.evdev.active() {
				if !o.evdevLogged {
					o.evdevLogged = true
					logError("wayland: /dev/input pointer fallback active")
				}
				screen := m.Screen
				if screen.Empty() && len(o.outputs) > 0 {
					screen = o.outputs[0].rect()
				}
				if s.Pointer != o.lastX11Pointer {
					// XWayland moved (pointer over an X11 window): resync.
					o.lastX11Pointer = s.Pointer
					o.evdev.setPosition(s.Pointer)
					o.evAnchor = s.Pointer
					m.Pointer = s.Pointer
				} else {
					// Over native Wayland surfaces XWayland is frozen; follow
					// the relative device motion from the last anchor.
					m.Pointer, m.Buttons = o.evdev.snapshot(screen)
				}
				if sc := o.screenForPoint(m.Pointer); !sc.Empty() {
					m.Screen = sc
				}
			}
		} else if o.evdev != nil {
			m.Pointer, m.Buttons = o.evdev.snapshot(o.outputs[0].rect())
			m.Screen = o.outputs[0].rect()
		}
	case o.evdev != nil:
		screen := o.outputs[0].rect()
		if o.evdev.active() && !o.evdevLogged {
			o.evdevLogged = true
			logError("wayland: /dev/input pointer fallback active")
		}
		m.Pointer, m.Buttons = o.evdev.snapshot(screen)
		if sc := o.screenForPoint(m.Pointer); !sc.Empty() {
			m.Screen = sc
		}
	default:
		screen := o.outputs[0].rect()
		m.Pointer = screen.Min.Add(screen.Max).Div(2)
		m.Screen = screen
	}
	if m.Screen.Empty() && len(o.outputs) > 0 {
		m.Screen = o.outputs[0].rect()
	}
	return m, true, nil
}

func (o *waylandOverlay) typing() bool {
	if o.x11 != nil {
		return o.x11.typing()
	}
	return false
}

func (o *waylandOverlay) setShortcut(text string) {
	if o.shortcuts != nil {
		o.shortcuts.set(text)
	}
}

func (o *waylandOverlay) takeShortcut() bool {
	if o.shortcuts != nil {
		return o.shortcuts.take()
	}
	return false
}

func (o *waylandOverlay) ensureWindowSurface(win *wlWindow, out *wlOutput) error {
	if win.surface != 0 && win.output == out {
		return nil
	}
	o.destroyWindowSurface(win)
	c := o.c
	surf := c.newObj(func(op uint16, r *wireReader) {})
	if err := c.send(o.compositor, 0, new(wireBuf).u32(surf).b); err != nil {
		return err
	}
	win.surface, win.output = surf, out
	var layer uint32
	layer = c.newObj(func(op uint16, r *wireReader) {
		switch op {
		case 0:
			serial, _ := r.u32()
			win.configured = true
			_ = c.send(layer, 6, new(wireBuf).u32(serial).b)
		case 1:
			_ = c.send(layer, 7, nil)
		}
	})
	win.layer = layer
	body := new(wireBuf).u32(layer).u32(surf).u32(out.objID).u32(3).str("animals-cursor")
	if err := c.send(o.layerShell, 0, body.b); err != nil {
		return err
	}
	// Size 1x1 until the first image arrives. Anchor top-left (1|4).
	_ = c.send(layer, 0, new(wireBuf).u32(1).u32(1).b)
	_ = c.send(layer, 1, new(wireBuf).u32(1|4).b)
	_ = c.send(layer, 2, new(wireBuf).i32(-1).b)
	_ = c.send(layer, 3, new(wireBuf).i32(0).i32(0).i32(0).i32(0).b)
	_ = c.send(layer, 4, new(wireBuf).u32(0).b)
	reg := c.newObj(nil)
	if err := c.send(o.compositor, 1, new(wireBuf).u32(reg).b); err != nil {
		return err
	}
	// An empty input region makes the surface click-through.
	_ = c.send(surf, 5, new(wireBuf).u32(reg).b)
	_ = c.send(reg, 0, nil)
	if err := c.send(surf, 6, nil); err != nil {
		return err
	}
	if err := c.waitUntil(func() bool { return win.configured }, 2*time.Second); err != nil {
		// Some minimal compositors do not send a configure for a null buffer;
		// continue and let the first buffer commit complete the handshake.
		logError("wayland: initial configure warning: %v", err)
	}
	win.layerW, win.layerH = 1, 1
	win.margins = image.Point{}
	return nil
}

// margins stores the last margin values sent to the compositor.
// It is embedded through the extra field below to keep window updates simple.

// bufferAlign rounds overlay surfaces to a small grid of desktop pixels. A
// cropped animation frame changes size by a few pixels from phase to phase;
// rounding keeps the same Wayland surface and shared-memory buffer across the
// whole cycle. The extra border is transparent, so pixels look the same.
const bufferAlign = 16

func alignUp(n int) int {
	return (n + bufferAlign - 1) / bufferAlign * bufferAlign
}

func (o *waylandOverlay) updateWindow(win *wlWindow, img *image.RGBA, top image.Point) error {
	if o.closed {
		return nil
	}
	if err := o.c.dispatchPending(); err != nil {
		return err
	}
	if img == nil || img.Rect.Empty() || len(o.outputs) == 0 {
		o.hideWindow(win)
		return nil
	}
	desired := img.Rect.Add(top)
	out := o.targetOutput(o.outputs, desired)
	if out == nil {
		o.hideWindow(win)
		return nil
	}
	outRect := out.rect()
	visible := desired.Intersect(outRect)
	if visible.Empty() {
		o.hideWindow(win)
		return nil
	}
	if err := o.ensureWindowSurface(win, out); err != nil {
		return err
	}
	// Round the surface outward inside the output. The image keeps its exact
	// screen position; transparent padding stays around it.
	originX := outRect.Min.X + (visible.Min.X-outRect.Min.X)/bufferAlign*bufferAlign
	originY := outRect.Min.Y + (visible.Min.Y-outRect.Min.Y)/bufferAlign*bufferAlign
	w := min(outRect.Max.X-originX, alignUp(visible.Max.X-originX))
	h := min(outRect.Max.Y-originY, alignUp(visible.Max.Y-originY))
	buf, err := o.bufferFor(win, w, h)
	if err != nil {
		return err
	}
	clear(buf.mem)
	// Copy the visible part, converted from straight RGBA bytes to Wayland
	// ARGB8888 (little-endian BGRA, premultiplied alpha).
	ox, oy := visible.Min.X-originX, visible.Min.Y-originY
	sx, sy := visible.Min.X-top.X, visible.Min.Y-top.Y
	row := visible.Dx() * 4
	for y := 0; y < visible.Dy(); y++ {
		src := img.Pix[(sy+y)*img.Stride+sx*4:]
		dst := buf.mem[(oy+y)*buf.stride+ox*4:]
		bgra(dst[:row], src[:row])
	}
	buf.busy = true
	left := originX - outRect.Min.X
	topMargin := originY - outRect.Min.Y
	if win.layerW != w || win.layerH != h {
		_ = o.c.send(win.layer, 0, new(wireBuf).u32(uint32(w)).u32(uint32(h)).b)
		win.layerW, win.layerH = w, h
	}
	if win.margins != image.Pt(left, topMargin) {
		_ = o.c.send(win.layer, 3, new(wireBuf).i32(int32(topMargin)).i32(0).i32(0).i32(int32(left)).b)
		win.margins = image.Pt(left, topMargin)
	}
	_ = o.c.send(win.surface, 1, new(wireBuf).u32(buf.id).i32(0).i32(0).b)
	_ = o.c.send(win.surface, 2, new(wireBuf).i32(0).i32(0).i32(int32(w)).i32(int32(h)).b)
	if err := o.c.send(win.surface, 6, nil); err != nil {
		return err
	}
	win.mapped = true
	win.width, win.height = w, h
	// Keep a small pool so slightly different rounded sizes can alternate
	// without creating new shared-memory buffers.
	for len(win.buffers) > 4 {
		var victim *wlBuffer
		for _, b := range win.buffers {
			if b != buf && !b.busy && !b.dead {
				victim = b
				break
			}
		}
		if victim == nil {
			break
		}
		o.destroyBuffer(win, victim)
	}
	return nil
}

func (o *waylandOverlay) targetOutput(outputs []*wlOutput, desired image.Rectangle) *wlOutput {
	var best *wlOutput
	bestArea := 0
	for _, out := range outputs {
		ir := out.rect().Intersect(desired)
		if a := ir.Dx() * ir.Dy(); a > bestArea {
			best, bestArea = out, a
		}
	}
	return best
}

func (o *waylandOverlay) bufferFor(win *wlWindow, w, h int) (*wlBuffer, error) {
	for _, b := range win.buffers {
		if !b.busy && !b.dead && b.width == w && b.height == h {
			return b, nil
		}
	}
	size := w * h * 4
	fd, err := unix.MemfdCreate("animals-cursor", unix.MFD_CLOEXEC|unix.MFD_ALLOW_SEALING)
	if err != nil {
		return nil, err
	}
	defer unix.Close(fd)
	if err = unix.Ftruncate(fd, int64(size)); err != nil {
		return nil, err
	}
	mem, err := unix.Mmap(fd, 0, size, unix.PROT_READ|unix.PROT_WRITE, unix.MAP_SHARED)
	if err != nil {
		return nil, err
	}
	c := o.c
	b := &wlBuffer{width: w, height: h, stride: w * 4, mem: mem}
	pool := c.newObj(nil)
	b.id = c.newObj(func(op uint16, r *wireReader) {
		if op == 0 { // release
			b.busy = false
			if b.dead {
				o.destroyBuffer(win, b)
			}
		}
	})
	if err := c.send(o.shm, 0, new(wireBuf).u32(pool).i32(int32(size)).b, fd); err != nil {
		delete(c.objs, pool)
		delete(c.objs, b.id)
		unix.Munmap(mem)
		return nil, err
	}
	body := new(wireBuf).u32(b.id).i32(0).i32(int32(w)).i32(int32(h)).i32(int32(w * 4)).u32(0)
	if err := c.send(pool, 0, body.b); err != nil {
		delete(c.objs, pool)
		delete(c.objs, b.id)
		unix.Munmap(mem)
		return nil, err
	}
	_ = c.send(pool, 1, nil)
	delete(c.objs, pool)
	win.buffers = append(win.buffers, b)
	return b, nil
}

func (o *waylandOverlay) destroyBuffer(win *wlWindow, b *wlBuffer) {
	if b == nil || b.destroyed {
		return
	}
	if b.busy {
		b.dead = true
		return
	}
	b.destroyed = true
	if b.id != 0 {
		_ = o.c.send(b.id, 0, nil)
		delete(o.c.objs, b.id)
	}
	if b.mem != nil {
		_ = unix.Munmap(b.mem)
		b.mem = nil
	}
	for i, x := range win.buffers {
		if x == b {
			win.buffers = append(win.buffers[:i], win.buffers[i+1:]...)
			break
		}
	}
}

func (o *waylandOverlay) hideWindow(win *wlWindow) {
	if win != nil && win.surface != 0 && win.mapped {
		_ = o.c.send(win.surface, 1, new(wireBuf).u32(0).i32(0).i32(0).b)
		_ = o.c.send(win.surface, 6, nil)
		win.mapped = false
	}
}

func (o *waylandOverlay) destroyWindowSurface(win *wlWindow) {
	if win == nil {
		return
	}
	o.hideWindow(win)
	for _, b := range append([]*wlBuffer(nil), win.buffers...) {
		o.destroyBuffer(win, b)
	}
	if win.layer != 0 {
		_ = o.c.send(win.layer, 7, nil)
		delete(o.c.objs, win.layer)
	}
	if win.surface != 0 {
		_ = o.c.send(win.surface, 0, nil)
		delete(o.c.objs, win.surface)
	}
	win.surface, win.layer = 0, 0
	win.output = nil
	win.configured = false
	win.mapped = false
	win.layerW, win.layerH = 0, 0
}

func (o *waylandOverlay) paint(img *image.RGBA, top image.Point, redraw bool) error {
	return o.updateWindow(o.mainWin, img, top)
}

func (o *waylandOverlay) hide() {
	o.hideWindow(o.mainWin)
}

func (o *waylandOverlay) showMarker(img *image.RGBA, top image.Point) {
	if err := o.updateWindow(o.markWin, img, top); err != nil {
		logError("wayland marker: %v", err)
	}
}

func (o *waylandOverlay) hideMarker() { o.hideWindow(o.markWin) }

func (o *waylandOverlay) showToy(img *image.RGBA, top image.Point) {
	if err := o.updateWindow(o.toyWin, img, top); err != nil {
		logError("wayland toy: %v", err)
	}
}

func (o *waylandOverlay) hideToy() { o.hideWindow(o.toyWin) }

func (o *waylandOverlay) close() {
	if o.closed {
		return
	}
	o.closed = true
	for _, win := range []*wlWindow{o.mainWin, o.markWin, o.toyWin} {
		o.destroyWindowSurface(win)
	}
	if o.shortcuts != nil {
		o.shortcuts.close()
	}
	if o.x11 != nil {
		o.x11.close()
	}
	if o.evdev != nil {
		o.evdev.close()
	}
	if o.layerShell != 0 {
		_ = o.c.send(o.layerShell, 1, nil)
	}
	o.c.close()
}

// --- Pointer position calibration -------------------------------------------
//
// Treeland does not advertise a global pointer API (the dde_seat protocol is
// absent) and its XWayland pointer is frozen over native Wayland surfaces.
// The compositor does, however, report exact surface-local coordinates when
// the pointer enters a surface of ours. A full-screen transparent layer
// surface, mapped for a few milliseconds, therefore returns the absolute
// pointer position. It is used at startup and after each movement stops, so
// the relative /dev/input fallback only has to cover short distances.

type calibSurface struct {
	out         *wlOutput
	surf, layer uint32
	buf         uint32
	mem         []byte
	configured  bool
}

func (o *waylandOverlay) bindPointerSensor() {
	seatName := globalName(o.globals, "wl_seat")
	if seatName == 0 {
		return
	}
	ver := 5
	for _, g := range o.globals {
		if g.iface == "wl_seat" && g.version < ver {
			ver = g.version
		}
	}
	seat := o.c.newObj(nil)
	ptr := o.c.newObj(o.pointerEvent)
	if err := o.c.send(o.registry, 0, new(wireBuf).u32(seatName).str("wl_seat").u32(uint32(ver)).u32(seat).b); err != nil {
		delete(o.c.objs, seat)
		delete(o.c.objs, ptr)
		return
	}
	if err := o.c.send(seat, 0, new(wireBuf).u32(ptr).b); err != nil {
		delete(o.c.objs, seat)
		delete(o.c.objs, ptr)
		return
	}
	o.seatID, o.pointerID = seat, ptr
}

func (o *waylandOverlay) pointerEvent(op uint16, r *wireReader) {
	logError("dbg pointer op=%d", op)
	if op != 0 { // only wl_pointer.enter is needed
		return
	}
	r.u32() // serial
	surf, _ := r.u32()
	xv, ok1 := r.fixed()
	yv, ok2 := r.fixed()
	logError("dbg pointer enter surf=%d x=%v y=%v active=%v hit=%v", surf, xv, yv, o.calibActive, o.calibHit)
	if !o.calibActive || !ok1 || !ok2 || o.calibHit {
		return
	}
	out, ok := o.calibSurfaces[surf]
	if !ok || out == nil {
		return
	}
	rect := out.rect()
	o.calibHit = true
	o.calibPoint = image.Pt(rect.Min.X+int(math.Round(xv)), rect.Min.Y+int(math.Round(yv)))
}

func (o *waylandOverlay) calibratePointer(timeout time.Duration) (image.Point, bool) {
	logError("dbg calib start ptr=%d active=%v closed=%v outs=%d", o.pointerID, o.calibActive, o.closed, len(o.outputs))
	_ = timeout
	if o.pointerID == 0 || o.calibActive || o.closed || len(o.outputs) == 0 {
		return image.Point{}, false
	}
	c := o.c
	var list []*calibSurface
	o.calibSurfaces = map[uint32]*wlOutput{}
	defer func() {
		for _, cs := range list {
			_ = c.send(cs.surf, 1, new(wireBuf).u32(0).i32(0).i32(0).b)
			_ = c.send(cs.surf, 6, nil)
			if cs.buf != 0 {
				_ = c.send(cs.buf, 0, nil)
				delete(c.objs, cs.buf)
			}
			_ = c.send(cs.layer, 7, nil)
			_ = c.send(cs.surf, 0, nil)
			delete(c.objs, cs.layer)
			delete(c.objs, cs.surf)
			if cs.mem != nil {
				_ = unix.Munmap(cs.mem)
			}
		}
		o.calibActive = false
		o.calibSurfaces = nil
	}()
	for _, out := range o.outputs {
		rect := out.rect()
		w, h := rect.Dx(), rect.Dy()
		if w <= 0 || h <= 0 {
			continue
		}
		cs := &calibSurface{out: out}
		surf := c.newObj(nil)
		cs.surf = surf
		var layer uint32
		layer = c.newObj(func(op uint16, r *wireReader) {
			switch op {
			case 0:
				serial, _ := r.u32()
				cs.configured = true
				_ = c.send(layer, 6, new(wireBuf).u32(serial).b)
			case 1:
				_ = c.send(layer, 7, nil)
			}
		})
		cs.layer = layer
		list = append(list, cs)
		o.calibSurfaces[surf] = out
		if err := c.send(o.compositor, 0, new(wireBuf).u32(surf).b); err != nil {
			return image.Point{}, false
		}
		body := new(wireBuf).u32(layer).u32(surf).u32(out.objID).u32(2).str("animals-cursor-calib")
		if err := c.send(o.layerShell, 0, body.b); err != nil {
			return image.Point{}, false
		}
		_ = c.send(layer, 0, new(wireBuf).u32(uint32(w)).u32(uint32(h)).b)
		_ = c.send(layer, 1, new(wireBuf).u32(1|4).b)
		_ = c.send(layer, 3, new(wireBuf).i32(0).i32(0).i32(0).i32(0).b)
		_ = c.send(layer, 4, new(wireBuf).u32(0).b)
		_ = c.send(layer, 2, new(wireBuf).i32(0).b)
		if err := c.send(surf, 6, nil); err != nil {
			return image.Point{}, false
		}
		if err := c.waitUntil(func() bool { return cs.configured }, time.Second); err != nil {
			logError("dbg calib configure failed: %v", err)
			return image.Point{}, false
		}
	}
	logError("dbg calib configured %d surfaces", len(list))
	if len(list) == 0 {
		return image.Point{}, false
	}
	for _, cs := range list {
		rect := cs.out.rect()
		w, h := rect.Dx(), rect.Dy()
		size := w * h * 4
		fd, err := unix.MemfdCreate("animals-cursor-calib", unix.MFD_CLOEXEC)
		if err != nil {
			return image.Point{}, false
		}
		if err := unix.Ftruncate(fd, int64(size)); err != nil {
			unix.Close(fd)
			return image.Point{}, false
		}
		mem, err := unix.Mmap(fd, 0, size, unix.PROT_READ|unix.PROT_WRITE, unix.MAP_SHARED)
		if err != nil {
			unix.Close(fd)
			return image.Point{}, false
		}
		cs.mem = mem
		pool := c.newObj(nil)
		buf := c.newObj(nil)
		if err := c.send(o.shm, 0, new(wireBuf).u32(pool).i32(int32(size)).b, fd); err != nil {
			unix.Close(fd)
			delete(c.objs, pool)
			return image.Point{}, false
		}
		unix.Close(fd)
		body := new(wireBuf).u32(buf).i32(0).i32(int32(w)).i32(int32(h)).i32(int32(w * 4)).u32(0)
		if err := c.send(pool, 0, body.b); err != nil {
			delete(c.objs, pool)
			return image.Point{}, false
		}
		_ = c.send(pool, 1, nil)
		delete(c.objs, pool)
		cs.buf = buf
		_ = c.send(cs.surf, 1, new(wireBuf).u32(buf).i32(0).i32(0).b)
		_ = c.send(cs.surf, 2, new(wireBuf).i32(0).i32(0).i32(int32(w)).i32(int32(h)).b)
		if err := c.send(cs.surf, 6, nil); err != nil {
			return image.Point{}, false
		}
	}
	o.calibActive = true
	o.calibHit = false
	deadline := time.Now().Add(timeout)
	for !o.calibHit && time.Now().Before(deadline) {
		if err := c.dispatchPending(); err != nil {
			logError("dbg calib dispatch failed: %v", err)
			return image.Point{}, false
		}
		if !o.calibHit {
			time.Sleep(2 * time.Millisecond)
		}
	}
	logError("dbg calib done hit=%v point=%v", o.calibHit, o.calibPoint)
	return o.calibPoint, o.calibHit
}

// maybeRecalibrate corrects the relative pointer drift once the pointer has
// stopped moving. The transparent sensor steals pointer focus for only a few
// milliseconds; while a drag or menu grab is active it receives nothing and
// is simply skipped.
func (o *waylandOverlay) maybeRecalibrate() {
	if o.pointerID == 0 || o.evdev == nil || o.calibActive || o.closed {
		return
	}
	moves := o.evdev.motionCount()
	if moves <= o.calibMovesAtStart {
		return
	}
	// Tiny pointer adjustments do not create enough drift to justify the
	// brief calibration surface, so they keep normal pointer focus.
	if o.evdev.path() < 32 {
		return
	}
	quiet, buttons := o.evdev.quietFor()
	if buttons != 0 || quiet < 300*time.Millisecond || time.Since(o.calibLastDone) < 700*time.Millisecond {
		return
	}
	o.calibMovesAtStart = moves
	o.calibLastDone = time.Now()
	pos, ok := o.calibratePointer(90 * time.Millisecond)
	if !ok {
		return
	}
	// Adapt the speed gain from the error measured against the real pointer.
	// This brings mouse and touchpad closer to the compositor's own curve.
	netX, netY, travel := o.evdev.displacement()
	dx := float64(pos.X - o.evAnchor.X)
	dy := float64(pos.Y - o.evAnchor.Y)
	trueLen, netLen := math.Hypot(dx, dy), math.Hypot(netX, netY)
	if travel >= 60 && trueLen >= 30 && netLen >= 30 {
		if cos := (dx*netX + dy*netY) / (trueLen * netLen); cos > 0.6 {
			gain := max(0.5, min(2.0, o.evGain*(0.5+0.5*trueLen/netLen)))
			if math.Abs(gain-o.evGain) > 0.01 {
				o.evGain = gain
				o.evdev.setGain(gain)
			}
		}
	}
	o.evdev.setPosition(pos)
	o.evAnchor = pos
	o.calibMovesAtStart = o.evdev.motionCount()
}

// --- XWayland pointer source ------------------------------------------------

type x11WaylandPointer struct {
	conn        *xgb.Conn
	root        x.Window
	xinerama    bool
	screens     []image.Rectangle
	fallback    image.Rectangle
	scale       float64
	lastQuery   time.Time
	ssInit      bool
	ssOK        bool
	haveIdle    bool
	lastIdle    uint32
	lastIdleAt  time.Time
	lastPtr     image.Point
	lastBtn     uint8
	typingUntil time.Time
}

// newX11Conn opens the X11 display. xgb's standard dialer is tried first.
// On Treeland, XWayland listens on an abstract Unix socket and its filesystem
// socket belongs to the display-manager user, so a normal connect gets
// EACCES. In that case, dial the abstract socket and use the XAUTHORITY
// cookie, like libX11 and xdotool do.
func newX11Conn() (*xgb.Conn, error) {
	conn, err := xgb.NewConn()
	if err == nil {
		return conn, nil
	}
	display := os.Getenv("DISPLAY")
	host, num, ok := localDisplayNumber(display)
	if !ok || host != "" {
		return nil, err
	}
	nc, derr := net.Dial("unix", "@/tmp/.X11-unix/X"+num)
	if derr != nil {
		return nil, err
	}
	cookie, cok := xauthCookie(num)
	if !cok {
		nc.Close()
		return nil, err
	}
	c, cerr := xgb.NewConnNetWithCookieHex(nc, cookie)
	if cerr != nil {
		nc.Close()
		return nil, fmt.Errorf("%w (abstract socket: %v)", err, cerr)
	}
	return c, nil
}

// localDisplayNumber parses DISPLAY into its host and display number.
// It accepts ":1", ":1.0", "unix:1" and "host:1.0".
func localDisplayNumber(display string) (host, num string, ok bool) {
	i := strings.LastIndex(display, ":")
	if i < 0 {
		return "", "", false
	}
	host = display[:i]
	if host == "unix" {
		host = ""
	}
	rest := display[i+1:]
	if dot := strings.IndexByte(rest, '.'); dot >= 0 {
		rest = rest[:dot]
	}
	if rest == "" {
		return "", "", false
	}
	for _, r := range rest {
		if r < '0' || r > '9' {
			return "", "", false
		}
	}
	return host, rest, true
}

// xauthCookie reads the MIT-MAGIC-COOKIE-1 for a local display number from
// XAUTHORITY or ~/.Xauthority.
func xauthCookie(num string) (string, bool) {
	path := os.Getenv("XAUTHORITY")
	if path == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", false
		}
		path = filepath.Join(home, ".Xauthority")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	hostname, _ := os.Hostname()
	best, bestRank := "", 0
	read16 := func(p int) (int, bool) {
		if p+2 > len(data) {
			return 0, false
		}
		return int(binary.BigEndian.Uint16(data[p:])), true
	}
	for p := 0; p < len(data); {
		family, ok := read16(p)
		if !ok {
			break
		}
		p += 2
		next := func() ([]byte, bool) {
			n, ok := read16(p)
			if !ok || p+2+n > len(data) {
				return nil, false
			}
			b := data[p+2 : p+2+n]
			p += 2 + n
			return b, true
		}
		addr, ok := next()
		if !ok {
			break
		}
		disp, ok := next()
		if !ok {
			break
		}
		name, ok := next()
		if !ok {
			break
		}
		value, ok := next()
		if !ok {
			break
		}
		if string(name) != "MIT-MAGIC-COOKIE-1" || len(value) != 16 || string(disp) != num {
			continue
		}
		rank := 1
		if family == 65535 { // FamilyWild
			rank = 2
		} else if family == 256 && string(addr) == hostname { // FamilyLocal
			rank = 3
		}
		if rank > bestRank {
			best, bestRank = hex.EncodeToString(value), rank
		}
	}
	return best, bestRank > 0
}

func newX11WaylandPointer() (*x11WaylandPointer, error) {
	if os.Getenv("DISPLAY") == "" {
		return nil, fmt.Errorf("DISPLAY is not set")
	}
	conn, err := newX11Conn()
	if err != nil {
		return nil, err
	}
	p := &x11WaylandPointer{conn: conn, scale: 1}
	setup := x.Setup(conn)
	screen := setup.DefaultScreen(conn)
	p.root = screen.Root
	p.fallback = image.Rect(0, 0, int(screen.WidthInPixels), int(screen.HeightInPixels))
	p.xinerama = xinerama.Init(conn) == nil
	if s, err := strconv.ParseFloat(os.Getenv("GDK_SCALE"), 64); err == nil && s >= 1 && s <= 4 {
		p.scale = s
	}
	p.refresh()
	return p, nil
}

func (p *x11WaylandPointer) refresh() {
	p.lastQuery = time.Now()
	p.screens = nil
	if p.xinerama {
		if info, err := xinerama.QueryScreens(p.conn).Reply(); err == nil {
			for _, s := range info.ScreenInfo {
				p.screens = append(p.screens, image.Rect(int(s.XOrg), int(s.YOrg), int(s.XOrg)+int(s.Width), int(s.YOrg)+int(s.Height)))
			}
		}
	}
	if g, err := x.GetGeometry(p.conn, x.Drawable(p.root)).Reply(); err == nil {
		p.fallback = image.Rect(0, 0, int(g.Width), int(g.Height))
	}
}

func (p *x11WaylandPointer) sample() (cat.Sample, bool, error) {
	if time.Since(p.lastQuery) > 2*time.Second {
		p.refresh()
	}
	ptr, err := x.QueryPointer(p.conn, p.root).Reply()
	if err != nil {
		return cat.Sample{}, false, err
	}
	m := cat.Sample{Pointer: image.Pt(int(ptr.RootX), int(ptr.RootY)), Screen: p.fallback, Scale: p.scale}
	for _, r := range p.screens {
		if m.Pointer.In(r) {
			m.Screen = r
			break
		}
	}
	if ptr.Mask&x.ButtonMask1 != 0 {
		m.Buttons |= cat.Primary
	}
	if ptr.Mask&x.ButtonMask3 != 0 {
		m.Buttons |= cat.Secondary
	}
	if ptr.Mask&x.ButtonMask2 != 0 {
		m.Buttons |= cat.Middle
	}
	p.updateTyping(m.Pointer, m.Buttons)
	return m, ptr.SameScreen, nil
}

func (p *x11WaylandPointer) updateTyping(pointer image.Point, buttons uint8) {
	now := time.Now()
	if !p.ssInit {
		p.ssInit = true
		p.ssOK = screensaver.Init(p.conn) == nil
		if !p.ssOK {
			logError("typing: X screensaver extension unavailable; hide while typing is off")
		}
	}
	if p.ssOK && now.Sub(p.lastIdleAt) >= 60*time.Millisecond {
		p.lastIdleAt = now
		if info, err := screensaver.QueryInfo(p.conn, x.Drawable(p.root)).Reply(); err == nil && info != nil {
			idle := info.MsSinceUserInput
			if p.haveIdle && p.lastIdle > idle+150 && pointer == p.lastPtr && buttons == p.lastBtn {
				p.typingUntil = now.Add(1200 * time.Millisecond)
			}
			p.lastIdle, p.haveIdle = idle, true
		}
	}
	p.lastPtr, p.lastBtn = pointer, buttons
}

func (p *x11WaylandPointer) typing() bool { return time.Now().Before(p.typingUntil) }
func (p *x11WaylandPointer) close()       { p.conn.Close() }

// --- Relative mouse and touchpad fallback ----------------------------------

const (
	evAbsMTPosX  = 0x35
	touchPxPerMM = 12.0
)

type evdevMouse struct {
	mu       sync.Mutex
	x, y     float64
	bounds   image.Rectangle
	buttons  uint8
	fd       []int
	devices  int
	closed   bool
	moves    uint64
	lastMove time.Time
	gain     float64
	travel   float64
	netX     float64
	netY     float64
}

type evTouchSlot struct {
	x, y   int32
	active bool
}

type evdevDevice struct {
	path     string
	fd       int
	touchpad bool
	curSlot  int
	slots    [maxSlots]evTouchSlot
	prevCnt  int
	prevX    float64
	prevY    float64
	scaleX   float64
	scaleY   float64
	pendX    float64
	pendY    float64
	lastTime time.Time
	speed    float64
}

func startEvdevMouse(screen image.Rectangle) *evdevMouse {
	m := &evdevMouse{x: float64(screen.Min.X+screen.Max.X) / 2, y: float64(screen.Min.Y+screen.Max.Y) / 2, bounds: screen, gain: 1}
	go m.loop(screen)
	return m
}

func (m *evdevMouse) active() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.devices > 0
}

func (m *evdevMouse) setPosition(p image.Point) {
	m.mu.Lock()
	m.x, m.y = float64(p.X), float64(p.Y)
	m.travel, m.netX, m.netY = 0, 0, 0
	m.clampLocked()
	m.mu.Unlock()
}

func (m *evdevMouse) setGain(g float64) {
	m.mu.Lock()
	m.gain = max(0.5, min(g, 2.0))
	m.mu.Unlock()
}

func (m *evdevMouse) path() float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.travel
}

func (m *evdevMouse) displacement() (netX, netY, travel float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.netX, m.netY, m.travel
}

func (m *evdevMouse) clampLocked() {
	if m.bounds.Empty() {
		return
	}
	m.x = math.Max(float64(m.bounds.Min.X), math.Min(m.x, float64(m.bounds.Max.X-1)))
	m.y = math.Max(float64(m.bounds.Min.Y), math.Min(m.y, float64(m.bounds.Max.Y-1)))
}

func (m *evdevMouse) motionCount() uint64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.moves
}

func (m *evdevMouse) quietFor() (time.Duration, uint8) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.lastMove.IsZero() {
		return time.Hour, m.buttons
	}
	return time.Since(m.lastMove), m.buttons
}

func (m *evdevMouse) snapshot(screen image.Rectangle) (image.Point, uint8) {
	m.mu.Lock()
	defer m.mu.Unlock()
	x := max(screen.Min.X, min(int(math.Round(m.x)), screen.Max.X-1))
	y := max(screen.Min.Y, min(int(math.Round(m.y)), screen.Max.Y-1))
	return image.Pt(x, y), m.buttons
}

func (m *evdevMouse) close() {
	m.mu.Lock()
	m.closed = true
	for _, fd := range m.fd {
		_ = unix.Close(fd)
	}
	m.fd = nil
	m.devices = 0
	m.mu.Unlock()
}

func evAbsInfo(fd int, code int) (minV, maxV, res int32) {
	var info [6]int32
	// EVIOCGABS(code) = _IOR('E', 0x40 + code, struct input_absinfo)
	req := uintptr(2<<30 | (int(unsafe.Sizeof(info)) << 16) | (0x45 << 8) | (0x40 + code))
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), req, uintptr(unsafe.Pointer(&info[0])))
	if errno != 0 {
		return 0, 0, 0
	}
	return info[1], info[2], info[5]
}

func openEvdevDevice(path string, screen image.Rectangle) *evdevDevice {
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil
	}
	rel := make([]byte, 2)
	abs := make([]byte, 8)
	key := make([]byte, 64)
	isMouse := ioctlBits(fd, evRel, rel) && hasBit(rel, 0) && hasBit(rel, 1) &&
		ioctlBits(fd, 1, key) && hasBit(key, 272) // EV_KEY BTN_LEFT
	isTouch := !isMouse && ioctlBits(fd, evAbs, abs) &&
		hasBit(abs, evAbsMTPosX) && hasBit(abs, absMTPositionY) && hasBit(abs, absMTTouchingID)
	if !isMouse && !isTouch {
		_ = unix.Close(fd)
		return nil
	}
	d := &evdevDevice{path: path, fd: fd, touchpad: isTouch}
	if isTouch {
		xmin, xmax, xres := evAbsInfo(fd, evAbsMTPosX)
		ymin, ymax, yres := evAbsInfo(fd, absMTPositionY)
		d.scaleX, d.scaleY = 0.12, 0.12
		w, h := screen.Dx(), screen.Dy()
		switch {
		case w > 0 && xmax > xmin:
			// A full finger swipe across the pad crosses most of the screen.
			d.scaleX = 0.8 * float64(w) / float64(xmax-xmin)
		case xres > 0:
			d.scaleX = touchPxPerMM / float64(xres)
		}
		switch {
		case h > 0 && ymax > ymin:
			d.scaleY = 0.8 * float64(h) / float64(ymax-ymin)
		case yres > 0:
			d.scaleY = touchPxPerMM / float64(yres)
		}
	}
	return d
}

// applyMotion maps raw device motion to pointer pixels. The compositor
// applies libinput pointer acceleration to the real cursor; without a close
// approximation the relative fallback lags behind or runs away from the
// cursor. The speed curve below was fitted to Treeland's adaptive profile.
func (m *evdevMouse) applyMotion(d *evdevDevice, dx, dy float64, now time.Time) {
	dist := math.Hypot(dx, dy)
	if dist == 0 {
		return
	}
	dt := now.Sub(d.lastTime).Seconds()
	d.lastTime = now
	if dt <= 0 {
		dt = 0.004
	}
	if dt > 0.25 {
		d.speed = 0
	} else {
		inst := dist / dt
		if inst > 12000 {
			inst = 12000
		}
		a := 1 - math.Exp(-dt/0.07)
		d.speed += a * (inst - d.speed)
	}
	factor := 1 + math.Max(0, math.Min(d.speed, 1700)-80)/950
	if factor > 2.7 {
		factor = 2.7
	}
	dx *= factor * m.gain
	dy *= factor * m.gain
	m.x += dx
	m.y += dy
	m.travel += math.Hypot(dx, dy)
	m.netX += dx
	m.netY += dy
	m.clampLocked()
	m.moves++
	m.lastMove = now
}

func (m *evdevMouse) applyEvent(d *evdevDevice, ev inputEvent, now time.Time) {
	switch {
	case !d.touchpad && ev.Type == evRel && ev.Code == 0: // REL_X
		d.pendX += float64(ev.Value)
	case !d.touchpad && ev.Type == evRel && ev.Code == 1: // REL_Y
		d.pendY += float64(ev.Value)
	case ev.Type == evAbs:
		if !d.touchpad {
			return
		}
		switch ev.Code {
		case absMTSlot:
			if ev.Value >= 0 && ev.Value < maxSlots {
				d.curSlot = int(ev.Value)
			}
		case absMTTouchingID:
			d.slots[d.curSlot].active = ev.Value >= 0
		case evAbsMTPosX:
			d.slots[d.curSlot].x = ev.Value
		case absMTPositionY:
			d.slots[d.curSlot].y = ev.Value
		}
	case ev.Type == evSyn && ev.Code == synReport:
		if !d.touchpad {
			dx, dy := d.pendX, d.pendY
			d.pendX, d.pendY = 0, 0
			m.applyMotion(d, dx, dy, now)
			return
		}
		count := 0
		var sx, sy float64
		for i := range d.slots {
			if d.slots[i].active {
				count++
				sx += float64(d.slots[i].x)
				sy += float64(d.slots[i].y)
			}
		}
		if count > 0 {
			sx /= float64(count)
			sy /= float64(count)
		}
		if count == 1 && d.prevCnt == 1 {
			m.applyMotion(d, (sx-d.prevX)*d.scaleX, (sy-d.prevY)*d.scaleY, now)
		}
		d.prevCnt, d.prevX, d.prevY = count, sx, sy
	case ev.Type == 1: // EV_KEY
		var bit uint8
		switch ev.Code {
		case 272:
			bit = cat.Primary
		case 273:
			bit = cat.Secondary
		case 274:
			bit = cat.Middle
		}
		if bit != 0 {
			if ev.Value != 0 {
				m.buttons |= bit
			} else {
				m.buttons &^= bit
			}
		}
	}
}

func (m *evdevMouse) loop(screen image.Rectangle) {
	var devs []*evdevDevice
	for {
		m.mu.Lock()
		closed := m.closed
		m.mu.Unlock()
		if closed {
			return
		}
		seen := map[string]bool{}
		for _, d := range devs {
			seen[d.path] = true
		}
		paths, _ := filepathGlob("/dev/input/event*")
		for _, path := range paths {
			if seen[path] {
				continue
			}
			d := openEvdevDevice(path, screen)
			if d == nil {
				continue
			}
			devs = append(devs, d)
			m.mu.Lock()
			m.fd = append(m.fd, d.fd)
			m.devices = len(devs)
			m.mu.Unlock()
		}
		if len(devs) == 0 {
			time.Sleep(2 * time.Second)
			continue
		}
		pfds := make([]unix.PollFd, len(devs))
		for i, d := range devs {
			pfds[i] = unix.PollFd{Fd: int32(d.fd), Events: unix.POLLIN}
		}
		_, _ = unix.Poll(pfds, 1000)
		for i := len(devs) - 1; i >= 0; i-- {
			rev := pfds[i].Revents
			if rev == 0 {
				continue
			}
			var buf [inputEventSize * 64]byte
			n := 0
			var err error
			if rev&unix.POLLIN != 0 {
				n, err = unix.Read(devs[i].fd, buf[:])
			}
			dead := rev&(unix.POLLERR|unix.POLLHUP|unix.POLLNVAL) != 0
			m.mu.Lock()
			now := time.Now()
			for k := 0; k+inputEventSize <= n; k += inputEventSize {
				m.applyEvent(devs[i], inputEvent{
					Type:  binary.LittleEndian.Uint16(buf[k+16:]),
					Code:  binary.LittleEndian.Uint16(buf[k+18:]),
					Value: int32(binary.LittleEndian.Uint32(buf[k+20:])),
				}, now)
			}
			m.mu.Unlock()
			if dead || (err != nil && err != unix.EAGAIN && err != unix.EINTR) {
				fd := devs[i].fd
				_ = unix.Close(fd)
				devs = append(devs[:i], devs[i+1:]...)
				m.mu.Lock()
				for j, open := range m.fd {
					if open == fd {
						m.fd = append(m.fd[:j], m.fd[j+1:]...)
						break
					}
				}
				m.devices = len(devs)
				m.mu.Unlock()
			}
		}
	}
}

// filepathGlob is a variable so tests can isolate the device directory if needed.
var filepathGlob = func(pattern string) ([]string, error) {
	return filepath.Glob(pattern)
}
