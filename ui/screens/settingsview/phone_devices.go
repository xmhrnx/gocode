package settingsview

import (
	"gocode/ui/components"
	"gocode/ui/core"
)

// pairedPhones lists the paired phones, each with a remove button.
type pairedPhones struct {
	services *core.Services
	remove   map[string]*components.IconButton
}

func newPairedPhones(s *core.Services) *pairedPhones {
	return &pairedPhones{services: s, remove: map[string]*components.IconButton{}}
}
