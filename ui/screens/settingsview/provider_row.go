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

func (r *providerRow) definition() providers.Definition {
	def, _ := catalog.Find(r.services.Settings, r.id)
	return def
}
