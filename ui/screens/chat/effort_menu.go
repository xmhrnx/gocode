package chat

import (
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/menu"

	"gocode/internal/llm"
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
