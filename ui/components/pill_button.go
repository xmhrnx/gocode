package components

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/tooltip"
)

// PillButton is a compact, borderless button with an icon, a label and a
// chevron, for choosers such as the model and mode pickers.
type PillButton struct {
	icon, label string
	press       *giode.PressableElement
	tip         *tooltip.Tooltip
}

// SetLabel replaces the label.
func (b *PillButton) SetLabel(label string) *PillButton { b.label = label; return b }

// SetIcon replaces the icon.
func (b *PillButton) SetIcon(icon string) *PillButton { b.icon = icon; return b }

// Layout lays the pill out.
