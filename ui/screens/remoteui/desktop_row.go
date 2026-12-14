package remoteui

import (
	"github.com/xmhrnx/giode/v2"

	"gocode/internal/remote/client"
	"gocode/ui/components"
)

// desktopRow is one paired desktop: tap to open it.
type desktopRow struct {
	app    *App
	key    string
	press  *giode.PressableElement
	forget *components.IconButton
}

// reachLabel says how a desktop can be reached.
func reachLabel(d client.Desktop) string {
	if d.Relay != "" {
		return "On your local network, or over the internet while it works"
	}
	return "On your local network"
}
