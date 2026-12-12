package remoteui

import (
	"github.com/xmhrnx/giode/v2"

	"gocode/ui/components"
	"gocode/ui/theme"
)

// screen lays a screen out: a header with an optional back button, then
// the body filling the rest.
func screen(back *components.IconButton, title, subtitle string, trailing giode.Element, body ...giode.Element) giode.Element {
	head := []giode.Element{}
	if back != nil {
		head = append(head, back)
	}
	texts := []giode.Element{giode.Text(title, giode.Styles{Color: theme.Text, FontFamily: theme.UIFont, FontSize: theme.Sizes.Heading,
		FontWeight: giode.FontWeightSemiBold, MaxLines: 1})}
	if subtitle != "" {
		texts = append(texts, giode.Text(subtitle, giode.Styles{Color: theme.Muted, FontFamily: theme.UIFont, FontSize: theme.Sizes.Small, MaxLines: 1}))
	}
	head = append(head, giode.Stack(giode.Styles{Gap: 2, FlexGrow: 1}, texts...))
	if trailing != nil {
		head = append(head, trailing)
	}
	children := []giode.Element{
		giode.Row(giode.Styles{Width: -1, Gap: 8, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap,
			Padding: giode.Inset{Left: 12, Right: 12, Top: 14, Bottom: 10}}, head...),
		giode.Divider(giode.Styles{Color: theme.SoftBorder}),
	}
	children = append(children, body...)
	return giode.Stack(giode.Styles{Width: -1, Height: -1}, children...)
}
