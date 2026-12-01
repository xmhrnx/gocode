package chat

import (
	"context"
	"slices"
	"strings"
	"time"

	"gocode/internal/integrations"
	"gocode/internal/tools"
)

// openAppTool returns the tool that opens the user's other Giode apps,
// if any is installed and allowed.
func (c *ChatTab) openAppTool() (tools.Tool, bool) {
	apps := AvailableApps(c.services.Settings.Integrations.Disabled)
	if len(apps) == 0 {
		return nil, false
	}
	mcp := c.services.MCP
	return integrations.OpenTool{Runner: c.services.Apps, Apps: apps,
		Tools: func(ctx context.Context, id string) []string {
			prefix := "mcp__" + id + "__"
			for {
				var names []string
				for _, t := range mcp.Tools() {
					if name := t.Spec().Name; strings.HasPrefix(name, prefix) {
						names = append(names, name)
					}
				}
				if len(names) > 0 {
					return names
				}
				select {
				case <-ctx.Done():
					return nil
				case <-time.After(200 * time.Millisecond):
				}
			}
		}}, true
}

// AvailableApps are the catalog's apps that are installed and not
// switched off.
func AvailableApps(disabled []string) []integrations.App {
	var out []integrations.App
	for _, app := range integrations.Catalog {
		if !slices.Contains(disabled, app.ID) && integrations.Find(app) != "" {
			out = append(out, app)
		}
	}
	return out
}
