package settingsview

import (
	"strconv"

	"github.com/xmhrnx/giode/v2"

	"gocode/ui/core"
)

// decimal binds a text field to a float setting within [low, high].
func decimal(s *core.Services, value *float64, low, high float64) giode.Element {
	text := strconv.FormatFloat(*value, 'f', -1, 64)
	field := giode.Input.Text(text, fieldStyle(110)).Keyboard(giode.KeyboardNumeric)
	field.SetText(text)
	field.OnChange(func(text string) {
		if n, err := strconv.ParseFloat(text, 64); err == nil && n >= low && n <= high {
			*value = n
			s.SettingsChanged()
		}
	})
	return field
}
