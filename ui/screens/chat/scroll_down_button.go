package chat

import (
	"github.com/xmhrnx/giode/v2"
)

// scrollDownButton floats above the bottom of the transcript while the
// user has scrolled up, and takes them back to the latest message.
type scrollDownButton struct {
	tab   *ChatTab
	press *giode.PressableElement
	none  giode.Element
}
