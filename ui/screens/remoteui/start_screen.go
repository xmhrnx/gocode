package remoteui

import (
	"context"
	"strings"
	"time"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/input"

	"gocode/internal/remote/wire"
	"gocode/ui/components"
)

// startScreen starts a chat on the desktop with a first prompt, in a
// new folder or one the user names.
type startScreen struct {
	app    *App
	back   *components.IconButton
	prompt *input.Input
	folder *input.Input
	start  *giode.ButtonElement
	busy   bool
}

// reset clears the screen for a new chat.
func (n *startScreen) reset() {
	n.prompt.SetText("")
	n.folder.SetText("")
	n.busy = false
}

func (n *startScreen) send() {
	text := strings.TrimSpace(n.prompt.Text())
	l := n.app.link
	if text == "" || n.busy || l == nil || l.session == nil {
		return
	}
	n.busy = true
	s, body := l.session, wire.NewChat{Text: text, Folder: strings.TrimSpace(n.folder.Text())}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		var ref wire.ChatRef
		err := s.Request(ctx, wire.TypeNew, body, &ref)
		n.app.post(func() {
			n.busy = false
			if err != nil {
				n.app.toast(err.Error())
				return
			}
			l.watch(ref.Chat)
			n.app.router.Navigate("/chat")
		})
	}()
}
