package computer

import (
	"fmt"
	"strconv"
	"strings"
)

func chord(value string) ([]string, error) {
	keys := strings.Split(strings.ToLower(value), "+")
	if len(keys) > 5 {
		return nil, fmt.Errorf("use one key with up to four modifiers")
	}
	seen := map[string]bool{}
	for i, raw := range keys {
		key := strings.TrimSpace(raw)
		switch key {
		case "control":
			key = "ctrl"
		case "cmd", "command", "super", "win":
			key = "meta"
		case "left", "right", "up", "down":
			key = "arrow" + key
		case "esc":
			key = "escape"
		case "return":
			key = "enter"
		}
		modifier := key == "ctrl" || key == "shift" || key == "alt" || key == "meta"
		if seen[key] || i < len(keys)-1 && !modifier || !modifier && !namedKey(key) {
			return nil, fmt.Errorf("unknown key or invalid chord %q", value)
		}
		seen[key], keys[i] = true, key
	}
	return keys, nil
}

func namedKey(key string) bool {
	if len(key) == 1 && (key[0] >= 'a' && key[0] <= 'z' || key[0] >= '0' && key[0] <= '9') {
		return true
	}
	if suffix, ok := strings.CutPrefix(key, "f"); ok {
		n, err := strconv.Atoi(suffix)
		return err == nil && n >= 1 && n <= 12 && suffix == strconv.Itoa(n)
	}
	switch key {
	case "enter", "escape", "tab", "space", "backspace", "delete", "home", "end", "pageup", "pagedown",
		"arrowleft", "arrowright", "arrowup", "arrowdown":
		return true
	}
	return false
}
