package settingsview

import (
	"github.com/xmhrnx/giode/v2"

	"gocode/ui/core"
	"gocode/ui/theme"
)

// themeGrid shows a card per theme; clicking one applies it.
type themeGrid struct {
	cards []giode.Element
}

func newThemeGrid(s *core.Services) *themeGrid {
	g := &themeGrid{}
	g.cards = append(g.cards, newThemeCard(s, theme.SystemID, "System", theme.Resolve(theme.SystemID)))
	for _, t := range theme.All() {
		g.cards = append(g.cards, newThemeCard(s, t.ID, t.Name, t))
	}
	return g
}
