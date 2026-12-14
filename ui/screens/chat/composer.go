package chat

import (
	"slices"
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/input"

	"gocode/internal/attach"
	"gocode/internal/llm"
	"gocode/ui/components"
	"gocode/ui/screens/modelpicker"
)

// composer is the message box at the bottom of the chat: attachments, the
// editor, and the toolbar with the mode, model and send controls.
type composer struct {
	tab         *ChatTab
	editor      *input.Input
	attachments []pendingAttachment
	nextID      int
	chips       *giode.KeyedCache[int, *attachmentChip]
	attachFile  *components.IconButton
	pasteButton *components.IconButton
	send        *sendButton
	modes       *modeMenu
	effort      *effortMenu
	model       *components.PillButton
	picker      *modelpicker.Picker
	todos       *todoPanel
	sendNow     *giode.ButtonElement
	// box is the card around the editor and toolbar; clicking anywhere in
	// it that isn't a control focuses the editor.
	box giode.Element
}

// takeMessage empties the composer into a user message; ok is false when
// there is nothing to send.
func (c *composer) takeMessage() (llm.Message, bool) {
	text := strings.TrimSpace(c.editor.Text())
	if len(c.attachments) == 0 && text == "" {
		return llm.Message{}, false
	}
	files := make([]attach.Attachment, len(c.attachments))
	for i, p := range c.attachments {
		files[i] = p.Attachment
	}
	msg := attach.BuildMessage(text, files)
	c.editor.SetText("")
	c.attachments = nil
	return msg, true
}

// restoreQueued puts messages that were never delivered back into the
// editor, after anything typed since.
func (c *composer) restoreQueued(messages []llm.Message) {
	texts := []string{}
	if current := c.editor.Text(); !isBlank(current) {
		texts = append(texts, current)
	}
	for _, msg := range messages {
		texts = append(texts, msg.Text())
	}
	c.editor.SetText(strings.Join(texts, "\n\n"))
}

// restore puts an unsent message's text back.
func (c *composer) restore(msg llm.Message) {
	c.editor.SetText(msg.Text())
}

// applySettings follows the send key and text size settings.
func (c *composer) applySettings() {
	c.editor.SubmitOn(components.SubmitMode(c.tab.services.Settings.Chat.SendKey))
	c.editor.Styles(components.MessageFieldStyle(false))
}

func (c *composer) add(att attach.Attachment) {
	c.nextID++
	c.attachments = append(c.attachments, pendingAttachment{id: c.nextID, Attachment: att})
}

func (c *composer) remove(id int) {
	giode.AfterLayout(func() {
		c.attachments = slices.DeleteFunc(c.attachments, func(p pendingAttachment) bool { return p.id == id })
	})
}
