package chat

// searchRow shows a search the provider ran itself, such as Claude's web
// search; its results are kept for the model, not shown.
type searchRow struct {
	rowBase
}

func newSearchRow(tab *ChatTab, it item) *searchRow { return &searchRow{rowBase{tab: tab, it: it}} }

func (r *searchRow) version() int { return 0 }
