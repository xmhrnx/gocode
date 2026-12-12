package settingsview

import (
	"time"

	"github.com/xmhrnx/giode/v2"

	"gocode/ui/theme"
)

// newNavItem returns the navigation button for a category.
func newNavItem(t *Tab, c category) giode.Element {
	return giode.Pressable(func(state giode.PressState) giode.Element {
		active := t.active == c.name && t.search.Text() == ""
		background, color := "", theme.Muted
		switch {
		case active:
			background, color = theme.PrimarySoft, theme.Text
		case state.Hovered:
			background, color = theme.Hover, theme.Text
		}
		iconColor := color
		if active {
			iconColor = theme.Primary
		}
		children := []giode.Element{theme.Icon(c.icon, 15, iconColor),
			giode.Text(c.name, giode.Styles{Color: color, FontFamily: theme.UIFont, FontSize: theme.Sizes.Small, FontWeight: giode.FontWeightMedium})}
		if active {
			children = append([]giode.Element{giode.Box(giode.Styles{Width: 2, Height: 16, BorderRadius: 1, Background: theme.Primary})}, children...)
		}
		return giode.Row(giode.Styles{Width: -1, Gap: 10, Align: giode.AlignCenter, Padding: giode.SymmetricInset(10, 7),
			BorderRadius: 8, Background: background, Transition: giode.StyleTransition{Duration: 140 * time.Millisecond, Easing: giode.EaseOut}}, children...)
	}).Label(c.name).OnClick(func(giode.ClickEvent) { t.ShowCategory(c.name) })
}
