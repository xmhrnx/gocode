package remoteui

import (
	"github.com/xmhrnx/giode/v2"
)

// Tab shows the remote control in a desktop's tab, to follow and steer
// GoCode on another computer.
type Tab struct{ app *App }

// NewTab returns the remote control as a tab of gapp's window; host is
// this computer's own remote access, for pairing devices that control it.
func NewTab(gapp *giode.App, host HostAccess) *Tab { return &Tab{app: New(gapp, host)} }

// Title implements core.Tab.
func (t *Tab) Title() string { return "Remote" }

// Icon implements core.Tab.
func (t *Tab) Icon() string { return "monitor" }

// Busy implements core.Tab.
func (t *Tab) Busy() bool { return false }

// Close implements core.Tab: it ends the connection.
func (t *Tab) Close() { t.app.closeDesktop() }
