package settings

import "runtime"

// Title bar styles: where the window buttons sit.
const (
	// TitleBarSystem follows the system: on the left on macOS, on the
	// right elsewhere.
	TitleBarSystem  = "system"
	TitleBarWindows = "windows"
	TitleBarMac     = "mac"
)

// MacTitleBar reports whether the window buttons go on the left, the
// macOS way, for a title bar style.
func MacTitleBar(style string) bool {
	if style == TitleBarSystem || style == "" {
		return runtime.GOOS == "darwin"
	}
	return style == TitleBarMac
}
