package chat

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/menu"

	"gocode/internal/agent"
	"gocode/ui/theme"
)

// modeOption is one choice in the permission mode menu.
type modeOption struct {
	mode  agent.Mode
	label string
	icon  string
	tools bool
}

// modeMenu picks how much the agent may do without asking.
type modeMenu struct {
	tab     *ChatTab
	menu    *menu.Menu
	trigger giode.Element
}

// modeLabel draws the menu's trigger: the current mode's icon and name.
type modeLabel struct {
	menu *modeMenu
}

var modeOptions = []modeOption{
	{agent.ModeAsk, "Ask before changes", "shield", true},
	{agent.ModeAutoEdit, "Auto-accept edits", "file-pen-line", true},
	{agent.ModeFullAccess, "Full access (changes in the project only)", "zap", true},
	{agent.ModeReadOnly, "Read-only (plan)", "eye", true},
	{agent.ModeChat, "Chat only, no tools", "message-square", false},
}

func newModeMenu(tab *ChatTab) *modeMenu {
	m := &modeMenu{tab: tab, menu: giode.Menu(theme.MenuStyle())}
	for _, option := range modeOptions {
		m.menu.RadioItem(option.label, func() bool { return m.current() == option }, func() { m.choose(option) })
	}
	// The box is made once so it can track hover; its content is drawn
	// fresh each frame from the current mode.
	button := giode.Box(giode.Styles{BorderRadius: 8, Cursor: giode.CursorPointer}, modeLabel{menu: m}).
		OnHover(giode.Styles{Background: theme.Hover})
	m.trigger = m.menu.Trigger(button)
	return m
}

func (m *modeMenu) current() modeOption {
	for _, option := range modeOptions {
		if option.tools == m.tab.useTools && (!option.tools || option.mode == m.tab.perms.Mode()) {
			return option
		}
	}
	return modeOptions[0]
}

func (m *modeMenu) choose(option modeOption) {
	m.tab.useTools = option.tools
	m.tab.perms.SetMode(option.mode)
	m.tab.composer.editor.Focus()
}

func (m *modeMenu) Layout(gtx giode.Context) giode.Dimensions {
	return giode.Stack(giode.Styles{}, m.trigger, m.menu).Layout(gtx)
}

// Layout draws the current mode. Full access is drawn in the warning
// color, so it isn't left on unnoticed.
func (l modeLabel) Layout(gtx giode.Context) giode.Dimensions {
	option := l.menu.current()
	label, color, background := option.label, theme.Muted, ""
	switch option.mode {
	case agent.ModeFullAccess:
		label, color, background = "Full access", theme.Warning, theme.WarningSoft
	}
	if !option.tools {
		color, background = theme.Muted, ""
	}
	return giode.Row(giode.Styles{Align: giode.AlignCenter, Gap: 6, Wrap: giode.WrapNoWrap,
		Padding: giode.SymmetricInset(9, 6), Background: background, BorderRadius: 8},
		theme.Icon(option.icon, 14, color),
		giode.Text(label, giode.Styles{Color: color, FontSize: theme.Sizes.Small, FontWeight: giode.FontWeightMedium}),
		theme.Icon("chevron-down", 12, color),
	).Layout(gtx)
}
