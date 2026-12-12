package remoteui

import (
	"github.com/xmhrnx/giode/v2"

	"gocode/internal/remote/client"
	"gocode/ui/components"
)

// chatsScreen is a desktop's chats: live while connected, else this
// device's copies.
type chatsScreen struct {
	app    *App
	back   *components.IconButton
	add    *components.IconButton
	rows   map[string]*giode.PressableElement
	scroll giode.Element
}

func newChatsScreen(a *App) *chatsScreen {
	c := &chatsScreen{app: a, back: backButton(a), rows: map[string]*giode.PressableElement{}}
	c.add = components.NewIconButton("plus", "New chat on this computer", func() {
		if a.link != nil && a.link.state == linkOpen {
			a.newChat.reset()
			a.router.Push("/new")
		} else {
			a.toast("Connect to the computer to start a chat.")
		}
	}).SetSize(20)
	c.scroll = giode.Scroll(c.list, giode.Styles{Width: -1, Height: -1})
	return c
}

// linkLabel says how the desktop is connected.
func linkLabel(l *link) string {
	switch l.state {
	case linkOpen:
		if l.route == client.RouteDirect {
			return "Connected directly over the internet"
		}
		return "Connected on your local network"
	case linkFailed:
		return "Not connected"
	}
	return "Connecting…"
}

func relayNote(d client.Desktop) string {
	if d.Relay != "" {
		return ", then over the internet"
	}
	return ""
}
