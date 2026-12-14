package workspace

import (
	"github.com/xmhrnx/giode/v2"

	"gocode/ui/components"
)

// tabChip is one tab in the strip: icon, title and a close button.
type tabChip struct {
	workspace *Workspace
	strip     *TabStrip
	id        int
	press     *giode.PressableElement
	closer    *components.IconButton
	// width is the chip's width in pixels, for placing a dragged tab.
	width int
}
