package settingsview

import (
	"gocode/ui/components"

	"gocode/ui/screens/modelpicker"
)

// modelChoice binds a model setting ("provider/model") to a button that
// opens the model picker.
type modelChoice struct {
	value  *string
	empty  string
	pill   *components.PillButton
	picker *modelpicker.Picker
}
