package app

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/dialog"
)

// closeConfirmation asks before quitting while the agent is working.
type closeConfirmation struct {
	open   bool
	dialog *dialog.Dialog
	cancel *giode.ButtonElement
	quit   *giode.ButtonElement
}

// allow reports whether the window may close now; when work is running
// it asks first and returns false.
func (c *closeConfirmation) allow(busy bool) bool {
	if !busy {
		return true
	}
	c.open = true
	return false
}
