package chat

import (
	"github.com/xmhrnx/giode/v2"

	"gocode/internal/llm"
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
