package workspace

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/elements"

	"gocode/ui/components"
	"gocode/ui/theme"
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
	// minTitleWidth is the narrowest a title is shown; narrower, tabs
	// show only their icons.
	minTitleWidth = 24
)

// NewTabStrip returns the tab strip for w.
func NewTabStrip(w *Workspace) *TabStrip {
	return &TabStrip{
		workspace: w,
		chips:     giode.NewKeyedCache[int, *tabChip](),
		newChat:   components.NewIconButton("plus", "New chat  ("+giode.FormatShortcut("Mod+T")+")", func() { w.OpenChat("", "") }),
	}
}

// Layout lays the strip out. With room, every tab shows its whole title
// (up to maxTitleWidth); with less, the titles narrow to share what's
// left, then disappear; with less still, the strip shows the run of tabs
// around the active one that fits.
func (s *TabStrip) Layout(gtx giode.Context) giode.Dimensions {
	entries := s.workspace.entries
	first, last := s.fit(gtx, gtx.Constraints.Max.X)
	items := make([]giode.Element, 0, last-first+1)
	for _, e := range entries[first:last] {
		items = append(items, s.chip(e.id))
	}
	items = append(items, s.newChat)
	return giode.Row(giode.Styles{
		Align: giode.AlignEnd, Gap: 2, Wrap: giode.WrapNoWrap, Height: -1,
		Padding: giode.Inset{Left: 8}, Overflow: giode.OverflowHidden,
	}, items...).Layout(gtx)
}

// fit sets titleWidth for room pixels and returns the range of tabs that
// show.
func (s *TabStrip) fit(gtx giode.Context, room int) (first, last int) {
	entries := s.workspace.entries
	n := len(entries)
	if n == 0 {
		s.titleWidth = maxTitleWidth
		return 0, 0
	}
	gap := px(gtx, 2)
	// A tab without its title, and the + button with the strip's padding.
	s.titleWidth = 0
	bare := elements.Measure(gtx, s.chip(entries[0].id)).Size.X
	fixed := px(gtx, 8) + elements.Measure(gtx, s.newChat).Size.X
	titles := make([]int, n)
	for i, e := range entries {
		titles[i] = s.titleWidthOf(gtx, e.tab.Title())
	}
	// The widest cap on titles (in dp) that fits. A tab without its title
	// keeps the empty slot and its gaps, so a title adds just its width.
	width := func(capPx int) int {
		w := fixed + n*(bare+gap)
		for _, t := range titles {
			if capPx >= px(gtx, minTitleWidth) {
				w += min(t, capPx)
			}
		}
		return w
	}
	for c := maxTitleWidth; c >= minTitleWidth; c -= 2 {
		if width(px(gtx, c)) <= room+px(gtx, 2) { // rounding: a pixel or two isn't a squeeze
			s.titleWidth = c
			return 0, n
		}
	}
	// Icons only: show as many as fit, keeping the active tab in view.
	fits := max(1, (room-fixed)/(bare+gap))
	if fits >= n {
		return 0, n
	}
	active := s.workspace.indexOf(s.workspace.activeID)
	first = min(max(0, active-fits/2), n-fits)
	return first, first + fits
}

// titleWidthOf is how wide a title is drawn whole, in pixels.
func (s *TabStrip) titleWidthOf(gtx giode.Context, title string) int {
	return elements.Measure(gtx, giode.Text(title, giode.Styles{FontSize: theme.Sizes.Small,
		FontWeight: giode.FontWeightMedium})).Size.X
}
func (s *TabStrip) chip(id int) *tabChip {
	return s.chips.Get(id, func() *tabChip { return newTabChip(s, id) })
}

// px converts dp to pixels at the window's scale.
func px(gtx giode.Context, dp int) int { return int(float32(dp)*gtx.Metric.PxPerDp + 0.5) }
