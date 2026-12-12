package remoteui

import (
	"github.com/xmhrnx/giode/v2"

	"gocode/ui/theme"
)

// note is a centered, muted message filling the body.
func note(icon, title, text string) giode.Element {
	return giode.Stack(giode.Styles{Width: -1, FlexGrow: 1, Justify: giode.JustifyCenter, Align: giode.AlignCenter,
		Gap: 8, Padding: giode.SymmetricInset(28, 20)},
		theme.Icon(icon, 28, theme.Faint),
		giode.Text(title, giode.Styles{Color: theme.Text, FontWeight: giode.FontWeightMedium, TextAlign: giode.TextAlignCenter}),
		giode.Text(text, giode.Styles{Color: theme.Muted, FontSize: theme.Sizes.Small, TextAlign: giode.TextAlignCenter}),
	)
}
