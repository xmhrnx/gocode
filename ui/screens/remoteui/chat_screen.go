package remoteui

import (
	"fmt"
	"hash/fnv"
	"strings"
	"time"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/giode/v2/ui/components/lazylist"

	"gocode/internal/remote/wire"
	"gocode/ui/components"
)

// chatScreen follows one chat: its latest rows, the run's progress, a
// permission request, and a field to send prompts.
type chatScreen struct {
	app      *App
	back     *components.IconButton
	stop     *giode.ButtonElement
	list     *lazylist.List
	field    *input.Input
	send     *components.IconButton
	decision *permissionCard
}

func (c *chatScreen) view() wire.ChatView {
	if c.app.link == nil {
		return wire.ChatView{}
	}
	return c.app.link.shownView()
}

func (c *chatScreen) count() int { return len(c.view().Rows) }

func (c *chatScreen) rowVersion(i int) any {
	rows := c.view().Rows
	if i >= len(rows) {
		return 0
	}
	h := fnv.New64a()
	r := rows[i]
	fmt.Fprint(h, r.Kind, r.State, r.Text)
	return h.Sum64()
}

func (c *chatScreen) sendPrompt() {
	text := strings.TrimSpace(c.field.Text())
	l := c.app.link
	if text == "" || l == nil || l.watching == "" {
		return
	}
	if l.state != linkOpen {
		l.app.toast("Not connected: this is the copy on this device.")
		return
	}
	l.act(wire.TypeSend, wire.Send{Chat: l.watching, Text: text})
	c.field.SetText("")
}

func (c *chatScreen) stopRun() {
	if l := c.app.link; l != nil && l.watching != "" {
		l.act(wire.TypeStop, wire.ChatRef{Chat: l.watching})
	}
}

// progress shows the run's status, time and speed, with Stop.
// workingTime shows seconds, then minutes and seconds, then hours and
// minutes, as the desktop does.
func workingTime(d time.Duration) string {
	s := int(d / time.Second)
	switch {
	case s < 60:
		return fmt.Sprintf("%ds", s)
	case s < 3600:
		return fmt.Sprintf("%dm %02ds", s/60, s%60)
	}
	return fmt.Sprintf("%dh %02dm", s/3600, s%3600/60)
}
