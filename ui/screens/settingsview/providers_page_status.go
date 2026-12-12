package settingsview

import (
	"context"
	"fmt"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/open"

	"gocode/internal/providers"
	"gocode/ui/theme"
)

func groupTitle(title string) giode.Element {
	return giode.Box(giode.Styles{Padding: giode.Inset{Top: 10, Left: 4}},
		giode.Text(title, giode.Styles{Color: theme.Muted, FontSize: theme.Sizes.Tiny,
			FontWeight: giode.FontWeightSemiBold, TextTransform: giode.TextTransformUppercase}))
}

// keyBadge says whether the provider is ready to use.
func (p *providersPage) keyBadge(def providers.Definition) giode.Element {
	label, color := "No key", theme.Muted
	switch {
	case p.hasKey[def.ID]:
		label, color = "Key saved", theme.Success
	case def.KeyOptional:
		label = "No key needed"
	}
	return giode.Text(label, giode.Styles{Color: color, FontSize: theme.Sizes.Tiny})
}

// testStatus reports the result of the last connection test.
func (p *providersPage) testStatus(id string) giode.Element {
	status := p.services.Models.Status(id)
	text, color := "", theme.Muted
	switch {
	case status.Loading:
		text = "Connecting…"
	case status.Err != nil:
		text, color = status.Err.Error(), theme.Danger
	case p.testing[id]:
		text, color = fmt.Sprintf("Connected · %d models", len(status.Models)), theme.Success
	}
	return giode.Text(text, giode.Styles{Color: color, FontSize: theme.Sizes.Small, MaxLines: 2})
}

func (p *providersPage) test(id string) {
	if def, ok := p.find(id); ok {
		p.testing[id] = true
		p.services.Models.Refresh(def)
	}
}

func (p *providersPage) openURL(url string) {
	go func() {
		if err := open.URL(context.Background(), p.services.App, url); err != nil {
			p.services.Error("Couldn't open the link: " + err.Error())
		}
	}()
}
