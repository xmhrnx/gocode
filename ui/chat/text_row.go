package chat

import (
	"context"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/open"
	_ "github.com/xmhrnx/giode/v2/ui/formula" // typesets the math in replies

	"gocode/ui/components"
	"gocode/ui/theme"
)

// textRow shows assistant text as Markdown. At the end of a turn it adds
// copy and retry actions.
type textRow struct {
	rowBase
	copy  giode.Element
	retry *components.IconButton
}

func newTextRow(tab *ChatTab, it item) *textRow {
	r := &textRow{rowBase: rowBase{tab: tab, it: it}}
	r.copy = giode.CopyButton(func() string { return tab.turnText(r.it.message) }, giode.Styles{Color: theme.Muted})
	r.retry = components.NewIconButton("rotate-cw", "Retry", tab.retry).SetSize(14)
	return r
}

func (r *textRow) version() int {
	if r.it.turnEnd {
		return 1
	}
	return 0
}

func (r *textRow) Layout(gtx giode.Context) giode.Dimensions {
	text := r.it.text
	if !r.it.draft {
		part, _ := r.tab.part(r.it)
		text = part.Text
	}
	if isBlank(text) {
		return giode.Dimensions{}
	}
	children := []giode.Element{markdown(r.tab, text)}
	if r.it.turnEnd && r.tab.run == nil {
		children = append(children, giode.Row(giode.Styles{Gap: 2, Align: giode.AlignCenter, Margin: giode.Inset{Left: -6}},
			r.copy, r.retry, turnStatsLabel(r.tab, r.it.message)))
	}
	return giode.Stack(giode.Styles{Width: -1, Gap: 6, Padding: giode.SymmetricInset(0, 6)}, children...).Layout(gtx)
}

// markdown renders assistant text in the chat's style.
func markdown(tab *ChatTab, text string) giode.Element {
	return giode.Markdown(text, giode.MarkdownOptions{
		Styles:         theme.Body(),
		CodeFont:       theme.CodeFont,
		CodeBackground: theme.CodeBack,
		Math:           true,
		OnLink: func(url string) {
			go func() {
				if err := open.URL(context.Background(), tab.services.App, url); err != nil {
					tab.services.Error("Couldn't open the link: " + err.Error())
				}
			}()
		},
	})
}
