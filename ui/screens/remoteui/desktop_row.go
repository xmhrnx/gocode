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

func newDesktopRow(a *App, key string) *desktopRow {
	r := &desktopRow{app: a, key: key}
	r.press = giode.Pressable(r.content).Label("Open").OnClick(func(giode.ClickEvent) {
		if d := a.store.find(key); d != nil && a.ready {
			a.openDesktop(*d)
		}
	})
	r.forget = components.NewIconButton("trash-2", "Forget this desktop", func() {
		a.store.remove(key)
		loadCopies(key).forget()
	}).SetSize(16)
	return r
}

// reachLabel says how a desktop can be reached.
func reachLabel(d client.Desktop) string {
	if d.Relay != "" {
		return "On your local network, or over the internet while it works"
	}
	return "On your local network"
}
