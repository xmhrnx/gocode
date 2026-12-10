package chat

import (
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/menu"

	"gocode/internal/llm"
	"gocode/ui/theme"
)

// effortMenu picks how hard reasoning models think in this chat. It offers
// the levels the chat's model takes, when its provider says which; every
// level otherwise.
type effortMenu struct {
	tab     *ChatTab
	menu    *menu.Menu
	trigger giode.Element
	// levels are the levels the menu was last built with, joined.
	levels string
	built  bool
}

// effortLabel draws the menu's trigger: the current effort.
type effortLabel struct {
	menu *effortMenu
}

func newEffortMenu(tab *ChatTab) *effortMenu {
	m := &effortMenu{tab: tab, menu: giode.Menu(theme.MenuStyle())}
	button := giode.Box(giode.Styles{BorderRadius: 8, Cursor: giode.CursorPointer}, effortLabel{menu: m}).
		OnHover(giode.Styles{Background: theme.Hover})
	m.trigger = m.menu.Trigger(button)
	m.rebuild()
	return m
}

// rebuild fills the menu with the current model's levels when they changed.
func (m *effortMenu) rebuild() {
	levels := m.tab.effortLevels()
	key := strings.Join(levels, ",")
	if m.built && key == m.levels {
		return
	}
	m.built, m.levels = true, key
	m.menu.Clear()
	m.add("", "Model default")
	if len(levels) > 0 {
		m.add(llm.EffortOff, "Off")
	}
	for _, level := range levels {
		m.add(level, llm.EffortLabel(level))
	}
	if len(levels) == 0 {
		m.menu.DisabledItem("This model has no effort setting")
	}
}

func (m *effortMenu) add(value, label string) {
	m.menu.RadioItem(label, func() bool { return m.tab.requestEffort() == value }, func() {
		m.tab.effort = value
		m.tab.composer.editor.Focus()
	})
}

func (m *effortMenu) Layout(gtx giode.Context) giode.Dimensions {
	m.rebuild()
	return giode.Stack(giode.Styles{}, m.trigger, m.menu).Layout(gtx)
}

func (l effortLabel) Layout(gtx giode.Context) giode.Dimensions {
	label := "Thinking: default"
	if effort := l.menu.tab.requestEffort(); effort != "" {
		label = "Thinking: " + strings.ToLower(llm.EffortLabel(effort))
	}
	return giode.Row(giode.Styles{Align: giode.AlignCenter, Gap: 6, Wrap: giode.WrapNoWrap,
		Padding: giode.SymmetricInset(9, 6)},
		theme.Icon("brain", 14, theme.Muted),
		giode.Text(label, giode.Styles{Color: theme.Muted, FontSize: theme.Sizes.Small, FontWeight: giode.FontWeightMedium}),
		theme.Icon("chevron-down", 12, theme.Muted),
	).Layout(gtx)
}
