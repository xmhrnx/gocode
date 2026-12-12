package remoteui

import (
	"github.com/xmhrnx/giode/v2"

	"gocode/ui/theme"
)

// wideButton is a filled button as wide as its column.
func wideButton(label string, onClick func()) *giode.ButtonElement {
	return giode.Button(label, giode.Styles{Width: -1, Background: theme.Primary, Color: theme.OnPrimary, BorderRadius: 10,
		Padding: giode.SymmetricInset(18, 12)}).OnClick(onClick)
}
