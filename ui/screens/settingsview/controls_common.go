package settingsview

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/styles/properties"

	"gocode/ui/theme"
)

// option is one choice of a string-valued setting.
type option[T ~string] struct {
	value T
	label string
}

func fieldStyle(width int) giode.Styles {
	return giode.Styles{Width: properties.Width(width), Background: theme.Canvas, BorderColor: theme.Border,
		BorderRadius: 8, Color: theme.Text, FontSize: theme.Sizes.Small}
}
