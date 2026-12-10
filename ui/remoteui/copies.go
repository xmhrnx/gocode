package remoteui

import (
	"sort"

	"github.com/xmhrnx/giode/v2/system/settings"

	"gocode/internal/remote/wire"
)

// copies is the chats of one desktop as this device last synced them,
// shown when the desktop can't be reached. They're kept in the app's
// settings store, saved in one go after a sync.
type copies struct {
	key   string
	chats map[string]wire.ChatView
	dirty bool
}

// loadCopies reads the copies of the desktop with key.
func loadCopies(desktopKey string) *copies {
	c := &copies{key: "copies." + desktopKey}
	c.chats = settings.Value(c.key, map[string]wire.ChatView{})
	return c
}

// stale returns the chats in list this device has no current copy of,
// newest first.
func (c *copies) stale(list wire.ChatList) []string {
	var ids []string
	for _, chat := range list.Chats {
		if have, ok := c.chats[chat.ID]; !ok || have.Updated < chat.Updated {
			ids = append(ids, chat.ID)
		}
	}
	return ids
}

// prune drops the copies of chats the desktop no longer shares.
func (c *copies) prune(list wire.ChatList) {
	shared := map[string]bool{}
	for _, chat := range list.Chats {
		shared[chat.ID] = true
	}
	for id := range c.chats {
		if !shared[id] {
			delete(c.chats, id)
			c.dirty = true
		}
	}
}

// put keeps a fetched chat.
func (c *copies) put(v wire.ChatView) {
	v.Busy, v.Waiting, v.Permission, v.Status = false, false, nil, "" // a copy is never live
	c.chats[v.ID] = v
	c.dirty = true
}

// save writes the copies when they changed.
func (c *copies) save() {
	if c.dirty {
		_ = settings.Save(c.key, c.chats)
		c.dirty = false
	}
}

// forget deletes the copies, for a desktop that was removed.
func (c *copies) forget() { _ = settings.Delete(c.key) }

// list is the copies as a chat list, newest first.
func (c *copies) list() []wire.ChatSummary {
	chats := make([]wire.ChatSummary, 0, len(c.chats))
	for _, v := range c.chats {
		chats = append(chats, v.ChatSummary)
	}
	sort.Slice(chats, func(i, j int) bool { return chats[i].Updated > chats[j].Updated })
	return chats
}
