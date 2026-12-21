// Package ui builds GoCode's window: the title bar with the tab strip,
// the active tab, and the overlays shared by every tab.
package app

import (
	"gioui.org/op/clip"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/titlebar"
	"github.com/xmhrnx/giode/v2/ui/elements"

	"gocode/internal/catalog"
	"gocode/internal/session"

	"gocode/ui/core"
	"gocode/ui/screens/chat"
	"gocode/ui/screens/history"
	"gocode/ui/screens/remoteui"
	"gocode/ui/screens/settingsview"
	"gocode/ui/screens/workspace"
	"gocode/ui/theme"
)

// Root is the whole window.
type Root struct {
	services  *core.Services
	workspace *workspace.Workspace
	bar       *titlebar.TitleBar
	history   *history.Dialog
	closing   *closeConfirmation
	browser   *browserPanel
}

func (r *Root) layoutChatPane(gtx giode.Context, content giode.Element, fullWidth int) giode.Dimensions {
	// The browser is laid out first and may have just reached the end of
	// its slide. During the slide, keep the transcript's layout width
	// steady and clip it at the browser edge, including pointer input.
	pane := gtx.Constraints
	if !r.browser.slide.Animating() || pane.Max.X == fullWidth {
		return content.Layout(gtx)
	}

	defer clip.Rect{Max: pane.Max}.Push(gtx.Ops).Pop()
	defer elements.PushVisibleClip(&elements.VisibleClip{Size: pane.Max})()
	gtx.Constraints.Min.X, gtx.Constraints.Max.X = fullWidth, fullWidth
	dims := content.Layout(gtx)
	dims.Size = pane.Constrain(dims.Size)
	return dims
}

// New builds the window for services and opens the first tab.
func New(services *core.Services) *Root {
	r := &Root{services: services}
	r.workspace = workspace.New(workspace.Factory{
		Chat:     func(workDir, prompt string) core.Tab { return chat.New(services, workDir, prompt) },
		Settings: func(category string) core.Tab { return settingsview.New(services, category) },
		Remote:   func() core.Tab { return remoteui.NewTab(services.App, hostAccess{services}) },
	})
	services.SetOpenFactory(r.workspace)
	services.InstallUpdate = r.installUpdate
	r.history = history.New(services, func(sess *session.Session) { r.workspace.Open(chat.Open(services, sess)) })
	r.closing = newCloseConfirmation(services.App)
	r.browser = newBrowserPanel(services)
	services.ShowBrowser = r.browser.showFromTool
	services.EvaluateBrowser = r.browser.evaluate
	r.bar = r.newTitleBar()
	services.OnSettingsChanged(r.applyAppearance)
	r.applyAppearance()
	if !r.restoreTabs() {
		r.workspace.OpenChat("", "")
	}
	r.workspace.OnChange(r.SaveTabs)
	r.refreshModelLists()
	return r
}

// refreshModelLists fetches the enabled providers' models in the
// background, so the model picker is ready when first opened.
func (r *Root) refreshModelLists() {
	for _, def := range catalog.Providers(r.services.Settings) {
		if catalog.Enabled(r.services.Settings, def.ID) {
			r.services.Models.Refresh(def)
		}
	}
}

// CloseRequest is asked when the user closes the window: while the agent
// works it asks first, and reports false.
func (r *Root) CloseRequest() bool {
	return r.closing.allow(r.workspace.AnyBusy() && r.services.Settings.General.ConfirmCloseBusy)
}

// applyAppearance applies the theme and text sizes; the window's native
// frame follows the theme by itself.
func (r *Root) applyAppearance() {
	appearance := r.services.Settings.Appearance
	theme.Apply(appearance.Theme)
	theme.SetBaseSize(appearance.UIFontSize, appearance.CodeFontSize)
	r.services.App.SetMaxFPS(max(appearance.MaxFPS, 0)) // NoFrameCap (-1) is Giode's 0: no cap
	giode.InvalidateCaches()
}

// DropFiles hands files dropped on the window to the active tab.
func (r *Root) DropFiles(paths []string) {
	if !r.workspace.DropFiles(paths) {
		r.services.Info("Open a chat to attach files.")
	}
}

// Tabs returns the open tabs, for remote access.
func (r *Root) Tabs() []core.Tab { return r.workspace.Tabs() }

// OpenSaved opens a saved chat in a tab behind the current one, for
// remote access.
func (r *Root) OpenSaved(sess *session.Session) core.Tab {
	tab := chat.Open(r.services, sess)
	r.workspace.AddBehind(tab)
	return tab
}

// NewChat opens a new chat in folder behind the current tab, for remote
// access.
func (r *Root) NewChat(folder string) core.Tab {
	tab := chat.New(r.services, folder, "")
	r.workspace.AddBehind(tab)
	return tab
}
