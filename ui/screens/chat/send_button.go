package chat

import (
	"github.com/xmhrnx/giode/v2"
)

// sendButton sends the message, or stops the run while one is going.
type sendButton struct {
	tab   *ChatTab
	press *giode.PressableElement
}
