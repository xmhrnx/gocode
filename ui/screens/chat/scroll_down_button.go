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

func newScrollDownButton(tab *ChatTab) *scrollDownButton {
	b := &scrollDownButton{tab: tab, none: giode.Box(giode.Styles{})}
	b.press = giode.Pressable(b.content).Label("Scroll to the latest message").OnClick(func(giode.ClickEvent) {
		tab.transcript.list.ScrollToBottom()
	})
	return b
}

// element returns the button, or nothing while the transcript is at the
// end or empty.
