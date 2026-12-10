package settingsview

import (
	"gocode/internal/settings"
	"gocode/ui/core"
)

func chatEntries(s *core.Services) []entry {
	c := &s.Settings.Chat
	sendKeys := []option[settings.SendKey]{
		{settings.SendEnter, "Enter"},
		{settings.SendCtrlEnter, "Ctrl/⌘ + Enter"},
	}
	return []entry{
		{title: "Send message with", description: "Shift+Enter always inserts a new line. With Ctrl/⌘+Enter, plain Enter inserts one too, so a message can't go out by accident.",
			keywords: "send key enter shift ctrl newline submit keyboard", control: choice(s, &c.SendKey, sendKeys)},
		{title: "Show reasoning", description: "Show the model's thinking above its answer.",
			keywords: "thinking reasoning thoughts", control: switchControl(s, &c.ShowReasoning)},
		{title: "Keep reasoning collapsed", description: "Show only a \"Thinking…\" line for the model's thinking; click it to open it.",
			keywords: "thinking reasoning thoughts collapse fold expand", control: switchControl(s, &c.CollapseReasoning)},
		{title: "Expand tool output", description: "Show each tool call's output or diff without clicking it.",
			keywords: "tool output diff expand", control: switchControl(s, &c.ExpandToolOutput)},
		{title: "Show token usage and cost", description: "Show tokens, cache hits, and known model costs in the chat header. Est. uses listed token rates. A plus sign means some calls could not be priced.",
			keywords: "tokens usage cost cache", control: switchControl(s, &c.ShowTokenUsage)},
		{title: "Largest attachment (MB)", description: "Files and images above this size are refused.",
			keywords: "attachment upload file image size limit", control: number(s, &c.MaxAttachmentMB, 1, 200)},
		{title: "Largest inlined text file (KB)", description: "Text files up to this size are sent in full; larger ones should be read by the agent.",
			keywords: "attachment text file inline size limit", control: number(s, &c.InlineTextFilesKB, 1, 4096)},
	}
}
