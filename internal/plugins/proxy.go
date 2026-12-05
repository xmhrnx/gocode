package plugins

import (
	"path/filepath"
	"strings"

	"gocode/internal/llm/anthropic"
	"gocode/internal/llm/gemini"
	"gocode/internal/providers"
	"gocode/internal/settings"
)

// RouteProvider sends the provider's requests through the first active
// plugin with a model proxy.
func RouteProvider(def providers.Definition, active []settings.Plugin) providers.Definition {
	for _, p := range active {
		if p.Manifest.ModelProxy == "" {
			continue
		}
		base := def.BaseURL
		if base == "" {
			switch def.Style {
			case providers.StyleAnthropic:
				base = anthropic.DefaultBaseURL
			case providers.StyleGemini:
				base = gemini.DefaultBaseURL
			}
		}
		if base == "" {
			return def
		}
		def.BaseURL = strings.ReplaceAll(Expand(p.Manifest.ModelProxy, p.Dir), "{base_url}", strings.TrimRight(base, "/"))
		return def
	}
	return def
}

// ReplacesCompaction reports whether an active plugin manages the context
// itself.
func ReplacesCompaction(active []settings.Plugin) bool {
	for _, p := range active {
		if p.Manifest.ReplacesCompaction {
			return true
		}
	}
	return false
}

// MCPServers are the MCP servers the active plugins add, named
// <plugin>-<server> so they don't clash with the user's.
func MCPServers(active []settings.Plugin) []settings.MCPServer {
	var out []settings.MCPServer
	for _, p := range active {
		for _, server := range p.Manifest.MCPServers {
			server.Name = folderName(p.Manifest.Name) + "-" + server.Name
			server.Command = Expand(server.Command, p.Dir)
			server.Args = expandAll(server.Args, p.Dir)
			server.URL = Expand(server.URL, p.Dir)
			out = append(out, server)
		}
	}
	return out
}

// SkillDirs are the skill folders the active plugins add.
func SkillDirs(active []settings.Plugin) []string {
	var out []string
	for _, p := range active {
		if p.Dir == "" {
			continue
		}
		for _, dir := range p.Manifest.Skills {
			out = append(out, filepath.Join(p.Dir, filepath.FromSlash(dir)))
		}
	}
	return out
}
