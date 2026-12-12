package agenttools

import (
	"strings"
	"time"
)

type storedSession struct {
	ID       string          `json:"id"`
	Title    string          `json:"title"`
	Updated  time.Time       `json:"updated"`
	Model    string          `json:"model"`
	WorkDir  string          `json:"work_dir"`
	Messages []storedMessage `json:"messages"`
}

type storedMessage struct {
	Role  string       `json:"role"`
	Parts []storedPart `json:"parts"`
}

type storedPart struct {
	Kind       string        `json:"kind"`
	Text       string        `json:"text"`
	ToolResult *storedResult `json:"tool_result"`
}

type storedResult struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}

// sessionSnippet finds the first matching text and returns a compact
// excerpt around it. The model needs the decision, not the transcript.
func sessionSnippet(sess *storedSession, folded string) string {
	if strings.Contains(strings.ToLower(sess.Title+" "+sess.WorkDir+" "+sess.Model), folded) {
		return clipSnippet(sess.Title + " · " + sess.WorkDir)
	}
	for _, msg := range sess.Messages {
		for _, part := range msg.Parts {
			text := part.Text
			if part.ToolResult != nil {
				text = part.ToolResult.Content
			}
			if i := strings.Index(strings.ToLower(text), folded); i >= 0 {
				return excerpt(text, i, len(folded))
			}
		}
	}
	return ""
}

func excerpt(text string, at, length int) string {
	start := max(0, at-80)
	end := min(len(text), at+length+120)
	snippet := strings.Join(strings.Fields(text[start:end]), " ")
	if start > 0 {
		snippet = "…" + snippet
	}
	if end < len(text) {
		snippet += "…"
	}
	return snippet
}

func clipSnippet(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	if len(text) > 200 {
		text = text[:200] + "…"
	}
	return text
}
