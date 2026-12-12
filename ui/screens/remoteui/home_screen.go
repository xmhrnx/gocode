package remoteui

import (
	"github.com/xmhrnx/giode/v2"

	"gocode/ui/theme"
)

// homeScreen lists the paired desktops.
type homeScreen struct {
	app    *App
	pair   *giode.ButtonElement
	allow  *giode.ButtonElement
	rows   map[string]*desktopRow
	scroll giode.Element
}

func newHomeScreen(a *App) *homeScreen {
	h := &homeScreen{app: a, rows: map[string]*desktopRow{}}
	h.pair = wideButton("Pair with a computer", func() { a.pairing.reset(); a.router.Push("/pair") })
	h.allow = giode.Button("Let another device control this computer", giode.Styles{Width: -1, BorderColor: theme.Border,
		Color: theme.Text, BorderRadius: 10, Padding: giode.SymmetricInset(18, 12)}).Variant(giode.VariantOutlined).OnClick(func() { a.router.Push("/host"); a.hostPair.start() })
	h.scroll = giode.Scroll(h.list, giode.Styles{Width: -1, Height: -1})
	return h
}
