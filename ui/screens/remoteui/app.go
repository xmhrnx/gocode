// Package remoteui is GoCode as a remote control, on a phone or another
// computer: pair with desktops, see
// their chats, follow the agent and steer it.
package remoteui

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/toaster"

	"gocode/internal/remote/client"
)

// App is the phone app's state and screens.
type App struct {
	gapp   *giode.App
	store  store
	router *giode.Router
	toasts *toaster.Toaster
	// link is the desktop being shown, or nil on the home screen.
	link *link
	// host is this computer's own remote access, or nil on a phone.
	host HostAccess
	// ready is false until the phone's identity is loaded; loadErr says
	// why it couldn't be.
	ready   bool
	loadErr string

	home     *homeScreen
	pairing  *pairScreen
	chats    *chatsScreen
	chat     *chatScreen
	newChat  *startScreen
	hostPair *hostPairScreen
}

// post runs fn on the UI goroutine.
func (a *App) post(fn func()) { a.gapp.Post(fn) }

// toast shows a short message.
func (a *App) initIdentity() {
	go func() {
		key, err := loadIdentity()
		a.post(func() {
			a.ready = err == nil
			if err != nil {
				a.loadErr = "Couldn't open this device's key store: " + err.Error()
			}
			a.store.key = key
		})
	}()
}

func (a *App) toast(text string) { a.toasts.Show(giode.ToastInfo, text) }

// openDesktop connects to a paired desktop and shows its chats.
func (a *App) openDesktop(d client.Desktop) {
	if a.link != nil {
		a.link.close()
	}
	a.link = openLink(a, d)
	a.router.Push("/desktop")
}

// closeDesktop ends the connection when the home screen shows again.
func (a *App) closeDesktop() {
	if a.link != nil {
		a.link.copies.save()
		a.link.close()
		a.link = nil
	}
}
