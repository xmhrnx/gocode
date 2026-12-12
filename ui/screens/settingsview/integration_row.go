package settingsview

import (
	"context"
	"slices"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/open"
	"github.com/xmhrnx/giode/v2/ui/components/toggle"

	"gocode/internal/integrations"
	"gocode/ui/core"
	"gocode/ui/theme"
)

// integrationRow is one app.
type integrationRow struct {
	services *core.Services
	app      integrations.App
	path     string
	on       *toggle.Switch
	get      *giode.ButtonElement
}

func newIntegrationRow(s *core.Services, app integrations.App) *integrationRow {
	r := &integrationRow{services: s, app: app, path: integrations.Find(app)}
	r.on = giode.Input.Switch("")
	r.on.SetChecked(!slices.Contains(s.Settings.Integrations.Disabled, app.ID))
	r.on.OnChange(func(on bool) {
		disabled := slices.DeleteFunc(slices.Clone(s.Settings.Integrations.Disabled), func(id string) bool { return id == app.ID })
		if !on {
			disabled = append(disabled, app.ID)
		}
		s.Settings.Integrations.Disabled = disabled
		s.SettingsChanged()
	})
	r.get = giode.Button("Get it", giode.Styles{BorderColor: theme.Border, Color: theme.Text, BorderRadius: 8,
		FontSize: theme.Sizes.Small, Padding: giode.SymmetricInset(12, 5)}).Variant(giode.VariantOutlined).OnClick(func() {
		go func() {
			if err := open.URL(context.Background(), s.App, app.ReleasesURL()); err != nil {
				s.Error("Couldn't open the link: " + err.Error())
			}
		}()
	})
	return r
}
