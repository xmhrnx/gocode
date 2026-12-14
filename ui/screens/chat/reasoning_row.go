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

func (r *reasoningRow) collapsed() bool {
	return r.tab.services.Settings.Chat.CollapseReasoning != r.tab.toggledReasoning[r.it.group]
}

func (r *reasoningRow) version() int {
	if r.collapsed() {
		return 1
	}
	return 0
}
