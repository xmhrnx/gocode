package chat

import (
	"github.com/xmhrnx/giode/v2"

	"gocode/ui/components"
)

// userRow shows a message the user sent, with copy and edit actions.
type userRow struct {
	rowBase
	copy   giode.Element
	edit   *components.IconButton
	images []giode.Element
}

func (r *userRow) version() int { return 0 }
