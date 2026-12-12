package chat

import (
	"strings"

	"github.com/xmhrnx/giode/v2"

	"gocode/internal/attach"
	"gocode/ui/components"
)

// attachmentChip shows an attachment waiting in the composer, with a
// button that removes it.
type attachmentChip struct {
	attachment pendingAttachment
	thumbnail  giode.Element
	remove     *components.IconButton
}

func newAttachmentChip(c *composer, att pendingAttachment) *attachmentChip {
	chip := &attachmentChip{attachment: att}
	chip.remove = components.NewIconButton("x", "Remove", func() { c.remove(att.id) }).SetSize(12)
	if att.Thumbnail != nil {
		chip.thumbnail = giode.Image(att.Thumbnail, giode.Styles{Width: 28, Height: 28, Fit: giode.FitCover, BorderRadius: 5})
	}
	return chip
}

func fileIcon(kind attach.Kind, mediaType string) string {
	switch {
	case kind == attach.KindImage:
		return "image"
	case strings.HasPrefix(mediaType, "audio/"):
		return "file-audio"
	case strings.HasPrefix(mediaType, "video/"):
		return "file-video-camera"
	case kind == attach.KindDocument:
		return "file"
	}
	return "file-text"
}
