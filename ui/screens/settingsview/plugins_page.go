package settingsview

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/input"

	"gocode/ui/core"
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

func (p *pluginsPage) row(name string) *pluginRow {
	row, ok := p.rows[name]
	if !ok {
		row = newPluginRow(p, name)
		p.rows[name] = row
	}
	return row
}
