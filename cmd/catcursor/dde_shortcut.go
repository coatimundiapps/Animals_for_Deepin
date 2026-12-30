//go:build linux

package main

import (
	"sync"
	"time"

	"catcursor/internal/cat"
	"github.com/godbus/dbus/v5"
)

const (
	ddeKeybindingDest  = "org.deepin.dde.Keybinding1"
	ddeKeybindingPath  = "/org/deepin/dde/Keybinding1"
	ddeKeybindingIface = "org.deepin.dde.Keybinding1"
	ddeShortcutName    = "Animals cursor for Deepin"
)

// globalShortcuts is the common interface of the Wayland shortcut backends.
type globalShortcuts interface {
	set(string)
	take() bool
	close()
}

// ddeShortcuts registers a temporary custom shortcut with Deepin's Keybinding1
// service. The service owns Treeland's shortcut manager, so this also works
// on a native Wayland session. The shortcut is removed on close or when the
// shortcut changes.
type ddeShortcuts struct {
	mu     sync.Mutex
	text   string
	hit    bool
	closed bool
	cmds   chan string
	done   chan struct{}
}

func newDDEShortcuts() *ddeShortcuts {
	d := &ddeShortcuts{cmds: make(chan string, 16), done: make(chan struct{})}
	go d.loop()
	return d
}

func (d *ddeShortcuts) set(text string) {
	d.mu.Lock()
	if d.closed || d.text == text {
		d.mu.Unlock()
		return
	}
	d.text = text
	d.mu.Unlock()
	select {
	case d.cmds <- text:
	default:
		// Drop intermediate changes; tick calls set again with the latest value.
	}
}

func (d *ddeShortcuts) take() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	hit := d.hit
	d.hit = false
	return hit
}

func (d *ddeShortcuts) close() {
	d.mu.Lock()
	if d.closed {
		d.mu.Unlock()
		return
	}
	d.closed = true
	close(d.cmds)
	d.mu.Unlock()
	select {
	case <-d.done:
	case <-time.After(2 * time.Second):
	}
}

func (d *ddeShortcuts) loop() {
	defer close(d.done)
	var conn *dbus.Conn
	var sigCh chan *dbus.Signal
	var id string
	remove := func() {
		if conn == nil || id == "" {
			id = ""
			return
		}
		var ok bool
		err := conn.Object(ddeKeybindingDest, ddeKeybindingPath).Call(ddeKeybindingIface+".DeleteCustomShortcut", 0, id).Store(&ok)
		if err != nil || !ok {
			logError("shortcut: cannot remove DDE shortcut %s: %v", id, err)
		}
		id = ""
	}
	defer func() {
		remove()
		if conn != nil {
			conn.Close()
		}
	}()
	for {
		select {
		case text, ok := <-d.cmds:
			if !ok {
				return
			}
			if text == "" {
				remove()
				continue
			}
			sc, valid := cat.ParseShortcut(text)
			if !valid {
				logError("shortcut: unsupported shortcut %q", text)
				continue
			}
			if conn == nil {
				var err error
				conn, err = dbus.ConnectSessionBus()
				if err != nil {
					logError("shortcut: session bus unavailable: %v", err)
					conn = nil
					continue
				}
				sigCh = make(chan *dbus.Signal, 16)
				conn.Signal(sigCh)
				if err := conn.AddMatchSignal(
					dbus.WithMatchInterface(ddeKeybindingIface),
					dbus.WithMatchMember("ShortcutActivated"),
				); err != nil {
					logError("shortcut: cannot listen to DDE shortcuts: %v", err)
					conn.RemoveSignal(sigCh)
					conn.Close()
					conn, sigCh = nil, nil
					continue
				}
			}
			var owner bool
			if err := conn.BusObject().Call("org.freedesktop.DBus.NameHasOwner", 0, ddeKeybindingDest).Store(&owner); err != nil || !owner {
				logError("shortcut: DDE keybinding service is not available")
				_ = conn.RemoveMatchSignal(dbus.WithMatchInterface(ddeKeybindingIface), dbus.WithMatchMember("ShortcutActivated"))
				conn.RemoveSignal(sigCh)
				conn.Close()
				conn, sigCh = nil, nil
				continue
			}
			remove()
			var newID string
			err := conn.Object(ddeKeybindingDest, ddeKeybindingPath).Call(ddeKeybindingIface+".AddCustomShortcut", 0,
				ddeShortcutName, "true", sc.DDETrigger()).Store(&newID)
			if err != nil || newID == "" {
				logError("shortcut: cannot register %q with DDE: %v", text, err)
				continue
			}
			id = newID
			logError("shortcut: registered %q with DDE keybinding service", text)
		case sig := <-sigCh:
			if sig == nil || sig.Name != ddeKeybindingIface+".ShortcutActivated" || len(sig.Body) < 1 || id == "" {
				continue
			}
			if got, ok := sig.Body[0].(string); ok && got == id {
				d.mu.Lock()
				d.hit = true
				d.mu.Unlock()
			}
		}
	}
}

var _ globalShortcuts = (*ddeShortcuts)(nil)

func chooseWaylandShortcuts() globalShortcuts {
	if conn, err := dbus.SessionBus(); err == nil {
		var owner bool
		err = conn.BusObject().Call("org.freedesktop.DBus.NameHasOwner", 0, ddeKeybindingDest).Store(&owner)
		if err == nil && owner {
			return newDDEShortcuts()
		}
	}
	return newPortalShortcuts()
}
