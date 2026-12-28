//go:build linux

package main

import (
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"

	"github.com/jezek/xgb"
)

// openX11 connects to the X display. On a Wayland desktop, Treeland runs
// XWayland as the dde user: the socket file in /tmp/.X11-unix is not writable
// by the desktop user, so a normal connect gets EACCES. XWayland also listens
// on an abstract Unix socket with the same name; that one has no file
// permissions, and the cookie in XAUTHORITY still authenticates the client.
func openX11() (*xgb.Conn, error) {
	c, err := xgb.NewConn()
	if err == nil {
		return c, nil
	}
	if conn, hexCookie, ok := dialAbstractX11(); ok {
		xc, err2 := xgb.NewConnNetWithCookieHex(conn, hexCookie)
		if err2 == nil {
			return xc, nil
		}
		_ = conn.Close()
	}
	return nil, err
}

func dialAbstractX11() (net.Conn, string, bool) {
	display := os.Getenv("DISPLAY")
	if display == "" {
		return nil, "", false
	}
	colon := strings.LastIndex(display, ":")
	if colon < 0 {
		return nil, "", false
	}
	host := display[:colon]
	if host != "" && host != "unix" {
		return nil, "", false
	}
	num := display[colon+1:]
	if dot := strings.IndexByte(num, '.'); dot >= 0 {
		num = num[:dot]
	}
	if _, err := strconv.Atoi(num); err != nil {
		return nil, "", false
	}
	conn, err := net.Dial("unix", "@/tmp/.X11-unix/X"+num)
	if err != nil {
		return nil, "", false
	}
	cookie, err := readXauthCookie(num)
	if err != nil {
		_ = conn.Close()
		return nil, "", false
	}
	return conn, cookie, true
}

// readXauthCookie reads the MIT-MAGIC-COOKIE-1 for display number num from
// $XAUTHORITY (or ~/.Xauthority). It returns 32 hex characters.
func readXauthCookie(num string) (string, error) {
	path := os.Getenv("XAUTHORITY")
	if path == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		path = home + "/.Xauthority"
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	const familyLocal = 256
	const familyWild = 65535
	hostname, _ := os.Hostname()
	off := 0
	readField := func() ([]byte, error) {
		if off+2 > len(data) {
			return nil, errors.New("short xauthority entry")
		}
		n := int(binary.BigEndian.Uint16(data[off:]))
		off += 2
		if off+n > len(data) {
			return nil, errors.New("short xauthority entry")
		}
		b := data[off : off+n]
		off += n
		return b, nil
	}
	for off < len(data) {
		if off+2 > len(data) {
			break
		}
		family := binary.BigEndian.Uint16(data[off:])
		off += 2
		addr, err := readField()
		if err != nil {
			break
		}
		number, err := readField()
		if err != nil {
			break
		}
		name, err := readField()
		if err != nil {
			break
		}
		cookie, err := readField()
		if err != nil {
			break
		}
		if string(name) != "MIT-MAGIC-COOKIE-1" || string(number) != num {
			continue
		}
		if family != familyWild && family != familyLocal {
			continue
		}
		if family == familyLocal && len(addr) != 0 && string(addr) != hostname {
			continue
		}
		if len(cookie) != 16 {
			return "", fmt.Errorf("bad X cookie length %d", len(cookie))
		}
		return hex.EncodeToString(cookie), nil
	}
	return "", errors.New("no Xauthority cookie for display :" + num)
}
