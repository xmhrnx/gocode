package chat

import (
	"fmt"

	"github.com/xmhrnx/giode/v2"

	"gocode/internal/llm"
	"gocode/ui/components"
)

// mediaRow shows an image, audio clip or video the model made: images
// in the chat, the others as a file, each with buttons to open it in
// another app and to save it.
type mediaRow struct {
	rowBase
	media   *llm.Media
	preview giode.Element
	save    *components.IconButton
	open    *components.IconButton
}

// mediaPreviewSide is the longest side, in pixels, of an image's preview,
// and mediaShownSide the longest side it is shown at, in dp.
const (
	mediaPreviewSide = 960
	mediaShownSide   = 480
)

func (r *mediaRow) version() int { return 0 }

// fitInside scales a w by h picture down, keeping its shape, until
// neither side is longer than side; smaller pictures keep their size.
func fitInside(w, h, side int) (int, int) {
	if w <= 0 || h <= 0 {
		return side, side
	}
	if longest := max(w, h); longest > side {
		return w * side / longest, h * side / longest
	}
	return w, h
}

// byteSize shows a file size in KB or MB.
func byteSize(n int) string {
	if n < 1<<20 {
		return fmt.Sprintf("%d KB", max(1, (n+512)/1024))
	}
	return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
}
