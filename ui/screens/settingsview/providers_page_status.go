package settingsview

import (
	"context"

	"github.com/xmhrnx/giode/v2/system/open"
)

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
