package remoteui

import (
	"context"
	"fmt"
	"time"

	"gocode/internal/remote/wire"
)

// syncState is how far this device's copies of a desktop's chats are.
type syncState struct {
	queue    []string
	total    int
	fetching bool
}

// gotList takes the desktop's chat list: shows it, drops the copies of
// chats no longer shared, and fetches the ones that changed.
func (l *link) gotList(list wire.ChatList) {
	l.chats = list
	l.copies.prune(list)
	for _, id := range l.copies.stale(list) {
		if !l.queued(id) {
			l.sync.queue = append(l.sync.queue, id)
			l.sync.total++
		}
	}
	l.fetchNext()
}

func (l *link) queued(id string) bool {
	for _, q := range l.sync.queue {
		if q == id {
			return true
		}
	}
	return false
}

// fetchNext fetches the next stale chat, one at a time; when none are
// left, it saves the copies.
func (l *link) fetchNext() {
	if l.sync.fetching || l.session == nil {
		return
	}
	if len(l.sync.queue) == 0 {
		l.sync.total = 0
		l.copies.save()
		l.changed()
		return
	}
	id := l.sync.queue[0]
	l.sync.queue = l.sync.queue[1:]
	l.sync.fetching = true
	s := l.session
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		var v wire.ChatView
		err := s.Request(ctx, wire.TypeFetch, wire.ChatRef{Chat: id}, &v)
		l.app.post(func() {
			l.sync.fetching = false
			if err == nil && v.ID == id {
				l.copies.put(v)
			}
			l.fetchNext()
		})
	}()
}

// syncLabel says how the copies stand, for the chats screen.
func (l *link) syncLabel() string {
	switch {
	case l.state != linkOpen && len(l.copies.chats) > 0:
		return "Offline · showing the copies on this device"
	case l.state != linkOpen:
		return linkLabel(l)
	case l.sync.total > 0:
		done := l.sync.total - len(l.sync.queue)
		return fmt.Sprintf("%s · syncing %d of %d", linkLabel(l), done, l.sync.total)
	}
	return linkLabel(l) + " · up to date"
}

// chatList is the chats to show: the desktop's while connected, else the
// copies.
func (l *link) chatList() []wire.ChatSummary {
	if l.state == linkOpen && l.chats.Desktop != "" {
		return l.chats.Chats
	}
	return l.copies.list()
}

// shownView is the chat to show: live while connected, else the copy.
func (l *link) shownView() wire.ChatView {
	if l.view.ID == l.watching && l.view.ID != "" {
		return l.view
	}
	return l.copies.chats[l.watching]
}
