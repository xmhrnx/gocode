package settingsview

import (
	"github.com/xmhrnx/giode/v2"

	"gocode/ui/core"
)

// switchControl binds a switch to a boolean setting.
func switchControl(s *core.Services, value *bool) giode.Element {
	sw := giode.Input.Switch("")
	sw.SetChecked(*value)
	sw.OnChange(func(on bool) { *value = on; s.SettingsChanged() })
	return sw
}
