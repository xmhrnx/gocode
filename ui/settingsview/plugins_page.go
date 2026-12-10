package settingsview

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/files"
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/giode/v2/ui/components/toggle"

	"gocode/internal/plugins"
	"gocode/internal/settings"
	"gocode/ui/components"
	"gocode/ui/core"
	"gocode/ui/theme"
)

func pluginEntries(s *core.Services) []entry {
	return []entry{{
		title: "Plugins",
		description: "Add-ons that extend the agent: a proxy between GoCode and the model (such as context compression), MCP servers, or skills. " +
			"Install from a GitHub repository or a folder; Claude Code plugins work too, for their skills and MCP servers. " +
			"A plugin that needs a program installed shows its setup command, which runs only when you click Run setup.",
		keywords: "plugins plugin install extension add-on proxy compression billion-context bili mcp skills claude",
		wide:     true,
		control:  newPluginsPage(s),
	}}
}

// pluginsPage installs plugins and lists the installed ones.
type pluginsPage struct {
	services   *core.Services
	source     *input.Input
	install    *giode.ButtonElement
	fromFolder *giode.ButtonElement
	suggested  map[string]*giode.ButtonElement
	rows       map[string]*pluginRow
	busy       bool
}

func newPluginsPage(s *core.Services) *pluginsPage {
	p := &pluginsPage{services: s, suggested: map[string]*giode.ButtonElement{}, rows: map[string]*pluginRow{}}
	p.source = giode.Input.Text("https://github.com/owner/repo", fieldStyle(-1)).Submit(func(string) { p.installTyped() })
	p.install = smallButton("Install", true).OnClick(p.installTyped)
	p.fromFolder = smallButton("Install from folder…", false).OnClick(p.installFolder)
	for _, m := range plugins.Suggested() {
		source := m.Homepage
		p.suggested[m.Name] = smallButton("Install", false).OnClick(func() { p.installFrom(source) })
	}
	return p
}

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

func (p *pluginsPage) Layout(gtx giode.Context) giode.Dimensions {
	s := p.services
	children := []giode.Element{
		giode.Row(giode.Styles{Width: -1, Gap: 8, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
			giode.Box(giode.Styles{FlexGrow: 1}, p.source), p.install, p.fromFolder),
	}
	if p.busy {
		children = append(children, giode.Text("Installing…", theme.Caption()))
	}
	children = append(children, groupTitle("Installed"))
	for _, plugin := range s.Settings.Plugins {
		children = append(children, p.row(plugin.Manifest.Name))
	}
	if len(s.Settings.Plugins) == 0 {
		children = append(children, giode.Text("No plugins installed yet.", theme.Caption()))
	}
	var offers []giode.Element
	for _, m := range plugins.Suggested() {
		if slices.ContainsFunc(s.Settings.Plugins, func(p settings.Plugin) bool { return p.Manifest.Name == m.Name }) {
			continue
		}
		offers = append(offers, giode.Row(giode.Styles{Width: -1, Gap: 12, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap},
			giode.Stack(giode.Styles{Gap: 2, FlexGrow: 1},
				giode.Text(m.Name, giode.Styles{Color: theme.Text, FontWeight: giode.FontWeightMedium}),
				giode.Text(m.Description, giode.Styles{Color: theme.Muted, FontSize: theme.Sizes.Small})),
			p.suggested[m.Name]))
	}
	if len(offers) > 0 {
		children = append(children, groupTitle("Suggested"))
		children = append(children, offers...)
	}
	return giode.Stack(giode.Styles{Width: -1, Gap: 10}, children...).Layout(gtx)
}

func (p *pluginsPage) row(name string) *pluginRow {
	row, ok := p.rows[name]
	if !ok {
		row = newPluginRow(p, name)
		p.rows[name] = row
	}
	return row
}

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

func (r *pluginRow) Layout(gtx giode.Context) giode.Dimensions {
	plugin := r.plugin()
	if plugin == nil {
		return giode.Dimensions{}
	}
	status, color := "On", theme.Success
	switch {
	case !plugin.Ready:
		status, color = "Needs setup", theme.Warning
	case !plugin.Enabled:
		status, color = "Off", theme.Muted
	}
	info := []giode.Element{
		giode.Row(giode.Styles{Gap: 8, Align: giode.AlignCenter},
			giode.Text(plugin.Manifest.Name, giode.Styles{Color: theme.Text, FontWeight: giode.FontWeightMedium}),
			giode.Text(status, giode.Styles{Color: color, FontSize: theme.Sizes.Tiny})),
	}
	if plugin.Manifest.Description != "" {
		info = append(info, giode.Text(plugin.Manifest.Description, giode.Styles{Color: theme.Muted, FontSize: theme.Sizes.Small}))
	}
	if adds := pluginAdds(plugin.Manifest); adds != "" {
		info = append(info, giode.Text(adds, theme.Caption()))
	}
	if !plugin.Ready {
		label := "Runs: " + strings.Join(plugins.SetupCommand(*plugin), " ")
		if r.running {
			label = "Running: " + strings.Join(plugins.SetupCommand(*plugin), " ")
		}
		info = append(info, giode.Box(giode.Styles{Background: theme.CodeBack, BorderRadius: 6, Padding: giode.SymmetricInset(8, 4)},
			giode.Text(label, theme.Mono())))
	}
	actions := []giode.Element{r.on, r.remove}
	if !plugin.Ready && !r.running {
		actions = []giode.Element{r.setup, r.remove}
	}
	return giode.Row(giode.Styles{Width: -1, Gap: 12, Align: giode.AlignCenter, Wrap: giode.WrapNoWrap, Padding: giode.SymmetricInset(4, 6)},
		theme.Icon("blocks", 15, theme.Primary),
		giode.Stack(giode.Styles{Gap: 3, FlexGrow: 1}, info...),
		giode.Row(giode.Styles{Gap: 6, Align: giode.AlignCenter}, actions...),
	).Layout(gtx)
}

// pluginAdds says in one line what a plugin adds.
func pluginAdds(m settings.PluginManifest) string {
	var parts []string
	if m.ModelProxy != "" {
		parts = append(parts, "routes model requests through itself")
	}
	if m.ReplacesCompaction {
		parts = append(parts, "replaces GoCode's automatic compaction")
	}
	if n := len(m.MCPServers); n > 0 {
		parts = append(parts, countOf(n, "MCP server"))
	}
	if n := len(m.Skills); n > 0 {
		parts = append(parts, countOf(n, "skill folder"))
	}
	if len(parts) == 0 {
		return ""
	}
	return "Adds: " + strings.Join(parts, ", ")
}

func countOf(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return strconv.Itoa(n) + " " + noun + "s"
}
