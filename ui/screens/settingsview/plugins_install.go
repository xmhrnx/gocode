package settingsview

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/xmhrnx/giode/v2/system/files"

	"gocode/internal/plugins"
)

func (p *pluginsPage) installTyped() {
	source := strings.TrimSpace(p.source.Text())
	if source != "" {
		p.source.SetText("")
		p.installFrom(source)
	}
}

func (p *pluginsPage) installFolder() {
	if p.busy {
		return
	}
	go func() {
		dir, err := files.PickFolder(context.Background(), p.services.App, files.FolderOptions{})
		if err = ignoreCanceled(err); err != nil {
			p.services.Error("Couldn't pick a folder: " + err.Error())
		}
		if dir != "" {
			p.services.App.Post(func() { p.installFrom(dir) })
		}
	}()
}

// installFrom fetches a plugin in the background and adds it.
func (p *pluginsPage) installFrom(source string) {
	if p.busy {
		return
	}
	p.busy = true
	s := p.services
	installed, dir := slices.Clone(s.Settings.Plugins), s.PluginsDir
	go func() {
		plugin, err := plugins.Fetch(context.Background(), source, dir, installed)
		s.App.Post(func() {
			p.busy = false
			switch {
			case errors.Is(err, plugins.ErrExists):
				s.Error("That plugin is already installed.")
			case err != nil:
				s.Error("Couldn't install the plugin: " + err.Error())
			default:
				s.Settings.Plugins = append(s.Settings.Plugins, plugin)
				s.SettingsChanged()
				if plugin.Ready {
					s.Info("Installed " + plugin.Manifest.Name)
				} else {
					s.Info("Added " + plugin.Manifest.Name + ". Run its setup to finish.")
				}
			}
		})
	}()
}
