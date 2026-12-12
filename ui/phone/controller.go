// Package phone connects the desktop's chats to remote access: what a
// paired device sees and what it may do, done on the UI goroutine.
package phone

import (
	"errors"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"gocode/internal/remote/wire"
	"gocode/internal/session"
	"gocode/ui/core"
	"gocode/ui/screens/chat"
)

// Chat is a tab a device can follow: the chat tab.
type Chat interface {
	RemoteID() string
	RemoteSharing() *session.Sharing
	RemoteSummary() wire.ChatSummary
	RemoteView(full bool) wire.ChatView
	RemoteSend(text string) error
	RemoteStop()
	RemoteDecide(d wire.Decide) error
}

// Windows is what the controller needs of the window: its tabs, and
// opening chats in new ones. Its methods run on the UI goroutine.
type Windows interface {
	Tabs() []core.Tab
	// OpenSaved opens a saved chat in a tab and returns it.
	OpenSaved(sess *session.Session) core.Tab
	// NewChat opens a new chat in folder ("" for a new folder) and
	// returns it.
	NewChat(folder string) core.Tab
}

// Controller is the host.Controller over the window's chats and the
// saved ones.
type Controller struct {
	services *core.Services
	name     string
	windows  func() Windows
}

// uiTimeout bounds how long a device's request waits for the UI.
const uiTimeout = 5 * time.Second

var (
	errBusy   = errors.New("the desktop didn't answer in time")
	errNoChat = errors.New("that chat is gone, or not shared with this device")
)

// NewController returns a controller over the chats of the window
// windows returns.
func NewController(services *core.Services, name string, windows func() Windows) *Controller {
	return &Controller{services: services, name: name, windows: windows}
}

// onUI runs fn on the UI goroutine and waits for it. When the UI is busy
// for too long fn is called off, so it never runs after onUI returned
// (it writes what the caller reads); one already running is waited for.
func (c *Controller) onUI(fn func()) error {
	const pending, running, abandoned = 0, 1, 2
	var state atomic.Int32
	done := make(chan struct{})
	c.services.App.Post(func() {
		if state.CompareAndSwap(pending, running) {
			fn()
			close(done)
		}
	})
	select {
	case <-done:
		return nil
	case <-time.After(uiTimeout):
		if state.CompareAndSwap(pending, abandoned) {
			return errBusy
		}
		<-done
		return nil
	}
}

// shared reports whether a chat with sharing s is shared with device.
func (c *Controller) shared(s *session.Sharing, device string) bool {
	return session.SharedWith(s, device, c.services.Settings.Phone.ShareChats)
}

// Chats lists the chats shared with device: the open ones that have
// messages, and the saved ones, newest first.
func (c *Controller) Chats(device string) wire.ChatList {
	list := wire.ChatList{Desktop: c.name}
	open := map[string]bool{}
	byDefault := false
	_ = c.onUI(func() {
		byDefault = c.shared(nil, device)
		for _, tab := range c.windows().Tabs() {
			if ch, ok := tab.(Chat); ok && !isEmpty(tab) {
				open[ch.RemoteID()] = true
				if c.shared(ch.RemoteSharing(), device) {
					list.Chats = append(list.Chats, ch.RemoteSummary())
				}
			}
		}
	})
	saved, _ := c.services.Sessions.List()
	for _, s := range saved {
		if open[s.ID] || !session.SharedWith(s.Sharing, device, byDefault) {
			continue
		}
		list.Chats = append(list.Chats, savedSummary(s))
	}
	sort.SliceStable(list.Chats, func(i, j int) bool { return list.Chats[i].Updated > list.Chats[j].Updated })
	return list
}

// savedSummary is a saved chat's list entry, without reading it whole.
func savedSummary(s session.Summary) wire.ChatSummary {
	title := strings.TrimSpace(s.Title)
	if title == "" {
		title = "New chat"
	}
	folder := "Default"
	if s.WorkDir != "" {
		folder = chat.ShortPath(s.WorkDir)
	}
	return wire.ChatSummary{ID: s.ID, Title: title, Folder: folder, Updated: s.Updated.UnixMilli()}
}

// isEmpty reports a chat tab nothing was sent in yet.
func isEmpty(tab core.Tab) bool {
	e, ok := tab.(interface{ Empty() bool })
	return ok && e.Empty()
}

// Chat returns a chat's view, open or saved.
func (c *Controller) Chat(device, id string, full bool) (view wire.ChatView, found bool) {
	_ = c.onUI(func() {
		if ch := c.find(id); ch != nil {
			if c.shared(ch.RemoteSharing(), device) {
				view, found = ch.RemoteView(full), true
			}
			return
		}
		if sess, err := c.services.Sessions.Load(id); err == nil && c.shared(sess.Sharing, device) {
			view, found = chat.SavedView(sess, full), true
		}
	})
	return view, found
}

// Send sends a prompt to a chat, opening a saved one in a tab first.
func (c *Controller) Send(device, id, text string) error {
	return c.with(device, id, true, func(ch Chat) error { return ch.RemoteSend(text) })
}

// Stop stops a chat's run.
func (c *Controller) Stop(device, id string) error {
	return c.with(device, id, false, func(ch Chat) error { ch.RemoteStop(); return nil })
}

// Decide answers a chat's permission request.
func (c *Controller) Decide(device string, d wire.Decide) error {
	return c.with(device, d.Chat, false, func(ch Chat) error { return ch.RemoteDecide(d) })
}

// New starts a chat in folder with a first prompt.
func (c *Controller) New(device string, n wire.NewChat) (string, error) {
	var id string
	var err error
	if uiErr := c.onUI(func() {
		ch, ok := c.windows().NewChat(strings.TrimSpace(n.Folder)).(Chat)
		if !ok {
			err = errors.New("couldn't open a chat")
			return
		}
		id, err = ch.RemoteID(), ch.RemoteSend(n.Text)
	}); uiErr != nil {
		return "", uiErr
	}
	return id, err
}

// with runs fn on the chat with id, on the UI goroutine; open opens a
// saved chat in a tab first.
func (c *Controller) with(device, id string, open bool, fn func(Chat) error) error {
	var err error
	if uiErr := c.onUI(func() {
		ch := c.find(id)
		if ch == nil && open {
			ch = c.openSaved(id)
		}
		if ch == nil || !c.shared(ch.RemoteSharing(), device) {
			err = errNoChat
			return
		}
		err = fn(ch)
	}); uiErr != nil {
		return uiErr
	}
	return err
}

func (c *Controller) find(id string) Chat {
	for _, tab := range c.windows().Tabs() {
		if ch, ok := tab.(Chat); ok && ch.RemoteID() == id {
			return ch
		}
	}
	return nil
}

// openSaved opens a saved chat in a tab, or returns nil.
func (c *Controller) openSaved(id string) Chat {
	sess, err := c.services.Sessions.Load(id)
	if err != nil {
		return nil
	}
	ch, _ := c.windows().OpenSaved(sess).(Chat)
	return ch
}
