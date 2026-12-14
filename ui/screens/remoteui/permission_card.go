package remoteui

import (
	"unicode"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"

	"gocode/internal/remote/wire"
)

// permissionCard shows the tool call the agent waits on, with answers.
type permissionCard struct {
	app                 *App
	allow, always, deny *giode.ButtonElement
	detail              string
	preview             *scroll.Scroll
}

func (p *permissionCard) answer(decision string) {
	if l := p.app.link; l != nil && l.watching != "" {
		l.act(wire.TypeDecide, wire.Decide{Chat: l.watching, Decision: decision})
	}
}

// lowerFirst lowercases a summary's first letter ("Run make" → "run
// make"), unless it starts an acronym ("NPM install").
func lowerFirst(s string) string {
	runes := []rune(s)
	if len(runes) == 0 || (len(runes) > 1 && unicode.IsUpper(runes[1])) {
		return s
	}
	runes[0] = unicode.ToLower(runes[0])
	return string(runes)
}
