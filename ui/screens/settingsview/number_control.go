package settingsview

import (
	"strconv"

	"github.com/xmhrnx/giode/v2"

	"gocode/ui/core"
)

// number binds a text field to an integer setting within [low, high];
// text that isn't a number in range is ignored until it is.
func number(s *core.Services, value *int, low, high int) giode.Element {
	field := giode.Input.Text(strconv.Itoa(*value), fieldStyle(110)).Keyboard(giode.KeyboardNumeric)
	field.SetText(strconv.Itoa(*value))
	field.OnChange(func(text string) {
		if n, err := strconv.Atoi(text); err == nil && n >= low && n <= high {
			*value = n
			s.SettingsChanged()
		}
	})
	return field
}
