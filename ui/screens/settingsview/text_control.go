package settingsview

import (
	"github.com/xmhrnx/giode/v2"

	"gocode/ui/core"
)

// text binds a single-line field to a string setting.
func text(s *core.Services, value *string, placeholder string, width int) giode.Element {
	field := giode.Input.Text(placeholder, fieldStyle(width))
	field.SetText(*value)
	field.OnChange(func(text string) { *value = text; s.SettingsChanged() })
	return field
}
