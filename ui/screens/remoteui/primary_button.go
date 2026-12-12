package remoteui

import (
	"github.com/xmhrnx/giode/v2"

	"gocode/ui/theme"
)

// primaryButton is a filled button.
func primaryButton(label string, onClick func()) *giode.ButtonElement {
	return giode.Button(label, giode.Styles{Background: theme.Primary, Color: theme.OnPrimary, BorderRadius: 10,
		Padding: giode.SymmetricInset(18, 12)}).OnClick(onClick)
}
