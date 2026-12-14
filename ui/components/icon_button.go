// Package components holds GoCode's reusable UI pieces.
package components

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/tooltip"
)

// IconButton is a square, borderless button showing an icon, with a
// tooltip naming what it does.
type IconButton struct {
	icon     string
	size     int
	active   bool
	quiet    bool
	disabled bool
	press    *giode.PressableElement
	tip      *tooltip.Tooltip
}

// SetIcon replaces the icon.
func (b *IconButton) SetIcon(icon string) *IconButton { b.icon = icon; return b }

// SetHint replaces the tooltip.
func (b *IconButton) SetHint(hint string) *IconButton {
	b.tip.SetContent(hint)
	b.press.Label(hint)
	return b
}

// SetSize sets the icon size in dp.
func (b *IconButton) SetSize(size int) *IconButton { b.size = size; return b }

// SetActive highlights the button, for toggles.
func (b *IconButton) SetActive(active bool) *IconButton { b.active = active; return b }

// SetQuiet draws the icon faintly until the pointer is over it.
func (b *IconButton) SetQuiet(quiet bool) *IconButton { b.quiet = quiet; return b }

// SetDisabled dims the button and ignores clicks.
func (b *IconButton) SetDisabled(disabled bool) *IconButton {
	b.disabled = disabled
	b.press.Disabled(disabled)
	return b
}

// Hovered reports whether the pointer is over the button.
func (b *IconButton) Hovered() bool { return b.press.Hovered() }

// Layout lays the button out.
