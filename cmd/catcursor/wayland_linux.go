//go:build linux

package main

// Native Wayland/Treeland overlay backend.
//
// The companion is drawn on one click-through layer-shell surface per output.
// Wayland gives no pointer position to normal clients, so the pointer
// position and the pointer buttons come from the small
// treeland_cursor_position_v1 protocol (see treeland/ in this repository).
// The protocol is sent by Treeland; the X11 backend stays unchanged.

import (
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"math"
	"net"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"catcursor/internal/cat"
	"golang.org/x/sys/unix"
)

const (
	wlSurfaceSize = 256 // logical pixels; the largest companion frame is 232
	wlARGB8888    = 0
	wlLayerOver   = 3
	wlAnchorTL    = 1 | 4 // top | left

	ifaceCompositor = "wl_compositor"
	ifaceShm        = "wl_shm"
	ifaceOutput     = "wl_output"
	ifaceLayerShell = "zwlr_layer_shell_v1"
	ifaceXdgOutput  = "xdg_output_manager_v1"
	ifaceCursorPos  = "treeland_cursor_position_v1"
)

// --- Wire encoding ---------------------------------------------------------

func wlPad(n int) int { return (4 - n%4) % 4 }

type wlMsg struct {
	obj uint32
	op  uint16
	b   []byte
}

func wlNew(obj uint32, op uint16) *wlMsg {
	return &wlMsg{obj: obj, op: op, b: make([]byte, 8)}
}

func (m *wlMsg) u32(v uint32) *wlMsg {
	m.b = binary.LittleEndian.AppendUint32(m.b, v)
	return m
}

func (m *wlMsg) i32(v int32) *wlMsg { return m.u32(uint32(v)) }

func (m *wlMsg) fixed(v float64) *wlMsg {
	return m.i32(int32(math.Round(v * 256)))
}

func (m *wlMsg) str(s string) *wlMsg {
	m.u32(uint32(len(s) + 1))
	m.b = append(m.b, s...)
	m.b = append(m.b, 0)
	for padding := wlPad(len(s) + 1); padding > 0; padding-- {
		m.b = append(m.b, 0)
	}
	return m
}

func (m *wlMsg) bytes() []byte {
	size := uint32(len(m.b))
	binary.LittleEndian.PutUint32(m.b[0:4], m.obj)
	binary.LittleEndian.PutUint32(m.b[4:8], size<<16|uint32(m.op))
	return m.b
}

type wlReader struct {
	b   []byte
	off int
}

func (r *wlReader) u32() uint32 {
	if r.off+4 > len(r.b) {
		return 0
	}
	v := binary.LittleEndian.Uint32(r.b[r.off:])
	r.off += 4
	return v
}

func (r *wlReader) i32() int32 { return int32(r.u32()) }

func (r *wlReader) fixed() float64 { return float64(r.i32()) / 256 }

func (r *wlReader) str() string {
	n := int(r.u32())
	if n <= 0 || r.off+n > len(r.b) {
		return ""
	}
	s := string(r.b[r.off : r.off+n-1])
	r.off += n + wlPad(n)
	return s
}

// --- Connection ------------------------------------------------------------

type wlConn struct {
	conn   *net.UnixConn
	nextID uint32
	in     []byte
	out    []byte
}

func (c *wlConn) id() uint32 {
	c.nextID++
	return c.nextID
}

func (c *wlConn) send(m *wlMsg) { c.out = append(c.out, m.bytes()...) }

func (c *wlConn) sendFD(m *wlMsg, fd int) error {
	if err := c.flush(); err != nil {
		_ = syscall.Close(fd)
		return err
	}
	_, _, err := c.conn.WriteMsgUnix(m.bytes(), syscall.UnixRights(fd), nil)
	_ = syscall.Close(fd)
	return err
}

func (c *wlConn) flush() error {
	if len(c.out) == 0 {
		return nil
	}
	_, err := c.conn.Write(c.out)
	c.out = c.out[:0]
	return err
}

// pump reads the events already available without waiting and handles them.
func (c *wlConn) pump(handle func(obj uint32, op uint16, r *wlReader) error) error {
	var buf [4096]byte
	for {
		_ = c.conn.SetReadDeadline(time.Now().Add(time.Millisecond))
		n, err := c.conn.Read(buf[:])
		if n > 0 {
			c.in = append(c.in, buf[:n]...)
		}
		if err != nil {
			var ne net.Error
			if errors.As(err, &ne) && ne.Timeout() {
				break
			}
			return err
		}
		if n == 0 {
			break
		}
	}
	for len(c.in) >= 8 {
		obj := binary.LittleEndian.Uint32(c.in[0:4])
		word := binary.LittleEndian.Uint32(c.in[4:8])
		size := int(word >> 16)
		op := uint16(word & 0xffff)
		if size < 8 || size > len(c.in) {
			break
		}
		r := &wlReader{b: c.in[8:size]}
		c.in = c.in[size:]
		if err := handle(obj, op, r); err != nil {
			return err
		}
	}
	return c.flush()
}

// --- Wayland objects -------------------------------------------------------

type wlOutput struct {
	globalName uint32
	obj        uint32
	xdg        uint32
	scale      int
	geoX, geoY int
	modeW      int
	modeH      int
	transform  int
	logicalX   int
	logicalY   int
	logicalW   int
	logicalH   int
	hasLogical bool
}

func (o *wlOutput) rect() image.Rectangle {
	if o.hasLogical {
		return image.Rect(o.logicalX, o.logicalY, o.logicalX+o.logicalW, o.logicalY+o.logicalH)
	}
	scale := max(1, o.scale)
	w, h := o.modeW/scale, o.modeH/scale
	if o.transform%2 == 1 {
		w, h = h, w
	}
	return image.Rect(o.geoX, o.geoY, o.geoX+w, o.geoY+h)
}

type wlLayerSurface struct {
	output      *wlOutput
	surface     uint32
	layer       uint32
	marginX     int
	marginY     int
	mapped      bool
	configured  bool
	marginDirty bool
}

type wlBuffer struct {
	obj  uint32
	data []byte
}

type waylandOverlay struct {
	c          *wlConn
	registry   uint32
	compositor uint32
	shm        uint32
	layerShell uint32
	xdgManager uint32
	cursorPos  uint32

	outputs    []*wlOutput
	surfaces   []*wlLayerSurface
	outputObjs map[uint32]*wlOutput
	xdgObjs    map[uint32]*wlOutput
	layerObjs  map[uint32]*wlLayerSurface
	buffers    map[uint32]*wlBuffer
	callbacks  map[uint32]*bool
	globals    []wlGlobal

	pointerX, pointerY float64
	buttons            uint32
	active             *wlOutput
	err                error
	closed             bool
}

type wlGlobal struct {
	name    uint32
	iface   string
	version uint32
}

func openWayland() (overlay, error) {
	name := os.Getenv("WAYLAND_DISPLAY")
	if name == "" {
		return nil, fmt.Errorf("Wayland needs WAYLAND_DISPLAY")
	}
	path := name
	if !filepath.IsAbs(path) {
		dir := os.Getenv("XDG_RUNTIME_DIR")
		if dir == "" {
			return nil, fmt.Errorf("Wayland needs XDG_RUNTIME_DIR")
		}
		path = filepath.Join(dir, name)
	}
	conn, err := net.DialUnix("unix", nil, &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		return nil, fmt.Errorf("connect to Wayland %s: %w", path, err)
	}
	o := &waylandOverlay{
		c:          &wlConn{conn: conn, nextID: 1},
		outputObjs: map[uint32]*wlOutput{},
		xdgObjs:    map[uint32]*wlOutput{},
		layerObjs:  map[uint32]*wlLayerSurface{},
		buffers:    map[uint32]*wlBuffer{},
		callbacks:  map[uint32]*bool{},
	}
	if err := o.handshake(); err != nil {
		conn.Close()
		return nil, err
	}
	return o, nil
}

// roundtrip sends wl_display.sync and handles events until the callback runs.
func (o *waylandOverlay) roundtrip() error {
	id := o.c.id()
	done := false
	o.callbacks[id] = &done
	o.c.send(wlNew(1, 0).u32(id))
	if err := o.c.flush(); err != nil {
		return err
	}
	deadline := time.Now().Add(5 * time.Second)
	for !done {
		if o.err != nil {
			return o.err
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("Wayland compositor did not answer")
		}
		if err := o.c.pump(o.dispatch); err != nil {
			return err
		}
		time.Sleep(time.Millisecond)
	}
	return o.err
}

func (o *waylandOverlay) handshake() error {
	// 1. Read the list of globals.
	o.registry = o.c.id()
	o.c.send(wlNew(1, 1).u32(o.registry))
	if err := o.roundtrip(); err != nil {
		return err
	}
	// 2. Bind the managers first, then the outputs (they need the xdg-output
	// manager to report their logical position and size).
	for _, g := range o.globals {
		switch g.iface {
		case ifaceCompositor:
			o.compositor = o.bind(g, 4)
		case ifaceShm:
			o.shm = o.bind(g, 1)
		case ifaceLayerShell:
			o.layerShell = o.bind(g, 1)
		case ifaceXdgOutput:
			o.xdgManager = o.bind(g, min(g.version, 3))
		case ifaceCursorPos:
			o.cursorPos = o.bind(g, 1)
		}
	}
	haveOutputs := false
	for _, g := range o.globals {
		if g.iface == ifaceOutput && o.addOutput(g) {
			haveOutputs = true
		}
	}
	if o.compositor == 0 || o.shm == 0 {
		return fmt.Errorf("Treeland does not provide wl_compositor or wl_shm")
	}
	if o.layerShell == 0 {
		return fmt.Errorf("Treeland does not provide zwlr_layer_shell_v1")
	}
	if o.cursorPos == 0 {
		return fmt.Errorf("Treeland does not provide %s. This Wayland build needs the small Treeland patch in treeland/ (see treeland/README.md)", ifaceCursorPos)
	}
	if !haveOutputs {
		return fmt.Errorf("Wayland compositor reports no output")
	}
	// 3. Wait for shm formats, output geometry and xdg-output logical sizes,
	// and for the first pointer position.
	if err := o.roundtrip(); err != nil {
		return err
	}
	// 4. Create one click-through overlay surface per output.
	for _, out := range o.outputs {
		o.createSurface(out)
	}
	if err := o.roundtrip(); err != nil {
		return err
	}
	return nil
}

func (o *waylandOverlay) bind(g wlGlobal, version uint32) uint32 {
	if version > g.version {
		version = g.version
	}
	id := o.c.id()
	o.c.send(wlNew(o.registry, 0).u32(g.name).str(g.iface).u32(version).u32(id))
	return id
}

func (o *waylandOverlay) addOutput(g wlGlobal) bool {
	version := min(g.version, 4)
	if version < 1 {
		return false
	}
	// bind directly here to keep object ids in step with the output struct.
	id := o.c.id()
	o.c.send(wlNew(o.registry, 0).u32(g.name).str(ifaceOutput).u32(version).u32(id))
	out := &wlOutput{globalName: g.name, obj: id, scale: 1}
	o.outputs = append(o.outputs, out)
	o.outputObjs[id] = out
	if o.xdgManager != 0 {
		out.xdg = o.c.id()
		// Binds may be sent before the manager's roundtrip; xdg_output_manager
		// is always in the first global list, so the manager id is ready.
		o.c.send(wlNew(o.xdgManager, 1).u32(out.xdg).u32(out.obj))
		o.xdgObjs[out.xdg] = out
	}
	return true
}

func (o *waylandOverlay) createSurface(out *wlOutput) {
	if o.compositor == 0 || o.layerShell == 0 {
		return
	}
	s := &wlLayerSurface{output: out, marginX: -1, marginY: -1}
	s.surface = o.c.id()
	o.c.send(wlNew(o.compositor, 0).u32(s.surface))
	s.layer = o.c.id()
	o.c.send(wlNew(o.layerShell, 0).u32(s.layer).u32(s.surface).u32(out.obj).u32(wlLayerOver).str("animals-cursor"))
	o.c.send(wlNew(s.layer, 0).u32(wlSurfaceSize).u32(wlSurfaceSize))
	o.c.send(wlNew(s.layer, 1).u32(wlAnchorTL))
	o.c.send(wlNew(s.layer, 2).i32(-1))
	o.c.send(wlNew(s.layer, 4).u32(0)) // keyboard_interactivity none
	// Empty input region: clicks and motion pass through the overlay.
	region := o.c.id()
	o.c.send(wlNew(o.compositor, 1).u32(region))
	o.c.send(wlNew(s.surface, 5).u32(region))
	o.c.send(wlNew(region, 0))
	o.c.send(wlNew(s.surface, 6))
	o.layerObjs[s.layer] = s
	o.surfaces = append(o.surfaces, s)
}

func (o *waylandOverlay) dispatch(obj uint32, op uint16, r *wlReader) error {
	switch {
	case obj == 1: // wl_display
		switch op {
		case 0:
			_ = r.u32()
			code := r.u32()
			msg := r.str()
			o.err = fmt.Errorf("Wayland error %d: %s", code, msg)
			return o.err
		}
	case obj == o.registry:
		switch op {
		case 0: // global
			g := wlGlobal{name: r.u32(), iface: r.str(), version: r.u32()}
			o.globals = append(o.globals, g)
		case 1: // global_remove
			o.removeGlobal(r.u32())
		}
	default:
		if done, ok := o.callbacks[obj]; ok {
			if op == 0 { // wl_callback.done
				r.u32()
				*done = true
				o.c.send(wlNew(obj, 0)) // destroy callback
				delete(o.callbacks, obj)
			}
			return nil
		}
		if out, ok := o.outputObjs[obj]; ok {
			o.outputEvent(out, op, r)
			return nil
		}
		if out, ok := o.xdgObjs[obj]; ok {
			o.xdgEvent(out, op, r)
			return nil
		}
		if s, ok := o.layerObjs[obj]; ok {
			o.layerEvent(s, op, r)
			return nil
		}
		if b, ok := o.buffers[obj]; ok {
			if op == 0 { // wl_buffer.release
				_ = unix.Munmap(b.data)
				o.c.send(wlNew(obj, 0)) // destroy buffer
				delete(o.buffers, obj)
			}
			return nil
		}
		if obj == o.cursorPos {
			switch op {
			case 0: // position
				o.pointerX = r.fixed()
				o.pointerY = r.fixed()
			case 1: // buttons
				o.buttons = r.u32()
			}
			return nil
		}
	}
	_ = r
	return nil
}

func (o *waylandOverlay) outputEvent(out *wlOutput, op uint16, r *wlReader) {
	switch op {
	case 0: // geometry
		out.geoX, out.geoY = int(r.i32()), int(r.i32())
		r.i32() // physical width
		r.i32() // physical height
		r.i32() // subpixel
		r.str()
		r.str()
		out.transform = int(r.i32())
	case 1: // mode
		r.u32() // flags
		out.modeW = int(r.i32())
		out.modeH = int(r.i32())
		r.i32() // refresh
	case 3: // scale
		out.scale = max(1, int(r.i32()))
	}
}

func (o *waylandOverlay) xdgEvent(out *wlOutput, op uint16, r *wlReader) {
	switch op {
	case 0: // logical_position
		out.logicalX, out.logicalY = int(r.i32()), int(r.i32())
		out.hasLogical = true
	case 1: // logical_size
		out.logicalW, out.logicalH = int(r.i32()), int(r.i32())
		out.hasLogical = true
	}
}

func (o *waylandOverlay) layerEvent(s *wlLayerSurface, op uint16, r *wlReader) {
	switch op {
	case 0: // configure
		serial := r.u32()
		r.u32() // width
		r.u32() // height
		s.configured = true
		o.c.send(wlNew(s.layer, 6).u32(serial)) // ack_configure
	case 1: // closed
		s.configured = false
	}
}

func (o *waylandOverlay) removeGlobal(name uint32) {
	for i, out := range o.outputs {
		if out.globalName != name {
			continue
		}
		for j, s := range o.surfaces {
			if s.output == out {
				o.c.send(wlNew(s.layer, 7)) // destroy layer surface
				o.c.send(wlNew(s.surface, 0))
				delete(o.layerObjs, s.layer)
				o.surfaces = append(o.surfaces[:j], o.surfaces[j+1:]...)
				break
			}
		}
		delete(o.outputObjs, out.obj)
		if out.xdg != 0 {
			delete(o.xdgObjs, out.xdg)
			o.c.send(wlNew(out.xdg, 0))
		}
		o.c.send(wlNew(out.obj, 0))
		o.outputs = append(o.outputs[:i], o.outputs[i+1:]...)
		if o.active == out {
			o.active = nil
		}
		break
	}
}

func (o *waylandOverlay) pump() error {
	if o.closed {
		return net.ErrClosed
	}
	// Bind outputs or the xdg-output manager that appear after startup.
	if err := o.c.pump(o.dispatch); err != nil {
		o.err = err
		return err
	}
	if o.err != nil {
		return o.err
	}
	// New globals discovered after startup.
	for _, g := range o.globals {
		if g.iface == ifaceOutput && o.findOutput(g.name) == nil {
			if o.addOutput(g) {
				for _, out := range o.outputs {
					if out.globalName == g.name && o.findSurface(out) == nil {
						o.createSurface(out)
					}
				}
			}
		}
	}
	return nil
}

func (o *waylandOverlay) findOutput(name uint32) *wlOutput {
	for _, out := range o.outputs {
		if out.globalName == name {
			return out
		}
	}
	return nil
}

func (o *waylandOverlay) findSurface(out *wlOutput) *wlLayerSurface {
	for _, s := range o.surfaces {
		if s.output == out {
			return s
		}
	}
	return nil
}

// sample implements overlay.
func (o *waylandOverlay) sample() (cat.Sample, bool, error) {
	if err := o.pump(); err != nil {
		return cat.Sample{}, false, err
	}
	var active *wlOutput
	for _, out := range o.outputs {
		r := out.rect()
		if r.Empty() {
			continue
		}
		if o.pointerX >= float64(r.Min.X) && o.pointerX < float64(r.Max.X) &&
			o.pointerY >= float64(r.Min.Y) && o.pointerY < float64(r.Max.Y) {
			active = out
			break
		}
	}
	if active == nil {
		active = o.active
	}
	if active == nil && len(o.outputs) > 0 {
		active = o.outputs[0]
	}
	if active == nil {
		return cat.Sample{}, false, nil
	}
	o.active = active
	m := cat.Sample{
		Pointer: image.Pt(int(math.Round(o.pointerX)), int(math.Round(o.pointerY))),
		Screen:  active.rect(),
		Scale:   1,
		Buttons: uint8(o.buttons & 7),
	}
	return m, true, nil
}

// paint draws one frame at the global logical position top and implements
// overlay. The frame is drawn in logical pixels and placed with layer-shell
// margins, so no full-screen buffer is needed.
func (o *waylandOverlay) paint(img *image.RGBA, top image.Point, _ bool) error {
	if err := o.pump(); err != nil {
		return err
	}
	w, h := img.Rect.Dx(), img.Rect.Dy()
	if w > wlSurfaceSize || h > wlSurfaceSize {
		return fmt.Errorf("companion frame %dx%d is larger than the overlay", w, h)
	}
	out := o.active
	if out == nil {
		for _, candidate := range o.outputs {
			if top.In(candidate.rect()) {
				out = candidate
				break
			}
		}
	}
	if out == nil {
		return nil
	}
	s := o.findSurface(out)
	if s == nil {
		o.createSurface(out)
		s = o.findSurface(out)
		if s == nil {
			return nil
		}
	}
	if !s.configured {
		// The compositor has not configured this surface yet; the next tick
		// will draw once wl_surface.commit has been acknowledged.
		return nil
	}
	for _, other := range o.surfaces {
		if other != s && other.mapped {
			o.unmap(other)
		}
	}
	x := top.X - out.rect().Min.X
	y := top.Y - out.rect().Min.Y
	if x != s.marginX || y != s.marginY {
		o.c.send(wlNew(s.layer, 3).i32(int32(y)).i32(0).i32(0).i32(int32(x)))
		s.marginX, s.marginY = x, y
	}
	buf, err := o.makeBuffer(img)
	if err != nil {
		return err
	}
	o.c.send(wlNew(s.surface, 1).u32(buf).i32(0).i32(0))                                             // attach
	o.c.send(wlNew(s.surface, 2).u32(s.surface).i32(0).i32(0).i32(wlSurfaceSize).i32(wlSurfaceSize)) // damage
	o.c.send(wlNew(s.surface, 6))                                                                    // commit
	s.mapped = true
	return o.c.flush()
}

func (o *waylandOverlay) makeBuffer(img *image.RGBA) (uint32, error) {
	const stride = wlSurfaceSize * 4
	const size = stride * wlSurfaceSize
	fd, err := unix.MemfdCreate("animals-cursor", unix.MFD_CLOEXEC)
	if err != nil {
		return 0, err
	}
	if err := unix.Ftruncate(fd, size); err != nil {
		_ = unix.Close(fd)
		return 0, err
	}
	data, err := unix.Mmap(fd, 0, size, unix.PROT_READ|unix.PROT_WRITE, unix.MAP_SHARED)
	if err != nil {
		_ = unix.Close(fd)
		return 0, err
	}
	// Shared memory buffers are ARGB8888 in native byte order: B, G, R, A.
	// The renderer produces premultiplied RGBA, the same as X11's bgra().
	clear(data)
	dw, dh := min(img.Rect.Dx(), wlSurfaceSize), min(img.Rect.Dy(), wlSurfaceSize)
	for row := 0; row < dh; row++ {
		src := img.Pix[row*img.Stride : row*img.Stride+dw*4]
		dst := data[row*stride : row*stride+dw*4]
		for i := 0; i < len(src); i += 4 {
			dst[i], dst[i+1], dst[i+2], dst[i+3] = src[i+2], src[i+1], src[i], src[i+3]
		}
	}
	pool := o.c.id()
	o.c.sendFD(wlNew(o.shm, 0).u32(pool).i32(int32(size)), fd)
	buf := o.c.id()
	o.c.send(wlNew(pool, 0).u32(buf).i32(0).i32(wlSurfaceSize).i32(wlSurfaceSize).i32(stride).u32(wlARGB8888))
	o.c.send(wlNew(pool, 1)) // destroy pool
	o.buffers[buf] = &wlBuffer{obj: buf, data: data}
	return buf, nil
}

func (o *waylandOverlay) unmap(s *wlLayerSurface) {
	o.c.send(wlNew(s.surface, 1).u32(0).i32(0).i32(0)) // attach NULL
	o.c.send(wlNew(s.surface, 6))                      // commit
	s.mapped = false
}

func (o *waylandOverlay) hide() {
	if o.closed {
		return
	}
	for _, s := range o.surfaces {
		if s.mapped {
			o.unmap(s)
		}
	}
	_ = o.c.flush()
}

func (o *waylandOverlay) close() {
	if o.closed {
		return
	}
	o.closed = true
	for _, s := range o.surfaces {
		o.c.send(wlNew(s.layer, 7))
		o.c.send(wlNew(s.surface, 0))
	}
	if o.cursorPos != 0 {
		o.c.send(wlNew(o.cursorPos, 0))
	}
	for _, b := range o.buffers {
		_ = unix.Munmap(b.data)
	}
	o.buffers = map[uint32]*wlBuffer{}
	_ = o.c.flush()
	_ = o.c.conn.Close()
}
