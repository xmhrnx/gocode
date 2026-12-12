package modelpicker

import (
	"github.com/xmhrnx/giode/v2"
)

// listView builds the provider list or the open provider's models.
func (p *Picker) listView() giode.Element {
	if p.providerID != "" {
		return p.modelsView()
	}
	return p.providersView()
}
