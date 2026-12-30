//go:build linux

package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"catcursor/internal/cat"
	"github.com/godbus/dbus/v5"
)

// portalShortcuts binds the show/hide shortcut through the standard XDG
// GlobalShortcuts portal on Wayland desktops that expose it. On Deepin the
// DDE Keybinding1 service is used instead (see dde_shortcut.go).
type portalShortcuts struct {
	mu     sync.Mutex
	text   string
	hit    bool
	cancel chan struct{}
}

type portalShortcut struct {
	ID      string
	Options map[string]dbus.Variant
}

var portalToken atomic.Uint64

func newPortalShortcuts() *portalShortcuts { return &portalShortcuts{} }

func (p *portalShortcuts) take() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	hit := p.hit
	p.hit = false
	return hit
}

func (p *portalShortcuts) set(text string) {
	p.mu.Lock()
	if p.text == text {
		p.mu.Unlock()
		return
	}
	p.text = text
	if p.cancel != nil {
		close(p.cancel)
	}
	cancel := make(chan struct{})
	p.cancel = cancel
	p.mu.Unlock()
	if text == "" {
		return
	}
	go p.bind(text, cancel)
}

func (p *portalShortcuts) close() {
	p.mu.Lock()
	if p.cancel != nil {
		close(p.cancel)
		p.cancel = nil
	}
	p.mu.Unlock()
}

func portalRequest(conn *dbus.Conn, call func() *dbus.Call, timeout time.Duration) (dbus.ObjectPath, map[string]dbus.Variant, error) {
	sigCh := make(chan *dbus.Signal, 32)
	conn.Signal(sigCh)
	defer conn.RemoveSignal(sigCh)
	_ = conn.AddMatchSignal(
		dbus.WithMatchInterface("org.freedesktop.portal.Request"),
		dbus.WithMatchMember("Response"),
	)
	defer conn.RemoveMatchSignal(
		dbus.WithMatchInterface("org.freedesktop.portal.Request"),
		dbus.WithMatchMember("Response"),
	)
	result := call()
	if result.Err != nil {
		return "", nil, result.Err
	}
	var handle dbus.ObjectPath
	if err := result.Store(&handle); err != nil {
		return "", nil, err
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	for {
		select {
		case sig := <-sigCh:
			if sig == nil || sig.Name != "org.freedesktop.portal.Request.Response" || sig.Path != handle {
				continue
			}
			if len(sig.Body) < 2 {
				return handle, nil, fmt.Errorf("empty portal response")
			}
			code, _ := sig.Body[0].(uint32)
			results, _ := sig.Body[1].(map[string]dbus.Variant)
			if code != 0 {
				return handle, results, fmt.Errorf("portal request refused (%d)", code)
			}
			return handle, results, nil
		case <-timer.C:
			return handle, nil, fmt.Errorf("portal request timed out")
		}
	}
}

func portalSessionHandle(results map[string]dbus.Variant) (dbus.ObjectPath, error) {
	v, ok := results["session_handle"]
	if !ok {
		return "", fmt.Errorf("portal response has no session_handle")
	}
	switch h := v.Value().(type) {
	case string:
		return dbus.ObjectPath(h), nil
	case dbus.ObjectPath:
		return h, nil
	default:
		return "", fmt.Errorf("unexpected session_handle type %T", v.Value())
	}
}

func (p *portalShortcuts) bind(text string, cancel chan struct{}) {
	shortcut, ok := cat.ParseShortcut(text)
	if !ok {
		logError("shortcut: unsupported shortcut %q", text)
		return
	}
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		logError("shortcut: session bus unavailable: %v", err)
		return
	}
	defer conn.Close()
	owner := false
	if err := conn.BusObject().Call("org.freedesktop.DBus.NameHasOwner", 0, "org.freedesktop.portal.Desktop").Store(&owner); err != nil || !owner {
		logError("shortcut: GlobalShortcuts portal is not available")
		return
	}
	token := fmt.Sprintf("animals_cursor_%d", portalToken.Add(1))
	_, results, err := portalRequest(conn, func() *dbus.Call {
		obj := conn.Object("org.freedesktop.portal.Desktop", "/org/freedesktop/portal/desktop")
		return obj.Call("org.freedesktop.portal.GlobalShortcuts.CreateSession", 0, map[string]dbus.Variant{
			"handle_token":         dbus.MakeVariant(token + "_create"),
			"session_handle_token": dbus.MakeVariant(token),
		})
	}, 15*time.Second)
	if err != nil {
		logError("shortcut: cannot create portal session: %v", err)
		return
	}
	session, err := portalSessionHandle(results)
	if err != nil {
		logError("shortcut: %v", err)
		return
	}
	bindToken := token + "_bind"
	_, _, err = portalRequest(conn, func() *dbus.Call {
		obj := conn.Object("org.freedesktop.portal.Desktop", "/org/freedesktop/portal/desktop")
		return obj.Call("org.freedesktop.portal.GlobalShortcuts.BindShortcuts", 0,
			session,
			[]portalShortcut{{
				ID: "toggle",
				Options: map[string]dbus.Variant{
					"description":       dbus.MakeVariant("Show or hide Animals cursor"),
					"preferred_trigger": dbus.MakeVariant(shortcut.PortalTrigger()),
				},
			}},
			"",
			map[string]dbus.Variant{"handle_token": dbus.MakeVariant(bindToken)},
		)
	}, 30*time.Second)
	if err != nil {
		logError("shortcut: cannot bind portal shortcut %q: %v", text, err)
		_ = conn.Object("org.freedesktop.portal.Desktop", session).Call("org.freedesktop.portal.Session.Close", 0).Err
		return
	}
	select {
	case <-cancel:
		_ = conn.Object("org.freedesktop.portal.Desktop", session).Call("org.freedesktop.portal.Session.Close", 0).Err
		return
	default:
	}
	sigCh := make(chan *dbus.Signal, 16)
	conn.Signal(sigCh)
	defer conn.RemoveSignal(sigCh)
	_ = conn.AddMatchSignal(
		dbus.WithMatchInterface("org.freedesktop.portal.GlobalShortcuts"),
		dbus.WithMatchMember("Activated"),
	)
	defer conn.RemoveMatchSignal(
		dbus.WithMatchInterface("org.freedesktop.portal.GlobalShortcuts"),
		dbus.WithMatchMember("Activated"),
	)
	for {
		select {
		case <-cancel:
			_ = conn.Object("org.freedesktop.portal.Desktop", session).Call("org.freedesktop.portal.Session.Close", 0).Err
			return
		case sig := <-sigCh:
			if sig == nil || sig.Name != "org.freedesktop.portal.GlobalShortcuts.Activated" || len(sig.Body) < 2 {
				continue
			}
			if fmt.Sprint(sig.Body[0]) != string(session) {
				continue
			}
			id, _ := sig.Body[1].(string)
			if id == "toggle" {
				p.mu.Lock()
				p.hit = true
				p.mu.Unlock()
			}
		}
	}
}
