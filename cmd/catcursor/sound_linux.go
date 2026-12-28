//go:build linux

package main

import (
	"encoding/binary"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
)

// Sounds are short, soft tones synthesized in memory and written once to the
// runtime directory. Playback uses the first available desktop audio player.
var soundPlayers = []struct {
	name string
	args func(path string) []string
}{
	{"pw-play", func(p string) []string { return []string{p} }},
	{"paplay", func(p string) []string { return []string{p} }},
	{"aplay", func(p string) []string { return []string{"-q", p} }},
}

func soundPlayer() (string, func(string) []string, bool) {
	for _, p := range soundPlayers {
		if bin, err := exec.LookPath(p.name); err == nil {
			return bin, p.args, true
		}
	}
	return "", nil, false
}

func wavTone(tones []struct{ hz, ms float64 }) []byte {
	const rate = 22050
	var samples []int16
	for _, t := range tones {
		n := int(rate * t.ms / 1000)
		for i := 0; i < n; i++ {
			u := float64(i) / float64(n)
			// Fast attack, smooth decay: a quiet, short note.
			env := math.Min(1, u*12) * math.Pow(1-u, 2.2)
			v := math.Sin(2*math.Pi*t.hz*float64(i)/rate) * env * 0.22
			samples = append(samples, int16(v*32767))
		}
	}
	data := make([]byte, 0, 44+len(samples)*2)
	data = append(data, "RIFF"...)
	data = binary.LittleEndian.AppendUint32(data, uint32(36+len(samples)*2))
	data = append(data, "WAVEfmt "...)
	data = binary.LittleEndian.AppendUint32(data, 16)
	data = binary.LittleEndian.AppendUint16(data, 1) // PCM
	data = binary.LittleEndian.AppendUint16(data, 1) // mono
	data = binary.LittleEndian.AppendUint32(data, rate)
	data = binary.LittleEndian.AppendUint32(data, rate*2)
	data = binary.LittleEndian.AppendUint16(data, 2)
	data = binary.LittleEndian.AppendUint16(data, 16)
	data = append(data, "data"...)
	data = binary.LittleEndian.AppendUint32(data, uint32(len(samples)*2))
	for _, s := range samples {
		data = binary.LittleEndian.AppendUint16(data, uint16(s))
	}
	return data
}

var soundFiles = map[string][]struct{ hz, ms float64 }{
	"tap":  {{760, 55}, {1040, 45}},
	"toy":  {{620, 90}, {0, 25}, {830, 140}},
	"nap":  {{440, 110}, {330, 150}},
	"purr": {{220, 120}, {260, 120}, {210, 150}},
}

func soundPath(name string) string {
	notes, ok := soundFiles[name]
	if !ok {
		return ""
	}
	dir := filepath.Join(runtimeDir(), "sounds")
	path := filepath.Join(dir, name+".wav")
	if _, err := os.Stat(path); err == nil {
		return path
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return ""
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, wavTone(notes), 0600); err != nil {
		return ""
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return ""
	}
	return path
}

var soundMu sync.Mutex

// playSound starts one quiet sound and returns at once.
func (a *app) playSound(name string) {
	if !a.settings.Sounds {
		return
	}
	// Keep clicks from stacking many players in a few milliseconds.
	soundMu.Lock()
	if time.Since(a.lastSound) < 80*time.Millisecond {
		soundMu.Unlock()
		return
	}
	a.lastSound = time.Now()
	soundMu.Unlock()

	bin, args, ok := soundPlayer()
	if !ok {
		return
	}
	path := soundPath(name)
	if path == "" {
		return
	}
	cmd := exec.Command(bin, args(path)...)
	if err := cmd.Start(); err != nil {
		return
	}
	go func(c *exec.Cmd) {
		_ = c.Wait()
	}(cmd)
}
