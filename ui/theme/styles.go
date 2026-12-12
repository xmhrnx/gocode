package theme

import "github.com/xmhrnx/giode/v2"

// MenuStyle returns the style of popup menus.
func MenuStyle() giode.Styles {
	return giode.Styles{Background: Panel, Color: Text, BorderRadius: 10, FontSize: Sizes.Small}
}

// Card is a raised panel with a hairline border and a quiet shadow.
func Card() giode.Styles {
	return giode.Styles{
		Background: Panel, BorderWidth: 1, BorderColor: SoftBorder, BorderRadius: 14,
		BoxShadow: giode.BoxShadow{Y: 6, Blur: 22, Color: "#00000018"},
	}
}

// AccentLine is the small gradient rule used under headings.
func AccentLine() giode.Styles {
	return giode.Styles{Width: 64, Height: 3, BorderRadius: 2,
		BackgroundGradient: giode.Linear(90, Primary, "theme.accent")}
}
