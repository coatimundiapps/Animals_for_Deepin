package cat

import "strings"

// Shortcut is a parsed global keyboard shortcut, for example Ctrl+Alt+C.
type Shortcut struct {
	Key                    string
	Ctrl, Alt, Shift, Meta bool
}

// ParseShortcut accepts the portable text form written by Qt key editors,
// such as "Ctrl+Alt+C" or "Meta+Shift+F5". It requires Ctrl, Alt or Meta so a
// plain typing key is never grabbed globally.
func ParseShortcut(text string) (Shortcut, bool) {
	text = strings.TrimSpace(text)
	if text == "" {
		return Shortcut{}, false
	}
	parts := strings.Split(text, "+")
	if len(parts) < 2 {
		return Shortcut{}, false
	}
	var s Shortcut
	for _, raw := range parts[:len(parts)-1] {
		switch strings.ToLower(strings.TrimSpace(raw)) {
		case "ctrl", "control":
			s.Ctrl = true
		case "alt", "option":
			s.Alt = true
		case "shift":
			s.Shift = true
		case "meta", "super", "win", "logo":
			s.Meta = true
		default:
			return Shortcut{}, false
		}
	}
	if !s.Ctrl && !s.Alt && !s.Meta {
		return Shortcut{}, false
	}
	key := strings.ToUpper(strings.TrimSpace(parts[len(parts)-1]))
	switch key {
	case "SPACE", "TAB", "RETURN", "ENTER", "ESC", "ESCAPE", "BACKSPACE",
		"DELETE", "DEL", "HOME", "END", "PAGEUP", "PGUP", "PAGEDOWN", "PGDN",
		"UP", "DOWN", "LEFT", "RIGHT", "INSERT":
		switch key {
		case "ENTER":
			key = "RETURN"
		case "ESCAPE":
			key = "ESC"
		case "DEL":
			key = "DELETE"
		case "PGUP":
			key = "PAGEUP"
		case "PGDN":
			key = "PAGEDOWN"
		}
	default:
		if len(key) == 1 && (key[0] >= 'A' && key[0] <= 'Z' || key[0] >= '0' && key[0] <= '9') {
			// one printable key
		} else if len(key) >= 2 && key[0] == 'F' {
			n := 0
			for _, r := range key[1:] {
				if r < '0' || r > '9' {
					return Shortcut{}, false
				}
				n = n*10 + int(r-'0')
			}
			if n < 1 || n > 24 {
				return Shortcut{}, false
			}
		} else {
			return Shortcut{}, false
		}
	}
	s.Key = key
	return s, true
}

// ValidShortcut accepts an empty value (no shortcut) or a supported shortcut.
func ValidShortcut(text string) bool {
	if strings.TrimSpace(text) == "" {
		return true
	}
	_, ok := ParseShortcut(text)
	return ok
}

// String returns the canonical portable text of a parsed shortcut.
func (s Shortcut) String() string {
	var parts []string
	if s.Ctrl {
		parts = append(parts, "Ctrl")
	}
	if s.Alt {
		parts = append(parts, "Alt")
	}
	if s.Shift {
		parts = append(parts, "Shift")
	}
	if s.Meta {
		parts = append(parts, "Meta")
	}
	parts = append(parts, s.Key)
	return strings.Join(parts, "+")
}

// PortalTrigger returns the trigger text used by the XDG GlobalShortcuts
// portal: upper-case modifier names and a lower-case single key.
func (s Shortcut) PortalTrigger() string {
	var parts []string
	if s.Ctrl {
		parts = append(parts, "CTRL")
	}
	if s.Alt {
		parts = append(parts, "ALT")
	}
	if s.Shift {
		parts = append(parts, "SHIFT")
	}
	if s.Meta {
		parts = append(parts, "LOGO")
	}
	key := s.Key
	if len(key) == 1 {
		key = strings.ToLower(key)
	}
	parts = append(parts, key)
	return strings.Join(parts, "+")
}

// DDETrigger returns the hotkey text used by Deepin's Keybinding1 service.
func (s Shortcut) DDETrigger() string {
	var parts []string
	if s.Ctrl {
		parts = append(parts, "<Control>")
	}
	if s.Alt {
		parts = append(parts, "<Alt>")
	}
	if s.Shift {
		parts = append(parts, "<Shift>")
	}
	if s.Meta {
		parts = append(parts, "<Super>")
	}
	key := s.Key
	switch key {
	case "SPACE":
		key = "space"
	case "TAB":
		key = "Tab"
	case "RETURN":
		key = "Return"
	case "ESC":
		key = "Escape"
	case "BACKSPACE":
		key = "BackSpace"
	case "DELETE":
		key = "Delete"
	case "HOME", "END", "INSERT":
		key = strings.ToUpper(key[:1]) + strings.ToLower(key[1:])
	case "PAGEUP":
		key = "Page_Up"
	case "PAGEDOWN":
		key = "Page_Down"
	case "UP", "DOWN", "LEFT", "RIGHT":
		key = strings.ToUpper(key[:1]) + strings.ToLower(key[1:])
	}
	parts = append(parts, key)
	return strings.Join(parts, "")
}
