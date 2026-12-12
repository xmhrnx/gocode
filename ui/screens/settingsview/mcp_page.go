package settingsview

import (
	"gocode/ui/core"
)

// mcpPage lists the configured MCP servers with their status, and the
// form that adds one.
type mcpPage struct {
	services *core.Services
	rows     map[string]*mcpServerRow
	form     *mcpServerForm
}

func mcpEntries(s *core.Services) []entry {
	return []entry{{
		title:       "MCP servers",
		description: "Model Context Protocol servers give the agent more tools: databases, browsers, issue trackers, docs. Their tools appear as mcp__server__tool and ask for permission like commands do, unless the server marks them read-only.",
		keywords:    "mcp model context protocol server tools stdio http plugin",
		wide:        true,
		control:     newMCPPage(s),
	}}
}

func newMCPPage(s *core.Services) *mcpPage {
	p := &mcpPage{services: s, rows: map[string]*mcpServerRow{}}
	p.form = newMCPServerForm(p)
	return p
}
