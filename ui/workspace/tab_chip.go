package workspace

import (
	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/styles/properties"

	"gocode/ui/components"
	"gocode/ui/theme"
)

// tabChip is one tab in the strip: icon, title and a close button.
type tabChip struct {
	workspace *Workspace
	strip     *TabStrip
	id        int
	press     *giode.PressableElement
	closer    *components.IconButton
	// width is the chip's width in pixels, for placing a dragged tab.
	width int
}

func newTabChip(s *TabStrip, id int) *tabChip {
	w := s.workspace
	c := &tabChip{workspace: w, strip: s, id: id}
	c.closer = components.NewIconButton("x", "Close tab", func() { w.Close(id) }).SetSize(13)
	c.press = giode.Pressable(c.content).Label("Tab").
		OnClick(func(giode.ClickEvent) { w.activate(id) }).
		OnDragStart(func(giode.DragEvent) { s.startDrag(id) }).
		OnDragMove(func(e giode.DragEvent) { s.moveDrag(id, e.DeltaDp.X) }).
		OnDragEnd(func(giode.DragEvent) { s.endDrag() })
	c.press.Context(newTabMenu(w, id)) // right-click or long-press
	return c
}

func (c *tabChip) Layout(gtx giode.Context) giode.Dimensions {
	dims := c.press.Layout(gtx)
	c.width = dims.Size.X
	return dims
}

func (c *tabChip) content(state giode.PressState) giode.Element {
	index := c.workspace.indexOf(c.id)
	if index < 0 {
		return giode.Box(giode.Styles{})
	}
	tab := c.workspace.entries[index].tab
	c.press.Label(tab.Title())
	active := c.id == c.workspace.activeID
	background, color := "", theme.Muted
	switch {
	case state.Dragging:
		background, color = theme.Raised, theme.Text
	case active:
		background, color = theme.Canvas, theme.Text
	case state.Hovered:
		background, color = theme.Hover, theme.Text
	}
	// The close button is always there, so a click on it can't miss
	// while the pointer moves from the tab onto it; it's faint until the
	// tab is active or hovered.
	c.closer.SetQuiet(!active && !state.Hovered)
	return giode.Row(giode.Styles{
		Align: giode.AlignCenter, Gap: 7, Wrap: giode.WrapNoWrap,
		Padding: giode.Inset{Left: 12, Right: 3}, Height: 30,
		Background: background, BorderRadii: giode.TopCorners(9),
	}, c.icon(tab.Busy(), tab.Icon(), color),
		// Only the title's width is capped: a cap on the whole tab could
		// cut off the close button once each part is rounded to pixels at
		// fractional display scaling.
		c.title(tab.Title(), color),
		c.closer,
	)
}

// minTitleWidth is the narrowest a title is shown; narrower, the tab
// shows only its icon.
const minTitleWidth = 16

// title is the tab's title, as wide as the strip allows.
func (c *tabChip) title(text, color string) giode.Element {
	if c.strip.titleWidth < minTitleWidth {
		return giode.Box(giode.Styles{})
	}
	return giode.Box(giode.Styles{MaxWidth: properties.MaxWidth(c.strip.titleWidth)}, giode.Text(text, giode.Styles{
		Color: color, FontSize: theme.Sizes.Small, FontWeight: giode.FontWeightMedium,
		TextOverflow: giode.TextOverflowEllipsis,
	}))
}

func (c *tabChip) icon(busy bool, name, color string) giode.Element {
	if busy {
		return giode.Spinner(giode.Styles{Width: 13, Height: 13, Color: theme.Primary})
	}
	return theme.Icon(name, 14, color)
}
