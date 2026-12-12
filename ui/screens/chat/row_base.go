package chat

// rowBase holds what every transcript row needs.
type rowBase struct {
	tab *ChatTab
	it  item
}

func (r *rowBase) setItem(it item) { r.it = it }
