package chat

import (
	"github.com/xmhrnx/giode/v2"
)

// emptyState greets a new chat with starter prompts.
type emptyState struct {
	tab      *ChatTab
	starters []giode.Element
	entrance *giode.KeyframeAnimation
}

var starterPrompts = []struct{ icon, label, prompt string }{
	{"book-open", "Explain this codebase", "Give me a concise tour of this codebase: its purpose, structure, main entry points and how the pieces fit together."},
	{"search", "Find and fix a bug", "There's a bug: "},
	{"circle-check", "Write tests", "Write tests for "},
	{"git-branch", "Review my changes", "Review the uncommitted changes in this repository (git diff) for bugs and risky code."},
}
