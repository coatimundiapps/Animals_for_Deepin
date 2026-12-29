//go:build linux

package main

import (
	"encoding/json"
	"fmt"
	"image"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"catcursor/internal/cat"
)

var (
	settingsProcess *exec.Cmd
	lastReload      time.Time
	lastFrame       time.Time
)

type previewRequest struct {
	On      bool    `json:"on"`
	W       int     `json:"w"`
	H       int     `json:"h"`
	X       int     `json:"x"`
	Y       int     `json:"y"`
	Buttons uint8   `json:"buttons"`
	Scale   float64 `json:"scale"`
	Seq     int     `json:"seq"`
}

type previewMeta struct {
	W   int `json:"w"`
	H   int `json:"h"`
	Seq int `json:"seq"`
}

// runtimeDir is shared with settings_qt.py for the live preview frames.
func runtimeDir() string {
	base := os.Getenv("XDG_RUNTIME_DIR")
	if base == "" {
		base = os.TempDir()
	}
	dir := filepath.Join(base, fmt.Sprintf("cat-cursor-%d", os.Getuid()))
	_ = os.MkdirAll(dir, 0700)
	return dir
}

func settingsScript() string {
	var candidates []string
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(dir, "settings", "settings_qt.py"),
			filepath.Join(dir, "..", "settings", "settings_qt.py"))
	}
	if wd, err := os.Getwd(); err == nil {
		candidates = append(candidates, filepath.Join(wd, "settings", "settings_qt.py"))
	}
	candidates = append(candidates, "/usr/share/animals-cursor/settings/settings_qt.py")
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			if abs, err := filepath.Abs(c); err == nil {
				return abs
			}
			return c
		}
	}
	return ""
}

// launchSettings starts the Qt 6 settings window as a separate process.
func (a *app) launchSettings() {
	if settingsProcess != nil {
		return
	}
	script := settingsScript()
	if script == "" {
		logError("settings: settings/settings_qt.py was not found")
		fmt.Fprintln(os.Stderr, title+" settings: settings/settings_qt.py was not found")
		return
	}
	cmd := exec.Command("python3", script, "--config", a.config)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		logError("settings: cannot start python3: %v", err)
		fmt.Fprintln(os.Stderr, title+" settings:", err)
		return
	}
	settingsProcess = cmd
	go func(c *exec.Cmd) {
		_ = c.Wait()
		if settingsProcess == c {
			settingsProcess = nil
		}
	}(cmd)
}

// platformTick runs in the overlay loop on Linux: it opens the Qt settings
// window, reloads preferences changed there and draws live preview frames.
func (a *app) platformTick(t *tray) {
	if a.openPanel {
		a.openPanel = false
		a.launchSettings()
	}
	if time.Since(lastReload) > 200*time.Millisecond {
		lastReload = time.Now()
		if a.config != "" {
			if data, err := os.ReadFile(a.config); err == nil {
				s := a.settings
				if json.Unmarshal(data, &s) == nil && s.Valid() && s != a.settings {
					a.settings = s
					a.follower = cat.Follower{}
					a.second = cat.Follower{}
					if a.refresh != nil {
						a.refresh()
					}
				}
			}
		}
	}
	a.pollSoundTest()
	a.previewTick()
}

func (a *app) previewTick() {
	if time.Since(lastFrame) < 25*time.Millisecond {
		return
	}
	dir := runtimeDir()
	reqPath := filepath.Join(dir, "preview-req.json")
	st, err := os.Stat(reqPath)
	if err != nil || time.Since(st.ModTime()) > time.Second {
		return
	}
	data, err := os.ReadFile(reqPath)
	if err != nil {
		return
	}
	var req previewRequest
	if json.Unmarshal(data, &req) != nil || !req.On || req.W < 16 || req.H < 16 || req.W > 2048 || req.H > 2048 {
		return
	}
	lastFrame = time.Now()
	img := a.preview.Draw(a.settings, image.Pt(req.W, req.H), image.Pt(req.X, req.Y), req.Buttons, req.Scale, time.Now())
	if img == nil {
		return
	}
	tmp := filepath.Join(dir, "frame.tmp")
	if os.WriteFile(tmp, img.Pix, 0600) != nil {
		return
	}
	if os.Rename(tmp, filepath.Join(dir, "frame.rgba")) != nil {
		return
	}
	meta, _ := json.Marshal(previewMeta{W: req.W, H: req.H, Seq: req.Seq})
	if os.WriteFile(filepath.Join(dir, "meta.tmp"), meta, 0600) == nil {
		_ = os.Rename(filepath.Join(dir, "meta.tmp"), filepath.Join(dir, "meta.json"))
	}
}
