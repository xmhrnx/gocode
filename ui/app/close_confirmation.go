package app

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/dialog"

	"gocode/ui/theme"
)

// closeConfirmation asks before quitting while the agent is working.
type closeConfirmation struct {
	open   bool
	dialog *dialog.Dialog
	cancel *giode.ButtonElement
	quit   *giode.ButtonElement
}

func newCloseConfirmation(app *giode.App) *closeConfirmation {
	c := &closeConfirmation{}
	c.cancel = giode.Button("Keep working", giode.Styles{BorderColor: theme.Border, Color: theme.Text, BorderRadius: 8}).
		Variant(giode.VariantOutlined).OnClick(func() { c.open = false })
	c.quit = giode.Button("Quit", giode.Styles{Background: theme.Danger, Color: "#ffffff", BorderRadius: 8}).
		OnClick(app.Close)
	c.dialog = giode.Dialog(&c.open, c.content, giode.Styles{Background: theme.Panel, BorderRadius: 14,
		BorderWidth: 1, BorderColor: theme.Border})
	return c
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

func (c *closeConfirmation) Layout(gtx giode.Context) giode.Dimensions { return c.dialog.Layout(gtx) }
