package settingsview

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/xmhrnx/giode/v2/ui/components/toggle"

	"gocode/internal/integrations"
	"gocode/ui/core"
)

// integrationRow is one app.
type integrationRow struct {
	services *core.Services
	app      integrations.App
	path     string
	on       *toggle.Switch
	get      *giode.ButtonElement
}
