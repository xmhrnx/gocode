package settingsview

import (
	"strconv"
	"strings"

	"gocode/internal/settings"
)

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
