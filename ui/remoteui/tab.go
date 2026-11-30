package remoteui

import (
	"github.com/xmhrnx/giode"

	"gocode/ui/theme"
)

// Tab shows the remote control in a desktop's tab, to follow and steer
// GoCode on another computer.
type Tab struct{ app *App }

// NewTab returns the remote control as a tab of gapp's window.
func NewTab(gapp *giode.App) *Tab { return &Tab{app: New(gapp)} }

// Title implements core.Tab.
func (t *Tab) Title() string { return "Remote" }

// Icon implements core.Tab.
func (t *Tab) Icon() string { return "monitor" }

// Busy implements core.Tab.
func (t *Tab) Busy() bool { return false }

// View implements core.Tab: the phone's screens in a column of a
// comfortable width.
func (t *Tab) View() giode.Element {
	return giode.Row(giode.Styles{Width: -1, Height: -1, Justify: giode.JustifyCenter, Background: theme.Canvas},
		giode.Box(giode.Styles{Width: -1, Height: -1, MaxWidth: 760}, t.app.View()))
}

// Close implements core.Tab: it ends the connection.
func (t *Tab) Close() { t.app.closeDesktop() }
