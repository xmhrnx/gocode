package components

import (
	"github.com/xmhrnx/giode/v2"

	"gocode/internal/settings"
	"gocode/ui/theme"
)

// MessageFieldStyle returns the field's style for the current text sizes.
func MessageFieldStyle(monospace bool) giode.Styles {
	style := giode.Styles{
		Color: theme.Text, Background: "transparent", BorderColor: "transparent",
		FontSize: theme.Sizes.Base, Padding: giode.NoInset,
	}
	if monospace {
		style.FontSize, style.FontFamily = theme.Sizes.Code, theme.CodeFont
	}
	return style
}

// SubmitMode returns the field behavior for a send key. Ctrl+Enter is not
// a field mode: the field leaves it alone, so a window shortcut sends.
func SubmitMode(key settings.SendKey) giode.SubmitMode {
	if key == settings.SendCtrlEnter {
		return giode.SubmitNever
	}
	return giode.SubmitEnterUnlessShift
}
