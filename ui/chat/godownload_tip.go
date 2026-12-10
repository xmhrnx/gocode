package chat

import (
	"context"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/open"

	"gocode/internal/integrations"
	"gocode/ui/components"
	"gocode/ui/theme"
)

// goDownloadTip suggests GoDownload, once, under a download the agent
// made while it isn't installed.
type goDownloadTip struct {
	tab   *ChatTab
	get   *giode.PressableElement
	close *components.IconButton
	// installed is whether GoDownload was found when the row was made.
	installed bool
}

func newGoDownloadTip(tab *ChatTab) *goDownloadTip {
	app, _ := integrations.Lookup("godownload")
	t := &goDownloadTip{tab: tab, installed: integrations.Find(app) != ""}
	services := tab.services
	t.get = giode.Pressable(func(state giode.PressState) giode.Element {
		color := theme.Primary
		if state.Hovered {
			color = theme.Text
		}
		return giode.Text("Install?", giode.Styles{Color: color, FontSize: theme.Sizes.Small})
	}).Label("Get GoDownload").OnClick(func(giode.ClickEvent) {
		go func() {
			if err := open.URL(context.Background(), services.App, app.ReleasesURL()); err != nil {
				services.Error("Couldn't open the link: " + err.Error())
			}
		}()
	})
	t.close = components.NewIconButton("x", "Don't suggest it again", func() {
		services.Settings.Integrations.HideGoDownloadTip = true
		services.SettingsChanged()
	}).SetSize(12).SetQuiet(true)
	return t
}

// shows reports whether the tip belongs under this row.
func (t *goDownloadTip) shows() bool {
	return !t.installed && !t.tab.services.Settings.Integrations.HideGoDownloadTip
}

func (t *goDownloadTip) Layout(gtx giode.Context) giode.Dimensions {
	return giode.Row(giode.Styles{Gap: 6, Align: giode.AlignCenter, Padding: giode.Inset{Left: 12, Right: 6, Bottom: 6}},
		giode.Text("GoCode can use GoDownload for faster downloads.", giode.Styles{Color: theme.Faint, FontSize: theme.Sizes.Small}),
		t.get, t.close,
	).Layout(gtx)
}
