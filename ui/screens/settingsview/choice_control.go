package settingsview

import (
	"github.com/xmhrnx/giode/v2"

	"gocode/ui/core"
)

// choice binds a dropdown to a string-valued setting.
func choice[T ~string](s *core.Services, value *T, options []option[T]) giode.Element {
	labels := make([]string, len(options))
	selected := 0
	for i, o := range options {
		labels[i] = o.label
		if o.value == *value {
			selected = i
		}
	}
	sel := giode.Input.Select(fieldStyle(200), labels...)
	sel.SetSelected(selected)
	sel.OnChange(func(i int) { *value = options[i].value; s.SettingsChanged() })
	return sel
}
