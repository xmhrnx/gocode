package settingsview

import (
	"gocode/internal/prompts"
	"gocode/ui/core"
)

func promptEntries(s *core.Services) []entry {
	p := &s.Settings.Prompts
	return []entry{
		{title: "Your rules", description: "Added to every agent prompt: coding style, tools to prefer, things to avoid.",
			keywords: "custom instructions rules system prompt", wide: true,
			control: promptEditor(s, &p.CustomRules, "", "e.g. Use pnpm, not npm. Prefer table-driven tests.")},
		{title: "Agent prompt", description: "The system prompt for chats with tools. Placeholders: {{workdir}}, {{os}}, {{shell}}, {{date}}.",
			keywords: "system prompt agent instructions", wide: true,
			control: promptEditor(s, &p.Agent, prompts.DefaultAgent(), "")},
		{title: "Chat prompt", description: "The system prompt for chats without tools.",
			keywords: "system prompt chat no tools", wide: true,
			control: promptEditor(s, &p.Chat, prompts.DefaultChat(), "")},
		{title: "Compaction prompt", description: "Asks the model to summarize a conversation when its context is compacted.",
			keywords: "compact compaction summary prompt context", wide: true,
			control: promptEditor(s, &p.Compact, prompts.DefaultCompact(), "")},
		{title: "Title prompt", description: "Asks the model to name a chat after its first message.",
			keywords: "title prompt naming", wide: true,
			control: promptEditor(s, &p.Title, prompts.DefaultTitle(), "")},
	}
}
