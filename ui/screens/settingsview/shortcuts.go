package settingsview

import (
	"github.com/xmhrnx/giode/v2"
)

var shortcutList = []struct{ keys, action string }{
	{"Mod+T", "New chat"},
	{"Mod+W", "Close tab"},
	{"Ctrl+Tab", "Next tab"},
	{"Ctrl+Shift+Tab", "Previous tab"},
	{"Mod+Shift+PageUp", "Move tab left"},
	{"Mod+Shift+PageDown", "Move tab right"},
	{"Mod+1", "Go to tab 1 (through 9)"},
	{"Mod+K", "Choose a model"},
	{"Mod+H", "Chat history"},
	{"Mod+,", "Settings"},
	{"Esc", "Stop the agent"},
}

func shortcutEntries() []entry {
	entries := make([]entry, 0, len(shortcutList))
	for _, sc := range shortcutList {
		entries = append(entries, entry{title: sc.action, keywords: "keyboard shortcut hotkey " + sc.keys,
			control: keyCap(giode.FormatShortcut(sc.keys))})
	}
	return entries
}
