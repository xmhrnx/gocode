package session

import "slices"

// Sharing is who a chat is shared with through remote access. Nil means
// the default: every paired device when chats are shared by default,
// else none.
type Sharing struct {
	// Off keeps the chat from every device.
	Off bool `json:"off,omitempty"`
	// Devices, when set, limits the chat to these paired devices (their
	// keys).
	Devices []string `json:"devices,omitempty"`
}

// SharedWith reports whether a chat with sharing s is shared with the
// device with key, given the default for chats that don't say.
func SharedWith(s *Sharing, device string, byDefault bool) bool {
	switch {
	case s == nil:
		return byDefault
	case s.Off:
		return false
	case len(s.Devices) > 0:
		return slices.Contains(s.Devices, device)
	}
	return true
}
