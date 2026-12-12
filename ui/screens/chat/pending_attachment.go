package chat

import "gocode/internal/attach"

// pendingAttachment is an attachment waiting in the composer.
type pendingAttachment struct {
	id int
	attach.Attachment
}
