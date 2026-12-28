//go:build linux

package main

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func TestReadXauthCookie(t *testing.T) {
	entry := func(family uint16, addr, num, name string, cookie []byte) []byte {
		var b []byte
		b = binary.BigEndian.AppendUint16(b, family)
		add := func(s []byte) {
			b = binary.BigEndian.AppendUint16(b, uint16(len(s)))
			b = append(b, s...)
		}
		add([]byte(addr))
		add([]byte(num))
		add([]byte(name))
		add(cookie)
		return b
	}
	cookie := []byte{0x01, 0x23, 0x45, 0x67, 0x89, 0xab, 0xcd, 0xef, 0x10, 0x32, 0x54, 0x76, 0x98, 0xba, 0xdc, 0xfe}
	host, _ := os.Hostname()
	data := entry(256, "otherhost", "1", "MIT-MAGIC-COOKIE-1", make([]byte, 16))
	data = append(data, entry(256, host, "1", "MIT-MAGIC-COOKIE-1", cookie)...)
	data = append(data, entry(256, host, "0", "MIT-MAGIC-COOKIE-1", make([]byte, 16))...)
	path := filepath.Join(t.TempDir(), "xauth")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XAUTHORITY", path)
	got, err := readXauthCookie("1")
	if err != nil {
		t.Fatal(err)
	}
	if want := "0123456789abcdef1032547698badcfe"; got != want {
		t.Fatalf("cookie = %s, want %s", got, want)
	}
	if _, err := readXauthCookie("2"); err == nil {
		t.Fatal("missing display cookie did not fail")
	}
}
