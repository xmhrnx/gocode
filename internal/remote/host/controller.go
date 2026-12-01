package host

import "gocode/internal/remote/wire"

// Controller is the desktop app as a paired device sees it. device is
// the asking device's key (secure.EncodeKey): a device only sees and
// touches the chats shared with it. The methods are called from the
// host's goroutines; an implementation does the work on its UI goroutine
// and waits for it.
type Controller interface {
	// Chats lists the chats shared with device, newest first.
	Chats(device string) wire.ChatList
	// Chat returns a chat's view: its latest rows, or with full every
	// row; false when no such chat is shared with device.
	Chat(device, id string, full bool) (wire.ChatView, bool)
	// Send sends a prompt to a chat, opening it in a tab if it isn't.
	Send(device, id, text string) error
	Stop(device, id string) error
	Decide(device string, d wire.Decide) error
	// New starts a chat with a first prompt and returns its ID.
	New(device string, c wire.NewChat) (string, error)
}
