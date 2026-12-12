package chat

import (
	"github.com/xmhrnx/giode/v2"
)

// sendButton sends the message, or stops the run while one is going.
type sendButton struct {
	tab   *ChatTab
	press *giode.PressableElement
}

func newSendButton(tab *ChatTab) *sendButton {
	b := &sendButton{tab: tab}
	b.press = giode.Pressable(b.content).Label("Send").OnClick(func(giode.ClickEvent) {
		if tab.run != nil && tab.composer.isEmpty() {
			tab.stop()
		} else {
			tab.send()
		}
	})
	return b
}

func (b *sendButton) Layout(gtx giode.Context) giode.Dimensions {
	label := "Send"
	if b.tab.run != nil && b.tab.composer.isEmpty() {
		label = "Stop"
	}
	b.press.Label(label)
	return b.press.Layout(gtx)
}
