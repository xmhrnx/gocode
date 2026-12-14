package chat

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/lazylist"
)

// rowView is a transcript row. Its version changes when its own state
// (an expanded section) changes, so the cached drawing is replaced.
type rowView interface {
	giode.Element
	version() int
	// setItem gives the row its current item: a draft row becomes a
	// committed one, and a text row can become the end of a turn.
	setItem(it item)
}

// transcript is the scrolling conversation. Only rows near the viewport
// are built, and rows that didn't change replay their last drawing.
type transcript struct {
	tab     *ChatTab
	list    *lazylist.List
	items   []item
	builtAt int
	rows    *giode.KeyedCache[string, rowView]
	empty   giode.Element
}

// rowFor returns the row component for an item, creating it on first use.
func (t *transcript) rowFor(it item) rowView {
	return t.rows.Get(it.key+kindSuffix(it.kind), func() rowView { return t.newRow(it) })
}

func (t *transcript) newRow(it item) rowView {
	switch it.kind {
	case itemUser:
		return newUserRow(t.tab, it)
	case itemText:
		return newTextRow(t.tab, it)
	case itemReasoning:
		return newReasoningRow(t.tab, it)
	case itemTool:
		return newToolRow(t.tab, it)
	case itemStatus:
		return newStatusRow(t.tab)
	case itemSearch:
		return newSearchRow(t.tab, it)
	case itemMedia:
		return newMediaRow(t.tab, it)
	default:
		return newNoticeRow(it.notice)
	}
}

// kindSuffix keeps rows of different kinds apart when a draft part with
// the same key changes kind.
func kindSuffix(kind itemKind) string {
	return string(rune('a' + int(kind)))
}
