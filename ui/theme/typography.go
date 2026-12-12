package theme

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"
)

// Type holds the text sizes in use, derived from the user's base size.
// It is only read and changed on the UI goroutine.
type Type struct {
	Base, Small, Tiny, Title, Heading, Code properties.FontSize
}

// Sizes is the current typography; SetBaseSize changes it.
var Sizes = typeFor(14, 13)

// SetBaseSize updates the text sizes from the UI and code font sizes.
func SetBaseSize(ui, code int) { Sizes = typeFor(properties.FontSize(ui), properties.FontSize(code)) }

func typeFor(base, code properties.FontSize) Type {
	return Type{Base: base, Small: base - 1, Tiny: base - 2, Title: base + 2, Heading: base + 6, Code: code}
}

// lineHeight returns a comfortable line height for a font size.
func lineHeight(size properties.FontSize) properties.LineHeight {
	return properties.LineHeight(size * 1.55)
}

// Body returns the style of regular text.
func Body() giode.Styles {
	return giode.Styles{Color: Text, FontFamily: UIFont, FontSize: Sizes.Base, LineHeight: lineHeight(Sizes.Base)}
}

// Caption returns the style of small secondary text.
func Caption() giode.Styles {
	return giode.Styles{Color: Muted, FontFamily: UIFont, FontSize: Sizes.Small, LineHeight: lineHeight(Sizes.Small)}
}

// Label returns the style of a control's label.
func Label() giode.Styles {
	return giode.Styles{Color: Text, FontFamily: UIFont, FontSize: Sizes.Base, FontWeight: giode.FontWeightMedium}
}

// Title returns the style of a screen or dialog title.
func Title() giode.Styles {
	return giode.Styles{Color: Text, FontFamily: UIFont, FontSize: Sizes.Heading,
		FontWeight: giode.FontWeightSemiBold, LineHeight: lineHeight(Sizes.Heading)}
}

// Display returns the large welcome heading.
func Display() giode.Styles {
	size := Sizes.Heading + 10
	return giode.Styles{Color: Text, FontFamily: UIFont, FontSize: size,
		FontWeight: giode.FontWeightSemiBold, LineHeight: lineHeight(size)}
}

// Eyebrow returns a small uppercase section label.
func Eyebrow() giode.Styles {
	return giode.Styles{Color: Muted, FontFamily: UIFont, FontSize: Sizes.Tiny,
		FontWeight: giode.FontWeightSemiBold, LetterSpacing: 0.6}
}

// Mono returns the style of code and command output.
func Mono() giode.Styles {
	return giode.Styles{Color: Text, FontFamily: CodeFont, FontSize: Sizes.Code, LineHeight: lineHeight(Sizes.Code)}
}
