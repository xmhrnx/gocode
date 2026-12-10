package agent

import (
	"errors"
	"slices"
	"strings"

	"gocode/internal/llm"
)

// Keep only the latest two tool images on the wire. Older tool text stays in
// context and the stored conversation is never changed.
func boundToolImages(history []llm.Message, textOnly bool) []llm.Message {
	keep := 2
	if textOnly {
		keep = 0
	}
	out := history
	copied := false
	for i := len(history) - 1; i >= 0; i-- {
		parts := history[i].Parts
		cloned := false
		for j := len(parts) - 1; j >= 0; j-- {
			result := parts[j].ToolResult
			if result == nil || result.Image == nil {
				continue
			}
			if keep > 0 {
				keep--
				continue
			}
			if !copied {
				out, copied = slices.Clone(history), true
			}
			if !cloned {
				out[i].Parts, cloned = slices.Clone(parts), true
			}
			text := *result
			text.Image = nil
			text.Content += "\n[Tool image omitted. Use the textual result.]"
			out[i].Parts[j].ToolResult = &text
		}
	}
	return out
}

func unsupportedToolImage(err error) bool {
	var api *llm.APIError
	if !errors.As(err, &api) || (api.StatusCode != 400 && api.StatusCode != 422) {
		return false
	}
	msg := strings.ToLower(api.Message)
	return (strings.Contains(msg, "image") || strings.Contains(msg, "vision")) &&
		(strings.Contains(msg, "not support") || strings.Contains(msg, "unsupported") ||
			strings.Contains(msg, "text only") || strings.Contains(msg, "text-only"))
}
