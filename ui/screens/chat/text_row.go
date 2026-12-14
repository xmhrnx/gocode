package chat

import (
	"github.com/xmhrnx/giode/v2"

	_ "github.com/xmhrnx/giode/v2/ui/formula" // typesets the math in replies

	"gocode/ui/components"
)

// textRow shows assistant text as Markdown. At the end of a turn it adds
// copy and retry actions.
type textRow struct {
	rowBase
	copy  giode.Element
	retry *components.IconButton
}

func (r *textRow) version() int {
	if r.it.turnEnd {
		return 1
	}
	return 0
}
