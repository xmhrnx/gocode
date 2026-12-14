package chat

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/menu"

	"gocode/internal/agent"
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
var modeOptions = []modeOption{
	{agent.ModeAsk, "Ask before changes", "shield", true},
	{agent.ModeAutoEdit, "Auto-accept edits", "file-pen-line", true},
	{agent.ModeFullAccess, "Full access (changes in the project only)", "zap", true},
	{agent.ModeReadOnly, "Read-only (plan)", "eye", true},
	{agent.ModeChat, "Chat only, no tools", "message-square", false},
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
