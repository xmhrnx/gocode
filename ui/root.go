// Package ui builds GoCode's window: the title bar with the tab strip,
// the active tab, and the overlays shared by every tab.
package ui

import (
	"runtime"

	"github.com/xmhrnx/giode"
	"github.com/xmhrnx/giode/ui/components/titlebar"

	"gocode/internal/catalog"
	"gocode/internal/session"
	"gocode/ui/chat"
	"gocode/ui/components"
	"gocode/ui/core"
	"gocode/ui/history"
	"gocode/ui/remoteui"
	"gocode/ui/settingsview"
	"gocode/ui/theme"
	"gocode/ui/workspace"
)

// Root is the whole window.
type Root struct {
	services  *core.Services
	workspace *workspace.Workspace
	bar       *titlebar.TitleBar
	history   *history.Dialog
	closing   *closeConfirmation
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
	r.history = history.New(services, func(sess *session.Session) { r.workspace.Open(chat.Open(services, sess)) })
	r.closing = newCloseConfirmation(services.App)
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

func (r *Root) newTitleBar() *titlebar.TitleBar {
	historyButton := components.NewIconButton("history", "Chat history  ("+giode.FormatShortcut("Mod+H")+")", r.history.Open)
	remoteButton := components.NewIconButton("monitor", "Control another computer", r.workspace.OpenRemote)
	settingsButton := components.NewIconButton("settings", "Settings  ("+giode.FormatShortcut("Mod+,")+")", func() { r.workspace.OpenSettings("") })
	return giode.TitleBar(r.services.App, "", giode.Styles{
		Background: theme.Panel, Color: theme.Muted, Height: 40, BorderWidth: 1, BorderColor: theme.SoftBorder,
	}).
		Icon(giode.Box(giode.Styles{Padding: giode.Inset{Left: 4}}, theme.Icon("square-terminal", 18, theme.Primary))).
		Leading(giode.TitleBarFlex(workspace.NewTabStrip(r.workspace), 0)).
		Trailing(remoteButton, historyButton, settingsButton).
		Variant(barVariant()).NativeButtons() // the system's own window buttons
}

// barVariant lays the bar out as the system's frame is: on macOS it keeps
// room at its start for the traffic lights.
func barVariant() giode.TitleBarVariant {
	if runtime.GOOS == "darwin" {
		return giode.TitleBarMac
	}
	return giode.TitleBarWindows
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

// View builds the window's content; it runs every frame.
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

func (r *Root) View() giode.Element {
	r.registerShortcuts()
	if r.services.Phone != nil {
		r.services.Phone.SetWorking(r.workspace.AnyBusy()) // the rendezvous room is held only then
	}
	content := giode.Element(giode.Box(giode.Styles{}))
	if tab := r.workspace.Active(); tab != nil {
		content = tab.View()
	}
	return giode.Stack(giode.Styles{Width: -1, Height: -1, Background: theme.Canvas},
		r.bar,
		giode.Box(giode.Styles{Width: -1, FlexGrow: 1}, content),
		r.history,
		r.closing,
		r.services.Toasts,
	)
}
