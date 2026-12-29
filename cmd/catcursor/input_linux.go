//go:build linux

package main

// Scroll reader for mouse wheels and two-finger touchpad scrolling.
//
// Reading the mouse and touchpad event devices directly gives wheel and
// two-finger scroll events even when the companion window has no input focus.
// The Deepin package installs a udev rule that grants the active local user
// access to these devices with TAG+="uaccess"; keyboards are not included.
// When the devices are not readable the reader stays idle and the companion
// works normally.

import (
	"encoding/binary"
	"path/filepath"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

var inputWarn, inputNone sync.Once

const (
	evSyn = 0
	evAbs = 3
	evRel = 2

	relWheel = 8

	absMTTouchingID = 0x39
	absMTPositionY  = 0x36
	absMTSlot       = 0x2f

	synReport = 0

	inputEventSize = 24
	maxSlots       = 10
	touchStep      = 100.0
)

type inputEvent struct {
	Type  uint16
	Code  uint16
	Value int32
}

type inputDevice struct {
	path     string
	fd       int
	touchpad bool
	curSlot  int
	sy       [maxSlots]int
	active   [maxSlots]bool
	count    int
	prevY    float64
	accum    float64
	last     time.Time
}

// handleEvent processes one evdev event and returns the wheel steps to emit.
// It is separate from the device loop so it can be tested without hardware.
func (d *inputDevice) handleEvent(ev inputEvent, now time.Time) int {
	switch {
	case ev.Type == evRel && ev.Code == relWheel && ev.Value != 0:
		return int(ev.Value)
	case d.touchpad && ev.Type == evAbs:
		switch ev.Code {
		case absMTSlot:
			if ev.Value >= 0 && ev.Value < maxSlots {
				d.curSlot = int(ev.Value)
			}
		case absMTTouchingID:
			d.active[d.curSlot] = ev.Value >= 0
		case absMTPositionY:
			d.sy[d.curSlot] = int(ev.Value)
		}
	case d.touchpad && ev.Type == evSyn && ev.Code == synReport:
		if now.Sub(d.last) > 350*time.Millisecond {
			d.count = 0
			d.accum = 0
		}
		count, y := 0, 0.0
		for s := 0; s < maxSlots; s++ {
			if d.active[s] {
				count++
				y += float64(d.sy[s])
			}
		}
		if count > 0 {
			y /= float64(count)
		}
		steps := 0
		if count == 2 && d.count == 2 {
			d.accum += y - d.prevY
			for d.accum >= touchStep {
				steps++
				d.accum -= touchStep
			}
			for d.accum <= -touchStep {
				steps--
				d.accum += touchStep
			}
		}
		if count != 2 {
			d.accum = 0
		}
		d.count = count
		d.prevY = y
		d.last = now
		return steps
	}
	return 0
}

func ioctlBits(fd int, ev int, bits []byte) bool {
	// EVIOCGBIT(ev, len) = _IOC(_IOC_READ, 'E', 0x20 + ev, len)
	req := uintptr(2<<30 | (len(bits) << 16) | (0x45 << 8) | (0x20 + ev))
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), req, uintptr(unsafe.Pointer(&bits[0])))
	return errno == 0
}

func hasBit(bits []byte, n int) bool {
	i := n / 8
	return i < len(bits) && bits[i]&(1<<uint(n%8)) != 0
}

func openInputDevice(path string) *inputDevice {
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil
	}
	rel := make([]byte, 2)
	abs := make([]byte, 8)
	hasWheel := ioctlBits(fd, evRel, rel) && hasBit(rel, relWheel)
	hasTouch := ioctlBits(fd, evAbs, abs) &&
		hasBit(abs, absMTPositionY) && hasBit(abs, absMTTouchingID)
	if !hasWheel && !hasTouch {
		_ = unix.Close(fd)
		return nil
	}
	return &inputDevice{
		path: path, fd: fd, touchpad: hasTouch && !hasWheel, last: time.Now(),
	}
}

func scanInputDevices(existing []*inputDevice) []*inputDevice {
	seen := map[string]bool{}
	for _, d := range existing {
		seen[d.path] = true
	}
	matches, _ := filepath.Glob("/dev/input/event*")
	for _, path := range matches {
		if seen[path] {
			continue
		}
		if d := openInputDevice(path); d != nil {
			existing = append(existing, d)
			seen[path] = true
		}
	}
	return existing
}

// startInputReader returns a channel of scroll steps (positive = wheel up or
// two fingers moving down, negative = the other way). It never blocks the
// application and stops producing if no device can be opened.
func startInputReader() <-chan int {
	out := make(chan int, 32)
	go func() {
		var devs []*inputDevice
		for {
			devs = scanInputDevices(devs)
			if len(devs) == 0 {
				inputNone.Do(func() {
					logError("input: no readable mouse or touchpad device; scroll reaction is off until one is available")
				})
				time.Sleep(2 * time.Second)
				continue
			}
			pfds := make([]unix.PollFd, len(devs))
			for i, d := range devs {
				pfds[i] = unix.PollFd{Fd: int32(d.fd), Events: unix.POLLIN}
			}
			// Periodically rescan to catch newly plugged devices.
			_, err := unix.Poll(pfds, 2000)
			if err != nil {
				if err == unix.EINTR {
					continue
				}
				inputWarn.Do(func() { logError("input: poll failed: %v", err) })
				time.Sleep(time.Second)
				continue
			}
			for i := len(devs) - 1; i >= 0; i-- {
				rev := pfds[i].Revents
				if rev == 0 {
					continue
				}
				dead := rev&(unix.POLLERR|unix.POLLHUP|unix.POLLNVAL) != 0
				var buf [inputEventSize * 64]byte
				n := 0
				if rev&unix.POLLIN != 0 {
					n, err = unix.Read(devs[i].fd, buf[:])
					if err != nil && (err == unix.EINTR || err == unix.EAGAIN) {
						continue
					}
				}
				now := time.Now()
				for k := 0; k+inputEventSize <= n; k += inputEventSize {
					ev := inputEvent{
						Type:  binary.LittleEndian.Uint16(buf[k+16:]),
						Code:  binary.LittleEndian.Uint16(buf[k+18:]),
						Value: int32(binary.LittleEndian.Uint32(buf[k+20:])),
					}
					if steps := devs[i].handleEvent(ev, now); steps != 0 {
						select {
						case out <- steps:
						default:
						}
					}
				}
				if dead || n <= 0 {
					_ = unix.Close(devs[i].fd)
					devs = append(devs[:i], devs[i+1:]...)
				}
			}
		}
	}()
	return out
}
