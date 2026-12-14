package settingsview

import (
	"context"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/toggle"

	"gocode/internal/plugins"
	"gocode/internal/settings"
	"gocode/ui/components"
)

// pluginRow is one installed plugin.
type pluginRow struct {
	page    *pluginsPage
	name    string
	on      *toggle.Switch
	setup   *giode.ButtonElement
	remove  *components.IconButton
	running bool
}

// plugin returns the plugin in the settings, or nil once it's removed.
func (r *pluginRow) plugin() *settings.Plugin {
	plugins := r.page.services.Settings.Plugins
	for i := range plugins {
		if plugins[i].Manifest.Name == r.name {
			return &plugins[i]
		}
	}
	return nil
}

func (r *pluginRow) runSetup() {
	plugin := r.plugin()
	if plugin == nil || r.running {
		return
	}
	r.running = true
	s, snapshot := r.page.services, *plugin
	go func() {
		_, err := plugins.RunSetup(context.Background(), snapshot)
		s.App.Post(func() {
			r.running = false
			if err != nil {
				s.Error("Setup failed: " + err.Error())
				return
			}
			if plugin := r.plugin(); plugin != nil {
				plugin.Ready = true
				s.SettingsChanged()
				s.Info(plugin.Manifest.Name + " is ready.")
			}
		})
	}()
}
