package chat

import (
	"github.com/xmhrnx/giode/v2"

	"gocode/internal/llm"
	"gocode/ui/theme"
)

// toolRow shows one tool call: what it does, its status, and, expanded,
// its output or diff.
type toolRow struct {
	rowBase
	expanded bool
	header   *giode.PressableElement
	copy     giode.Element
	// tip suggests GoDownload under downloads, when it isn't installed.
	tip *goDownloadTip
}

func newToolRow(tab *ChatTab, it item) *toolRow {
	r := &toolRow{rowBase: rowBase{tab: tab, it: it}, expanded: tab.services.Settings.Chat.ExpandToolOutput}
	r.header = giode.Pressable(r.headerContent).Label("Toggle tool output").
		OnClick(func(giode.ClickEvent) { r.expanded = !r.expanded })
	r.copy = giode.CopyButton(func() string {
		if result := tab.toolResult(r.call().ID); result != nil {
			return result.Content
		}
		return ""
	}, giode.Styles{Color: theme.Muted})
	if r.call().Name == "download_file" {
		r.tip = newGoDownloadTip(tab)
	}
	return r
}

func (r *toolRow) version() int {
	if r.expanded {
		return 1
	}
	return 0
}

func (r *toolRow) call() llm.ToolCall {
	part, ok := r.tab.part(r.it)
	if !ok || part.ToolCall == nil {
		return llm.ToolCall{}
	}
	return *part.ToolCall
}
