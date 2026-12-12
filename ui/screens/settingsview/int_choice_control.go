package settingsview

import (
	"github.com/xmhrnx/giode/v2"

	"gocode/ui/core"
)

// intChoice binds a dropdown to an integer setting with fixed values.
func intChoice(s *core.Services, value *int, values []int, label func(int) string) giode.Element {
	labels := make([]string, len(values))
	selected := 0
	for i, v := range values {
		labels[i] = label(v)
		if v == *value {
			selected = i
		}
	}
	sel := giode.Input.Select(fieldStyle(200), labels...)
	sel.SetSelected(selected)
	sel.OnChange(func(i int) { *value = values[i]; s.SettingsChanged() })
	return sel
}
