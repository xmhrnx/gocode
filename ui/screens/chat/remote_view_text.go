package chat

import (
	"strings"

	"gocode/internal/llm"
)

// userText is a user message's text, with attachments by name.
func userText(msg llm.Message) string {
	var parts []string
	for _, part := range msg.Parts {
		switch {
		case part.Kind == llm.PartText:
			parts = append(parts, part.Text)
		case part.Kind == llm.PartDocument && part.Document != nil:
			parts = append(parts, "📎 "+part.Document.Name)
		case part.Kind == llm.PartImage:
			parts = append(parts, "📎 image")
		}
	}
	return strings.Join(parts, "\n")
}

// clipText keeps a device's copy of a long text to its start.
func clipText(text string) string {
	if len(text) <= remoteText {
		return text
	}
	cut := remoteText
	for cut > 0 && !utf8Start(text[cut]) {
		cut--
	}
	return text[:cut] + "\n…"
}

// clipEnd keeps a device's copy of a long text to its end, for
// reasoning, whose latest lines matter while it streams.
func clipEnd(text string) string {
	if len(text) <= remoteText {
		return text
	}
	cut := len(text) - remoteText
	for cut < len(text) && !utf8Start(text[cut]) {
		cut++
	}
	return "…" + text[cut:]
}

func utf8Start(b byte) bool { return b&0xC0 != 0x80 }
