package settingsview

import (
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/giode/v2/ui/components/segmented"

	"gocode/internal/settings"
)

// mcpServerForm adds a server started as a program (stdio) or reached at
// a URL (Streamable HTTP).
type mcpServerForm struct {
	page              *mcpPage
	open              bool
	transport         *segmented.Control
	name, command     *input.Input
	env, url, headers *input.Input
	show, add, cancel *giode.ButtonElement
	presets           []giode.Element
}

// fill puts a preset into the fields.
func (f *mcpServerForm) fill(preset mcpPreset) {
	f.name.SetText(preset.name)
	if preset.url != "" {
		f.transport.SetSelected(1)
		f.url.SetText(preset.url)
		f.headers.SetText("")
		return
	}
	f.transport.SetSelected(0)
	f.command.SetText(preset.command)
	f.env.SetText(preset.env)
	f.env.Focus() // the key goes after the "="
}

func (f *mcpServerForm) submit() {
	s := f.page.services
	server := settings.MCPServer{Name: strings.TrimSpace(f.name.Text()), Enabled: true}
	if f.transport.Selected() == 0 {
		words := splitCommandLine(f.command.Text())
		if len(words) > 0 {
			server.Transport, server.Command, server.Args = "stdio", words[0], words[1:]
		}
		server.Env = parsePairs(f.env.Text(), "=")
	} else {
		server.Transport, server.URL = "http", strings.TrimSpace(f.url.Text())
		server.Headers = parsePairs(f.headers.Text(), ":")
	}
	if err := validateServer(s.Settings.MCPServers, server); err != "" {
		s.Error(err)
		return
	}
	s.Settings.MCPServers = append(s.Settings.MCPServers, server)
	s.SettingsChanged()
	for _, field := range []*input.Input{f.name, f.command, f.env, f.url, f.headers} {
		field.SetText("")
	}
	f.open = false
}
