package settingsview

import (
	"strings"

	"github.com/xmhrnx/giode/v2/ui/components/toggle"

	"gocode/internal/mcp"
	"gocode/internal/settings"
	"gocode/ui/components"
)

// mcpServerRow shows one server: a switch, its address, its state and
// tools, and buttons to reconnect or remove it.
type mcpServerRow struct {
	page      *mcpPage
	name      string
	status    mcp.ServerStatus
	enabled   *toggle.Switch
	reconnect *components.IconButton
	remove    *components.IconButton
}

// config returns the server's settings, or nil once it was removed.
func (r *mcpServerRow) config() *settings.MCPServer {
	servers := r.page.services.Settings.MCPServers
	for i := range servers {
		if servers[i].Name == r.name {
			return &servers[i]
		}
	}
	return nil
}

func address(server settings.MCPServer) string {
	if server.URL != "" {
		return server.URL
	}
	return strings.Join(append([]string{server.Command}, server.Args...), " ")
}
