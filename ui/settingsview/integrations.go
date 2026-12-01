package settingsview

import (
	"context"
	"slices"

	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/system/open"
	"github.com/xmhrnx/giode/ui/components/toggle"

	"gocode/internal/integrations"
	"gocode/ui/core"
	"gocode/ui/theme"
)

func integrationEntries(s *core.Services) []entry {
	return []entry{{
		title: "Your Giode apps",
		description: "Apps the agent can open and use when a task needs them: it drives their windows as you would, and uses the tools they add. " +
			"It asks first, like for commands. GoCode finds the ones installed; switch one off to keep the agent out of it.",
		keywords: "integrations apps giode mcp godownload design litecode orchard gopdf anyfile goencode touchup sonora crucible goplay serverus middleman easysend mssg cipherbox",
		wide:     true,
		control:  newIntegrationsList(s),
	}}
}

// integrationsList shows each app: what it is, whether it's installed,
// and a switch.
type integrationsList struct {
	services *core.Services
	rows     []*integrationRow
}

func newIntegrationsList(s *core.Services) *integrationsList {
	l := &integrationsList{services: s}
	for _, app := range integrations.Catalog {
		l.rows = append(l.rows, newIntegrationRow(s, app))
	}
	return l
}

func (l *integrationsList) Layout(gtx giode.Context) giode.Dimensions {
	children := make([]giode.Element, 0, len(l.rows))
	for _, r := range l.rows {
		children = append(children, r)
	}
	return giode.Stack(giode.Styles{Width: -1, Gap: 14}, children...).Layout(gtx)
}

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

func (r *integrationRow) Layout(gtx giode.Context) giode.Dimensions {
	status, color := "Not installed", theme.Faint
	control := giode.Element(r.get)
	switch {
	case r.path != "" && r.services.Apps != nil && r.services.Apps.Running(r.app.ID):
		status, color, control = "Open for the agent", theme.Success, r.on
	case r.path != "":
		status, color, control = "Installed", theme.Muted, r.on
	}
	return giode.Row(giode.Styles{Width: -1, Gap: 12, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
		giode.Stack(giode.Styles{Gap: 2, FlexGrow: 1},
			giode.Row(giode.Styles{Gap: 8, Align: giode.AlignCenter},
				giode.Text(r.app.Name, giode.Styles{Color: theme.Text, FontWeight: giode.FontWeightMedium}),
				giode.Text(status, giode.Styles{Color: color, FontSize: theme.Sizes.Tiny})),
			giode.Text(r.app.About, giode.Styles{Color: theme.Muted, FontSize: theme.Sizes.Small})),
		control,
	).Layout(gtx)
}
