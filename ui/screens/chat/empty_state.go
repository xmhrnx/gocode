package chat

import (
	"github.com/xmhrnx/giode/v2"
	"time"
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

func newEmptyState(tab *ChatTab) *emptyState {
	e := &emptyState{tab: tab, entrance: giode.Keyframes(180*time.Millisecond,
		giode.Keyframe{At: 0, Styles: giode.Styles{Opacity: 0.35}},
		giode.Keyframe{At: 1, Styles: giode.Styles{Opacity: 1}},
	).Easing(giode.EaseOut)}
	for _, s := range starterPrompts {
		e.starters = append(e.starters, giode.Pressable(func(state giode.PressState) giode.Element {
			return starterChip(s.icon, s.label, state.Hovered)
		}).Label(s.label).OnClick(func(giode.ClickEvent) {
			tab.composer.editor.SetText(s.prompt)
			tab.composer.editor.Focus()
		}))
	}
	return e
}
