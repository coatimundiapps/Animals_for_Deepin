//go:build linux

package main

// Minimal Wayland client wire implementation for the Wayland prototype.
// It speaks the core protocol directly over the local Unix socket, so the
// binary does not need libwayland or cgo at build time.

import (
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sys/unix"
)

func unixRights(fds ...int) []byte { return unix.UnixRights(fds...) }

type wireBuf struct{ b []byte }

func (w *wireBuf) u32(v uint32) *wireBuf {
	w.b = binary.LittleEndian.AppendUint32(w.b, v)
	return w
}
func (w *wireBuf) i32(v int32) *wireBuf { return w.u32(uint32(v)) }
func (w *wireBuf) str(s string) *wireBuf {
	if s == "" {
		return w.u32(0)
	}
	w.u32(uint32(len(s) + 1))
	w.b = append(w.b, s...)
	w.b = append(w.b, 0)
	for len(w.b)%4 != 0 {
		w.b = append(w.b, 0)
	}
	return w
}

type wireReader struct {
	b []byte
	p int
}

func (r *wireReader) u32() (uint32, bool) {
	if r.p+4 > len(r.b) {
		return 0, false
	}
	v := binary.LittleEndian.Uint32(r.b[r.p:])
	r.p += 4
	return v, true
}
func (r *wireReader) i32() (int32, bool) {
	v, ok := r.u32()
	return int32(v), ok
}
func (r *wireReader) fixed() (float64, bool) {
	v, ok := r.i32()
	return float64(v) / 256, ok
}
func (r *wireReader) str() (string, bool) {
	n, ok := r.u32()
	if !ok || n == 0 {
		return "", ok
	}
	if int(n) > len(r.b)-r.p {
		return "", false
	}
	s := string(r.b[r.p : r.p+int(n)-1])
	r.p += int(n)
	for r.p%4 != 0 {
		r.p++
	}
	if r.p > len(r.b) {
		return "", false
	}
	return s, true
}

type wlConn struct {
	conn    *net.UnixConn
	nextID  uint32
	objs    map[uint32]func(opcode uint16, r *wireReader)
	buf     []byte
	fatal   error
	onError func(obj uint32, code uint32, msg string)
}

func dialWayland() (*wlConn, error) {
	name := os.Getenv("WAYLAND_DISPLAY")
	if name == "" {
		name = "wayland-0"
	}
	path := name
	if !filepath.IsAbs(path) {
		runtime := os.Getenv("XDG_RUNTIME_DIR")
		if runtime == "" {
			return nil, fmt.Errorf("WAYLAND_DISPLAY is %q but XDG_RUNTIME_DIR is empty", name)
		}
		path = filepath.Join(runtime, name)
	}
	addr, err := net.ResolveUnixAddr("unix", path)
	if err != nil {
		return nil, err
	}
	sock, err := net.DialUnix("unix", nil, addr)
	if err != nil {
		return nil, err
	}
	c := &wlConn{conn: sock, nextID: 2, objs: map[uint32]func(uint16, *wireReader){}}
	c.objs[1] = func(opcode uint16, r *wireReader) {
		switch opcode {
		case 0: // error
			obj, _ := r.u32()
			code, _ := r.u32()
			msg, _ := r.str()
			c.fatal = fmt.Errorf("Wayland error on object %d (%d): %s", obj, code, msg)
			if c.onError != nil {
				c.onError(obj, code, msg)
			}
		case 1: // delete_id
			id, _ := r.u32()
			delete(c.objs, id)
		}
	}
	return c, nil
}

func (c *wlConn) newObj(handler func(uint16, *wireReader)) uint32 {
	id := c.nextID
	c.nextID++
	if c.nextID < 2 {
		c.nextID = 2
	}
	c.objs[id] = handler
	return id
}

func (c *wlConn) send(id uint32, opcode uint16, body []byte, fds ...int) error {
	size := 8 + len(body)
	for size%4 != 0 {
		body = append(body, 0)
		size++
	}
	msg := make([]byte, 8, size)
	binary.LittleEndian.PutUint32(msg[0:], id)
	binary.LittleEndian.PutUint16(msg[4:], opcode)
	binary.LittleEndian.PutUint16(msg[6:], uint16(size))
	msg = append(msg, body...)
	if len(fds) > 0 {
		oob := unixRights(fds...)
		_, _, err := c.conn.WriteMsgUnix(msg, oob, nil)
		return err
	}
	_, err := c.conn.Write(msg)
	return err
}

func (c *wlConn) parse() error {
	for len(c.buf) >= 8 {
		size := int(binary.LittleEndian.Uint16(c.buf[6:]))
		if size < 8 || size%4 != 0 {
			return fmt.Errorf("invalid Wayland message size %d", size)
		}
		if len(c.buf) < size {
			return nil
		}
		id := binary.LittleEndian.Uint32(c.buf[0:])
		opcode := binary.LittleEndian.Uint16(c.buf[4:])
		body := c.buf[8:size]
		c.buf = c.buf[size:]
		if h, ok := c.objs[id]; ok && h != nil {
			r := &wireReader{b: body}
			h(opcode, r)
			if c.fatal != nil {
				return c.fatal
			}
		}
	}
	return nil
}

// dispatchPending reads and handles the Wayland events that are already
// available, without waiting. It uses a raw non-blocking read: a net.UnixConn
// read with an expired deadline returns immediately without reading, which
// would leave buffer-release and error events unhandled until the socket
// breaks.
func (c *wlConn) dispatchPending() error {
	rc, err := c.conn.SyscallConn()
	if err != nil {
		return err
	}
	var rerr error
	cerr := rc.Control(func(fd uintptr) {
		var buf [8192]byte
		for {
			n, err := unix.Read(int(fd), buf[:])
			if err == unix.EINTR {
				continue
			}
			if err == unix.EAGAIN || err == unix.EWOULDBLOCK {
				return
			}
			if err != nil {
				rerr = err
				return
			}
			if n == 0 {
				rerr = errors.New("Wayland connection closed")
				return
			}
			c.buf = append(c.buf, buf[:n]...)
			if perr := c.parse(); perr != nil {
				rerr = perr
				return
			}
		}
	})
	if cerr != nil {
		return cerr
	}
	return rerr
}

func (c *wlConn) waitUntil(cond func() bool, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for !cond() {
		if c.fatal != nil {
			return c.fatal
		}
		if !time.Now().Before(deadline) {
			return fmt.Errorf("Wayland request timed out")
		}
		if err := c.dispatchPending(); err != nil {
			return err
		}
		if !cond() {
			time.Sleep(2 * time.Millisecond)
		}
	}
	return c.fatal
}

func (c *wlConn) sync() error {
	done := false
	id := c.newObj(func(opcode uint16, r *wireReader) {
		if opcode == 0 {
			done = true
		}
	})
	// wl_display.sync(callback)
	if err := c.send(1, 0, new(wireBuf).u32(id).b); err != nil {
		return err
	}
	return c.waitUntil(func() bool { return done }, 3*time.Second)
}

func (c *wlConn) close() {
	if c.conn != nil {
		c.conn.Close()
	}
}
