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
