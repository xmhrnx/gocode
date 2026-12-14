package modelpicker

import (
	"fmt"

	"github.com/xmhrnx/giode/v2"

	"gocode/internal/catalog"
)

// recentRows lists recently used models that are still available.
func (p *Picker) recentRows(query string) []giode.Element {
	var rows []giode.Element
	models := &p.services.Settings.Models
	for _, ref := range models.Recent {
		parsed := catalog.ParseRef(ref)
		def, ok := catalog.Find(p.services.Settings, parsed.Provider)
		if !ok || !catalog.Enabled(p.services.Settings, def.ID) || models.IsHidden(ref) || !matches(query, def.Name+" "+parsed.Model) {
			continue
		}
		rows = append(rows, p.modelRow("recent:"+ref, ref, parsed.Model, def.Name))
	}
	return rows
}

// providerDetail describes the provider's model list: its size, or why
// it isn't there.
func (p *Picker) providerDetail(id string) string {
	status := p.services.Models.Status(id)
	def, _ := catalog.Find(p.services.Settings, id)
	switch {
	case status.Loading:
		return "loading…"
	case status.Err != nil:
		return "couldn't list models"
	}
	return fmt.Sprintf("%d models", len(p.services.Models.Models(def)))
}

func noProvidersText(query string) string {
	if query != "" {
		return "No providers match “" + query + "”."
	}
	return "No providers are enabled yet. Add a key or a local server in Settings → Providers."
}
