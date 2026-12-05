package plugins

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gocode/internal/settings"
)

// ManifestFile is the name of a plugin's description in its files.
const ManifestFile = "gocode-plugin.json"

// ReadDir reads the plugin in dir: its gocode-plugin.json, or else the
// parts of a Claude Code plugin GoCode can use (skills and MCP servers).
func ReadDir(dir string) (settings.PluginManifest, error) {
	data, err := os.ReadFile(filepath.Join(dir, ManifestFile))
	switch {
	case err == nil:
		var m settings.PluginManifest
		if err := json.Unmarshal(data, &m); err != nil {
			return m, fmt.Errorf("read %s: %w", ManifestFile, err)
		}
		if m.Name == "" {
			m.Name = filepath.Base(dir)
		}
		return m, nil
	case !errors.Is(err, os.ErrNotExist):
		return settings.PluginManifest{}, err
	}
	return readClaudePlugin(dir)
}

type claudePlugin struct {
	Name        string                     `json:"name"`
	Description string                     `json:"description"`
	Homepage    string                     `json:"homepage"`
	MCPServers  map[string]claudeMCPServer `json:"mcpServers"`
}

type claudeMCPServer struct {
	Type    string            `json:"type"`
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	Env     map[string]string `json:"env"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers"`
}

func readClaudePlugin(dir string) (settings.PluginManifest, error) {
	m := settings.PluginManifest{Name: filepath.Base(dir)}
	var meta claudePlugin
	if data, err := os.ReadFile(filepath.Join(dir, ".claude-plugin", "plugin.json")); err == nil {
		if err := json.Unmarshal(data, &meta); err != nil {
			return m, fmt.Errorf("read .claude-plugin/plugin.json: %w", err)
		}
		if meta.Name != "" {
			m.Name = meta.Name
		}
		m.Description, m.Homepage = meta.Description, meta.Homepage
	}
	servers := meta.MCPServers
	if data, err := os.ReadFile(filepath.Join(dir, ".mcp.json")); err == nil {
		var file struct {
			MCPServers map[string]claudeMCPServer `json:"mcpServers"`
		}
		if err := json.Unmarshal(data, &file); err != nil {
			return m, fmt.Errorf("read .mcp.json: %w", err)
		}
		if servers == nil {
			servers = map[string]claudeMCPServer{}
		}
		for name, server := range file.MCPServers {
			servers[name] = server
		}
	}
	names := make([]string, 0, len(servers))
	for name := range servers {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		m.MCPServers = append(m.MCPServers, convertMCPServer(name, servers[name]))
	}
	if info, err := os.Stat(filepath.Join(dir, "skills")); err == nil && info.IsDir() {
		m.Skills = []string{"skills"}
	}
	if len(m.MCPServers) == 0 && len(m.Skills) == 0 {
		return m, fmt.Errorf("found no %s, skills or MCP servers in it", ManifestFile)
	}
	return m, nil
}

func convertMCPServer(name string, s claudeMCPServer) settings.MCPServer {
	server := settings.MCPServer{Name: name, Enabled: true, Env: s.Env, Headers: s.Headers}
	if s.URL != "" && s.Command == "" {
		server.Transport, server.URL = "http", s.URL
		return server
	}
	server.Transport, server.Command, server.Args = "stdio", s.Command, s.Args
	return server
}

// Expand fills in {plugin_dir}, ${CLAUDE_PLUGIN_ROOT} and a leading ~.
func Expand(text, dir string) string {
	text = strings.ReplaceAll(text, "{plugin_dir}", dir)
	text = strings.ReplaceAll(text, "${CLAUDE_PLUGIN_ROOT}", dir)
	if home, err := os.UserHomeDir(); err == nil {
		if text == "~" || strings.HasPrefix(text, "~/") || strings.HasPrefix(text, `~\`) {
			text = home + text[1:]
		}
		text = strings.ReplaceAll(text, "=~/", "="+home+"/") // --prefix=~/.local
	}
	return text
}
