package remoteui

import (
	"context"
	"strings"
	"time"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/input"

	"gocode/internal/remote/wire"
	"gocode/ui/components"
	"gocode/ui/theme"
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

func newStartScreen(a *App) *startScreen {
	n := &startScreen{app: a, back: backButton(a)}
	field := giode.Styles{Background: theme.Panel, BorderColor: theme.Border, BorderRadius: 10, Color: theme.Text,
		Padding: giode.SymmetricInset(14, 12)}
	n.prompt = giode.Input.Text("What should the agent do?", field).Lines(3, 10)
	n.prompt.SubmitOn(giode.SubmitNever)
	n.folder = giode.Input.Text("Folder on the computer (optional)", field)
	n.start = wideButton("Start", n.send)
	return n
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

func (n *startScreen) Layout(gtx giode.Context) giode.Dimensions {
	name := "the computer"
	if l := n.app.link; l != nil {
		name = l.desktop.Name
	}
	status := giode.Element(giode.Box(giode.Styles{}))
	if n.busy {
		status = giode.Row(giode.Styles{Gap: 8, Align: giode.AlignCenter},
			giode.Spinner(giode.Styles{Width: 14, Height: 14, Color: theme.Primary}),
			giode.Text("Starting…", theme.Caption()))
	}
	return screen(n.back, "New chat", "On "+name, nil,
		giode.Stack(giode.Styles{Width: -1, Gap: 12, Padding: giode.SymmetricInset(16, 12)},
			giode.Box(giode.Styles{Width: -1}, n.prompt),
			giode.Box(giode.Styles{Width: -1}, n.folder),
			giode.Text("Without a folder, the chat gets a new one in the computer's projects folder.", theme.Caption()),
			giode.Box(giode.Styles{Width: -1}, n.start),
			status,
		),
	).Layout(gtx)
}
