//go:build linux

package main

import (
	"os"
	"strings"

	"github.com/godbus/dbus/v5"
)

// portalDark reads the XDG desktop appearance preference. It returns false
// when no portal or no preference is available.
func portalDark() bool {
	conn, err := dbus.SessionBus()
	if err != nil {
		return false
	}
	obj := conn.Object("org.freedesktop.portal.Desktop", "/org/freedesktop/portal/desktop")
	var v dbus.Variant
	if err := obj.Call("org.freedesktop.portal.Settings.Read", 0, "org.freedesktop.appearance", "color-scheme").Store(&v); err != nil {
		return false
	}
	switch n := v.Value().(type) {
	case uint32:
		return n == 1
	case int32:
		return n == 1
	case uint64:
		return n == 1
	case int64:
		return n == 1
	}
	return false
}

func systemDark() bool {
	if portalDark() {
		return true
	}
	if strings.Contains(strings.ToLower(os.Getenv("GTK_THEME")), "dark") {
		return true
	}
	return strings.Contains(os.Getenv("COLORFGBG"), ";0")
}
