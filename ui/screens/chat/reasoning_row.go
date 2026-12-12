package chat

import (
	"github.com/xmhrnx/giode/v2"
)

// reasoningRow shows one segment of the model's reasoning. The first
// segment carries the header, which opens or folds the whole part. It
// starts open, or folded with the "Keep reasoning collapsed" setting.
type reasoningRow struct {
	rowBase
	toggle *giode.PressableElement
}

func newReasoningRow(tab *ChatTab, it item) *reasoningRow {
	r := &reasoningRow{rowBase: rowBase{tab: tab, it: it}}
	r.toggle = giode.Pressable(r.header).Label("Toggle reasoning").
		OnClick(func(giode.ClickEvent) {
			group := r.it.group
			tab.toggledReasoning[group] = !tab.toggledReasoning[group]
		})
	return r
}

func (r *reasoningRow) collapsed() bool {
	return r.tab.services.Settings.Chat.CollapseReasoning != r.tab.toggledReasoning[r.it.group]
}

func (r *reasoningRow) version() int {
	if r.collapsed() {
		return 1
	}
	return 0
}
