package settingsview

import (
	"context"
	"slices"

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

func newPluginRow(p *pluginsPage, name string) *pluginRow {
	s := p.services
	r := &pluginRow{page: p, name: name}
	r.on = giode.Input.Switch("")
	if plugin := r.plugin(); plugin != nil {
		r.on.SetChecked(plugin.Enabled)
	}
	r.on.OnChange(func(on bool) {
		if plugin := r.plugin(); plugin != nil {
			plugin.Enabled = on
			s.SettingsChanged()
		}
	})
	r.setup = smallButton("Run setup", true).OnClick(r.runSetup)
	r.remove = components.NewIconButton("trash-2", "Remove plugin", func() {
		i := slices.IndexFunc(s.Settings.Plugins, func(p settings.Plugin) bool { return p.Manifest.Name == name })
		if i < 0 {
			return
		}
		if err := plugins.Remove(s.Settings.Plugins[i], s.PluginsDir); err != nil {
			s.Error("Couldn't delete the plugin's files: " + err.Error())
		}
		s.Settings.Plugins = slices.Delete(s.Settings.Plugins, i, i+1)
		delete(p.rows, name)
		s.SettingsChanged()
	}).SetSize(14)
	return r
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
