package chat

import (
	"time"

	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/menu"

	"gocode/internal/agent"
	"gocode/internal/settings"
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
	{agent.ModeFullAccess, "Full access (project folder)", "zap", true},
	{agent.ModeUnrestricted, "Full access, outside the project too", "triangle-alert", true},
	{agent.ModeReadOnly, "Read-only (plan)", "eye", true},
	{agent.ModeAsk, "Chat only, no tools", "message-square", false},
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
	limit := time.Duration(0)
	if minutes := m.tab.services.Settings.Agent.OutsideAccessMinutes; option.mode == agent.ModeUnrestricted && minutes != settings.NoTimeLimit {
		limit = time.Duration(minutes) * time.Minute
		// Redraw when the access ends, so the menu shows the mode it fell back to.
		time.AfterFunc(limit+time.Second, func() { m.tab.services.App.Post(m.tab.changed) })
	}
	m.tab.perms.SetMode(option.mode, limit)
	m.tab.composer.editor.Focus()
}

func (m *modeMenu) Layout(gtx giode.Context) giode.Dimensions {
	return giode.Stack(giode.Styles{}, m.trigger, m.menu).Layout(gtx)
}

// Layout draws the current mode. Full access is drawn in the warning
// color, and access outside the project folder in the danger color with
// when it ends, so neither is left on unnoticed.
func (l modeLabel) Layout(gtx giode.Context) giode.Dimensions {
	option := l.menu.current()
	label, color, background := option.label, theme.Muted, ""
	switch option.mode {
	case agent.ModeFullAccess:
		label, color, background = "Full access", theme.Warning, theme.WarningSoft
	case agent.ModeUnrestricted:
		label, color, background = "Full access + outside project", theme.Danger, theme.DangerSoft
		if until := l.menu.tab.perms.OutsideUntil(); !until.IsZero() {
			label += " · until " + until.Format("15:04")
		}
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
