package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestErrorLogWritesDiagnosticLine(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	logError("sound: test failure %d", 7)
	data, err := os.ReadFile(filepath.Join(dir, "cat-cursor-desktop", "error.log"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "sound: test failure 7") {
		t.Fatalf("missing message in %q", data)
	}
	if st, err := os.Stat(filepath.Join(dir, "cat-cursor-desktop", "error.log")); err != nil || st.Mode().Perm() != 0600 {
		t.Fatalf("unexpected log mode: %v %v", st, err)
	}
}
