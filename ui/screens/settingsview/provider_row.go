package settingsview

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/toggle"

	"gocode/internal/catalog"
	"gocode/internal/providers"
	"gocode/ui/core"
)

// providerRow is one provider in the list: an on/off switch, its name and
// key status; clicking it opens its editor.
type providerRow struct {
	services *core.Services
	page     *providersPage
	id       string
	enabled  *toggle.Switch
	header   *giode.PressableElement
	editor   *providerEditor
	expanded bool
}

func newProviderRow(page *providersPage, def providers.Definition) *providerRow {
	s := page.services
	r := &providerRow{services: s, page: page, id: def.ID}
	r.enabled = giode.Input.Switch("")
	r.enabled.SetChecked(catalog.Enabled(s.Settings, def.ID))
	r.enabled.OnChange(func(on bool) {
		providerSettings(s, def.ID).Enabled = on
		s.SettingsChanged()
		if on {
			if current, ok := catalog.Find(s.Settings, def.ID); ok {
				s.Models.Refresh(current)
			}
		}
	})
	r.header = giode.Pressable(r.headerContent).Label(def.Name).OnClick(func(giode.ClickEvent) { r.expanded = !r.expanded })
	r.editor = newProviderEditor(page, def)
	return r
}

func (r *providerRow) definition() providers.Definition {
	def, _ := catalog.Find(r.services.Settings, r.id)
	return def
}
