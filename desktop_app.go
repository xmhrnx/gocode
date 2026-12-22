//go:build !android && !ios

package main

import (
	"context"
	"gocode/internal/selfupdate"
	"image"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/xmhrnx/giode/v2"

	"gocode/assets"
	"gocode/internal/browser"
	"gocode/internal/catalog"
	"gocode/internal/computer"
	"gocode/internal/integrations"
	"gocode/internal/mcp"
	"gocode/internal/plugins"
	"gocode/internal/remote/host"
	"gocode/internal/secrets"
	"gocode/internal/session"
	"gocode/internal/settings"
	"gocode/internal/updates"
	uiapp "gocode/ui/app"
	"gocode/ui/core"
	"gocode/ui/phone"
	"gocode/ui/platform"
	"gocode/ui/theme"
)

// run starts the desktop app: the agent, its tabs and settings.
func run() error {
	tuneMemory()
	if err := assets.Load(); err != nil {
		return err
	}
	dir, err := settings.Dir()
	if err != nil {
		return err
	}
	services, settingsErr := newServices(dir)
	services.Plugins = plugins.NewManager(services.HTTP)
	var root *uiapp.Root
	app := giode.New(giode.Config{
		Title: "GoCode", Size: image.Pt(1240, 820), MinWidth: 560, MinHeight: 420,
		Resizable: true, Center: true, Background: "theme.background",
		Icon: assets.AppIcon,
		// On Windows the app draws the whole frame. Elsewhere the system
		// draws it, in the app's colors: light or dark with the theme, the
		// title bar in the panel color. On macOS the tabs sit beside the
		// traffic lights, under a transparent title bar; on Linux the tab
		// bar sits under the native one.
		Frameless: uiapp.CustomFrame,
		NativeFrame: giode.NativeFrame{
			Appearance: giode.FrameAppearanceTheme, TitleBar: theme.Panel, TitleText: theme.Text,
			Border: theme.Border, Corners: giode.FrameCornersRound, ContentUnderTitleBar: true,
		},
		OnFileDrop:     func(paths []string) { root.DropFiles(paths) },
		OnCloseRequest: func() bool { return root.CloseRequest() },
	})
	services.App = app
	services.Computer = computer.New(app)
	defer services.Computer.Disable()
	services.Toasts = desktopToasts()
	services.Models = catalog.NewModelStore(services.Keys, services.HTTP, func() { app.Post(func() {}) })
	background, stopBackground := context.WithCancel(context.Background())
	defer stopBackground()
	go services.Models.RunPriceUpdates(background, filepath.Join(dir, "cache", "model-prices-v1.json"))
	services.Updates = updates.New(background, services.HTTP, filepath.Join(dir, "cache", "updates"), app.Post)
	syncUpdates := func() { selfupdate.SetEnabled(services.Settings.General.AutoUpdate) }
	services.OnSettingsChanged(syncUpdates)
	syncUpdates()
	defer selfupdate.SetEnabled(false)
	services.MCP.OnChange(func() { app.Post(func() {}) })
	syncMCP := func() {
		servers := append(slices.Clone(services.Settings.MCPServers), services.Apps.Servers()...)
		servers = append(servers, plugins.MCPServers(plugins.Active(services.Settings.Plugins))...)
		services.MCP.Sync(servers)
	}
	services.Apps.OnChange(func() { app.Post(syncMCP) })
	syncMCP()
	services.Browser.OnChange(func() { app.Post(func() {}) })
	syncBrowser := func() { services.Browser.Sync(services.Settings.Browser.Enabled, services.Settings.Browser.Port) }
	syncBrowser()
	services.OnSettingsChanged(func() {
		syncMCP()
		syncBrowser()
	})
	defer services.MCP.Close()
	defer services.Plugins.Close()
	defer services.Browser.Close()
	phoneErr := startPhoneHost(services, dir, func() phone.Windows { return root })
	if services.Phone != nil {
		defer services.Phone.Close()
	}
	root = uiapp.New(services)
	if phoneErr != nil {
		services.Error("Remote access is off: " + phoneErr.Error())
	}
	if settingsErr != nil {
		services.Error(settingsErr.Error() + " Using defaults.")
	}
	err = app.Run(root.View)
	session.Wait() // the last changes to open chats
	services.FlushSettings()
	if err != nil {
		return err
	}
	return root.SaveTabsBeforeExit()
}

// startPhoneHost sets up remote access: the desktop's identity, the
// paired phones, and listening as the settings say.
func startPhoneHost(services *core.Services, dir string, windows func() phone.Windows) error {
	key, room, err := phone.LoadIdentity(services.Keys)
	if err != nil {
		return err
	}
	devices, err := host.OpenDevices(filepath.Join(dir, "phones.json"))
	if err != nil {
		return err
	}
	name := phone.DesktopName()
	services.Phone = host.New(host.Config{Name: name, Key: key, Devices: devices, Room: room,
		Controller: phone.NewController(services, name, windows)})
	services.Phone.OnChange(func() { services.App.Post(func() {}) })
	sync := func() {
		p := services.Settings.Phone
		services.Phone.Sync(p.Enabled, p.Port, strings.TrimSpace(p.Relay))
	}
	sync()
	services.OnSettingsChanged(sync)
	return nil
}

// newServices loads the settings and opens the stores. A broken settings
// file is reported, not fatal: the app starts with defaults.
func newServices(dir string) (*core.Services, error) {
	loaded, err := settings.Load(filepath.Join(dir, "settings.json"))
	timeout := time.Duration(loaded.Network.RequestTimeoutSeconds) * time.Second
	return &core.Services{
		Settings:     &loaded,
		SettingsPath: filepath.Join(dir, "settings.json"),
		Keys: secrets.Fallback{
			Primary:   platform.NewKeychain(),
			Secondary: &secrets.FileStore{Path: filepath.Join(dir, "keys.json")},
		},
		Sessions:   session.Store{Dir: filepath.Join(dir, "sessions")},
		HTTP:       platform.NewHTTPClient(timeout),
		MCP:        mcp.NewManager(),
		Apps:       integrations.NewRunner(),
		Browser:    browser.New(),
		SkillsDir:  filepath.Join(dir, "skills"),
		PluginsDir: filepath.Join(dir, "plugins"),
		TabsPath:   filepath.Join(dir, "tabs.json"),
	}, err
}
