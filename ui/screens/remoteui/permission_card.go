package remoteui

import (
	"unicode"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"

	"gocode/internal/remote/wire"
	"gocode/ui/theme"
)

// permissionCard shows the tool call the agent waits on, with answers.
type permissionCard struct {
	app                 *App
	allow, always, deny *giode.ButtonElement
	detail              string
	preview             *scroll.Scroll
}

func newPermissionCard(a *App) *permissionCard {
	p := &permissionCard{app: a}
	p.allow = primaryButton("Allow", func() { p.answer(wire.DecisionAllow) })
	p.always = outlineButton("Always allow", func() { p.answer(wire.DecisionAlways) })
	p.deny = outlineButton("Deny", func() { p.answer(wire.DecisionDeny) })
	p.preview = giode.Scroll(func() giode.Element {
		return giode.Text(p.detail, giode.Styles{Color: theme.Muted, FontSize: theme.Sizes.Small, FontFamily: theme.CodeFont})
	}).Axis(scroll.Vertical | scroll.Horizontal).FitContent(true)
	return p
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
