//go:build linux

package main

import (
	"encoding/binary"
	"image"
	"net"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// fakeWayland is a tiny Wayland server for the requests used by the overlay.
type fakeWayland struct {
	t          *testing.T
	ln         *net.UnixListener
	conn       *net.UnixConn
	mu         sync.Mutex
	out        []byte
	fds        []int
	objects    map[uint32]string
	pools      map[uint32]int // pool id -> fd
	poolSize   map[uint32]int
	buffers    map[uint32][]byte // buffer id -> mapped pixels
	s2layer    map[uint32]uint32
	layer2s    map[uint32]uint32
	layers     map[uint32]uint32 // layer id -> output id
	acks       []uint32
	attaches   []uint32
	margins    map[uint32][4]int32
	emptyIn    map[uint32]bool
	configured map[uint32]bool
	cursorID   uint32
	shmFDs     int
	lastPixel  []byte
	marginLog  map[uint32][4]int32
}

func startFakeWayland(t *testing.T) (*fakeWayland, string) {
	t.Helper()
	dir, err := os.MkdirTemp("", "wl-test-")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "wayland-test")
	ln, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeWayland{
		t: t, ln: ln, objects: map[uint32]string{1: "wl_display"},
		pools: map[uint32]int{}, poolSize: map[uint32]int{},
		buffers: map[uint32][]byte{}, s2layer: map[uint32]uint32{},
		layer2s: map[uint32]uint32{}, layers: map[uint32]uint32{},
		margins: map[uint32][4]int32{}, emptyIn: map[uint32]bool{},
		configured: map[uint32]bool{}, marginLog: map[uint32][4]int32{},
	}
	t.Cleanup(func() {
		ln.Close()
		os.RemoveAll(dir)
	})
	go func() {
		conn, err := ln.AcceptUnix()
		if err != nil {
			return
		}
		f.mu.Lock()
		f.conn = conn
		f.mu.Unlock()
		f.serve()
	}()
	return f, dir
}

func (f *fakeWayland) send(m *wlMsg) { f.out = append(f.out, m.bytes()...) }

func (f *fakeWayland) sendGlobal(reg uint32, name uint32, iface string, version uint32) {
	f.send(wlNew(reg, 0).u32(name).str(iface).u32(version))
}

func (f *fakeWayland) flush() {
	if len(f.out) == 0 {
		return
	}
	_, _ = f.conn.Write(f.out)
	f.out = f.out[:0]
}

func (f *fakeWayland) serve() {
	var buf [8192]byte
	in := []byte{}
	for {
		oob := make([]byte, 512)
		n, oobn, _, _, err := f.conn.ReadMsgUnix(buf[:], oob)
		if n > 0 {
			f.mu.Lock()
			in = append(in, buf[:n]...)
			if oobn > 0 {
				if scms, err := syscall.ParseSocketControlMessage(oob[:oobn]); err == nil {
					for _, c := range scms {
						if rights, err := syscall.ParseUnixRights(&c); err == nil {
							f.fds = append(f.fds, rights...)
						}
					}
				}
			}
			f.mu.Unlock()
		}
		if err != nil {
			return
		}
		// Parse complete messages while holding the lock only for state.
		for {
			if len(in) < 8 {
				break
			}
			obj := binary.LittleEndian.Uint32(in[0:4])
			word := binary.LittleEndian.Uint32(in[4:8])
			size := int(word >> 16)
			op := uint16(word & 0xffff)
			if size < 8 || size > len(in) {
				break
			}
			msg := append([]byte(nil), in[8:size]...)
			in = in[size:]
			f.mu.Lock()
			f.handle(obj, op, msg)
			f.flush()
			f.mu.Unlock()
		}
	}
}

func (f *fakeWayland) handle(obj uint32, op uint16, body []byte) {
	r := &wlReader{b: body}
	iface := f.objects[obj]
	switch {
	case obj == 1 && op == 1: // get_registry
		reg := r.u32()
		f.objects[reg] = "wl_registry"
		f.sendGlobal(reg, 1, "wl_compositor", 4)
		f.sendGlobal(reg, 2, "wl_shm", 1)
		f.sendGlobal(reg, 3, "zwlr_layer_shell_v1", 1)
		f.sendGlobal(reg, 4, "xdg_output_manager_v1", 3)
		f.sendGlobal(reg, 5, "treeland_cursor_position_v1", 1)
		f.sendGlobal(reg, 6, "wl_output", 4)
	case obj == 1 && op == 0: // sync
		cb := r.u32()
		// The registry globals must precede the callback done event when the
		// client asks for both in the same roundtrip.
		f.send(wlNew(cb, 0).u32(1))
	case iface == "wl_registry" && op == 0: // bind
		name, ifaceName, version, id := r.u32(), r.str(), r.u32(), r.u32()
		_ = name
		_ = version
		f.objects[id] = ifaceName
		switch ifaceName {
		case "wl_output":
			f.objects[id] = "wl_output"
			f.send(wlNew(id, 0).i32(0).i32(0).i32(300).i32(200).i32(0).str("T").str("Test").i32(0))
			f.send(wlNew(id, 1).u32(1).i32(1920).i32(1080).i32(60000))
			f.send(wlNew(id, 3).i32(1))
			f.send(wlNew(id, 2))
		case "treeland_cursor_position_v1":
			f.cursorID = id
			f.send(wlNew(id, 0).fixed(100.5).fixed(200.25))
			f.send(wlNew(id, 1).u32(1))
		}
	case obj == 1:
	case iface == "wl_compositor" && op == 0: // create_surface
		f.objects[r.u32()] = "wl_surface"
	case iface == "wl_compositor" && op == 1: // create_region
		f.objects[r.u32()] = "wl_region"
	case iface == "zwlr_layer_shell_v1" && op == 0: // get_layer_surface
		layer, surface, output := r.u32(), r.u32(), r.u32()
		_ = r.u32()
		_ = r.str()
		f.objects[layer] = "zwlr_layer_surface_v1"
		f.layers[layer] = output
		f.s2layer[surface] = layer
		f.layer2s[layer] = surface
	case iface == "xdg_output_manager_v1" && op == 1: // get_xdg_output
		xdg, _ := r.u32(), r.u32()
		f.objects[xdg] = "xdg_output_v1"
		f.send(wlNew(xdg, 0).i32(0).i32(0))
		f.send(wlNew(xdg, 1).i32(1920).i32(1080))
		f.send(wlNew(xdg, 2))
	case iface == "wl_shm" && op == 0: // create_pool
		pool, size := r.u32(), r.i32()
		f.objects[pool] = "wl_shm_pool"
		if len(f.fds) == 0 {
			f.t.Errorf("create_pool without fd")
			return
		}
		f.pools[pool] = f.fds[0]
		f.fds = f.fds[1:]
		f.poolSize[pool] = int(size)
		f.shmFDs++
	case iface == "wl_shm_pool" && op == 0: // create_buffer
		buf, off, w, h, stride, format := r.u32(), r.i32(), r.i32(), r.i32(), r.i32(), r.u32()
		f.objects[buf] = "wl_buffer"
		fd := f.pools[obj]
		size := f.poolSize[obj]
		if w != wlSurfaceSize || h != wlSurfaceSize || stride != wlSurfaceSize*4 || format != wlARGB8888 || off != 0 {
			f.t.Errorf("unexpected buffer %dx%d stride %d format %d", w, h, stride, format)
		}
		data, err := unix.Mmap(fd, 0, size, unix.PROT_READ, unix.MAP_SHARED)
		if err != nil {
			f.t.Errorf("mmap buffer: %v", err)
			return
		}
		f.buffers[buf] = data
		_ = unix.Close(fd)
		delete(f.pools, obj)
	case iface == "wl_shm_pool" && op == 1: // destroy pool
	case iface == "wl_buffer" && op == 0: // destroy buffer
		if data, ok := f.buffers[obj]; ok {
			_ = unix.Munmap(data)
			delete(f.buffers, obj)
		}
	case iface == "wl_layer_surface" || iface == "zwlr_layer_surface_v1":
		f.layerRequest(obj, op, r)
	case iface == "wl_surface":
		f.surfaceRequest(obj, op, r)
	case iface == "treeland_cursor_position_v1" && op == 0:
		delete(f.objects, obj)
	}
}

func (f *fakeWayland) layerRequest(layer uint32, op uint16, r *wlReader) {
	switch op {
	case 3: // set_margin top, right, bottom, left
		m := [4]int32{r.i32(), r.i32(), r.i32(), r.i32()}
		f.margins[layer] = m
		f.marginLog[layer] = m
	case 6: // ack_configure
		f.acks = append(f.acks, r.u32())
	case 7: // destroy
		delete(f.objects, layer)
	}
}

func (f *fakeWayland) surfaceRequest(surf uint32, op uint16, r *wlReader) {
	switch op {
	case 1: // attach
		buf := r.u32()
		_ = r.i32()
		_ = r.i32()
		f.attaches = append(f.attaches, buf)
	case 5: // set_input_region
		region := r.u32()
		if region == 0 {
			f.emptyIn[surf] = false
		} else {
			// An empty region was created (no add request), so this is empty.
			f.emptyIn[surf] = true
		}
	case 6: // commit
		layer := f.s2layer[surf]
		if layer != 0 && !f.configured[layer] {
			f.configured[layer] = true
			f.send(wlNew(layer, 0).u32(1).u32(wlSurfaceSize).u32(wlSurfaceSize))
		}
		if n := len(f.attaches); n > 0 {
			if buf := f.attaches[n-1]; buf != 0 {
				if data, ok := f.buffers[buf]; ok && len(data) >= 4 {
					f.lastPixel = append([]byte(nil), data[:4]...)
				}
				// Release the buffer now that it is committed.
				f.send(wlNew(buf, 0))
			}
		}
	}
}

func TestWaylandOverlayProtocol(t *testing.T) {
	fake, dir := startFakeWayland(t)
	t.Setenv("XDG_RUNTIME_DIR", dir)
	t.Setenv("WAYLAND_DISPLAY", "wayland-test")

	o, err := openWayland()
	if err != nil {
		t.Fatalf("openWayland: %v", err)
	}
	w := o.(*waylandOverlay)
	defer w.close()

	// 1. Initial position, buttons and output from the fake compositor.
	s, visible, err := w.sample()
	if err != nil || !visible {
		t.Fatalf("sample: %v visible=%v", err, visible)
	}
	if s.Pointer != image.Pt(101, 200) || s.Buttons != 1 || s.Scale != 1 {
		t.Fatalf("first sample = %+v", s)
	}
	if s.Screen != image.Rect(0, 0, 1920, 1080) {
		t.Fatalf("screen = %v", s.Screen)
	}
	if !w.surfaces[0].configured {
		t.Fatal("layer surface was not configured")
	}
	fake.mu.Lock()
	emptyIn := fake.emptyIn[w.surfaces[0].surface]
	acks := append([]uint32(nil), fake.acks...)
	fake.mu.Unlock()
	if !emptyIn {
		t.Fatal("overlay surface has no empty input region")
	}
	if len(acks) == 0 || acks[0] != 1 {
		t.Fatalf("ack_configure = %v", acks)
	}

	// 2. Paint a frame at the first position and check the shm pixels.
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = 10, 20, 30, 255
	}
	if err := w.paint(img, image.Pt(120, 130), true); err != nil {
		t.Fatalf("paint: %v", err)
	}
	if err := w.c.pump(w.dispatch); err != nil {
		t.Fatalf("pump release: %v", err)
	}

	// 3. Move the pointer and change the button state from the compositor.
	fake.mu.Lock()
	fake.send(wlNew(fake.cursorID, 0).fixed(300).fixed(400))
	fake.send(wlNew(fake.cursorID, 1).u32(0))
	fake.flush()
	fake.mu.Unlock()

	s, _, err = w.sample()
	if err != nil {
		t.Fatal(err)
	}
	if s.Pointer != image.Pt(300, 400) || s.Buttons != 0 {
		t.Fatalf("updated sample = %+v", s)
	}
	if err := w.paint(img, image.Pt(320, 330), true); err != nil {
		t.Fatal(err)
	}
	var margin [4]int32
	var pix []byte
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		fake.mu.Lock()
		margin = fake.margins[w.surfaces[0].layer]
		pix = append([]byte(nil), fake.lastPixel...)
		fake.mu.Unlock()
		if margin == [4]int32{330, 0, 0, 320} && len(pix) == 4 {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if margin != [4]int32{330, 0, 0, 320} {
		t.Fatalf("margins = %v", margin)
	}
	if string(pix) != string([]byte{30, 20, 10, 255}) {
		t.Fatalf("shm pixel = %v, want BGRA 30 20 10 255", pix)
	}

	// 4. Hide unmaps the surface.
	w.hide()
	var last uint32 = 1
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		fake.mu.Lock()
		last = fake.attaches[len(fake.attaches)-1]
		fake.mu.Unlock()
		if last == 0 {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if last != 0 {
		t.Fatalf("hide attached buffer %d, want NULL", last)
	}

	// 5. A missing Wayland socket gives a clear error.
	t.Setenv("XDG_RUNTIME_DIR", dir)
	t.Setenv("WAYLAND_DISPLAY", "missing-socket")
	if _, err := openWayland(); err == nil {
		t.Fatal("openWayland must fail on a missing socket")
	}
}
