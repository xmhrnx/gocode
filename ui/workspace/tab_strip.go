package workspace

import (
	"github.com/xmhrnx/giode"

	"gocode/ui/components"
)

// TabStrip shows the open tabs and the buttons that open new ones. It
// lives in the window's title bar.
type TabStrip struct {
	workspace *Workspace
	chips     *giode.KeyedCache[int, *tabChip]
	newChat   *components.IconButton
	drag      *tabDrag
	// titleWidth is the widest a tab's title may be this frame, in dp:
	// tabs narrow to fit the room the title bar gives the strip.
	titleWidth int
}

const (
	// maxTitleWidth is a tab title's width when there is room.
	maxTitleWidth = 150
	// tabChrome is a tab's width besides its title, in dp: its padding,
	// icon, close button and the gaps; newChatWidth is the + button's.
	tabChrome    = 66
	newChatWidth = 36
)

// NewTabStrip returns the tab strip for w.
func NewTabStrip(w *Workspace) *TabStrip {
	return &TabStrip{
		workspace: w,
		chips:     giode.NewKeyedCache[int, *tabChip](),
		newChat:   components.NewIconButton("plus", "New chat  ("+giode.FormatShortcut("Mod+T")+")", func() { w.OpenChat("", "") }),
	}
}

// Layout lays the strip out.
func (s *TabStrip) Layout(gtx giode.Context) giode.Dimensions {
	items := make([]giode.Element, 0, len(s.workspace.entries)+1)
	for _, e := range s.workspace.entries {
		id := e.id
		items = append(items, s.chip(id))
	}
	items = append(items, s.newChat)
	s.titleWidth = fitTitles(int(gtx.Metric.PxToDp(gtx.Constraints.Max.X)), len(s.workspace.entries))
	return giode.Row(giode.Styles{
		Align: giode.AlignEnd, Gap: 2, Wrap: giode.WrapNoWrap, Height: -1,
		Padding: giode.Inset{Left: 8}, Overflow: giode.OverflowHidden,
	}, items...).Layout(gtx)
}

// fitTitles returns how wide each of n tab titles may be for the strip
// to fit in width dp: the full width when there's room, else what's left
// shared out, down to none (the tabs then show their icons, and the
// strip cuts off the last ones).
func fitTitles(width, n int) int {
	if n == 0 {
		return maxTitleWidth
	}
	room := width - 8 - newChatWidth - n*(tabChrome+2)
	return max(0, min(maxTitleWidth, room/n))
}

func (s *TabStrip) chip(id int) *tabChip {
	return s.chips.Get(id, func() *tabChip { return newTabChip(s, id) })
}
