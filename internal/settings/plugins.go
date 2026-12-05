package settings

// Plugin is an add-on the user installed: something that routes model
// traffic through a local proxy, adds MCP servers or adds skills.
type Plugin struct {
	// Source is what it was installed from: a repository URL or a folder.
	Source string `json:"source"`
	// Dir holds its files; empty for a plugin GoCode knows how to set up
	// without them.
	Dir     string `json:"dir,omitempty"`
	Enabled bool   `json:"enabled"`
	// Ready is set once the setup command has run, or when there is none.
	Ready    bool           `json:"ready"`
	Manifest PluginManifest `json:"manifest"`
}

// PluginManifest describes what a plugin adds. In a plugin's files it is
// gocode-plugin.json. Commands and paths may use {plugin_dir} and ~.
type PluginManifest struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Homepage    string `json:"homepage,omitempty"`
	// Setup installs what the plugin needs, run once when the user asks;
	// SetupWindows replaces it on Windows.
	Setup        []string `json:"setup,omitempty"`
	SetupWindows []string `json:"setup_windows,omitempty"`
	// Service is a program that must be running while the agent works.
	Service *PluginService `json:"service,omitempty"`
	// ModelProxy routes model requests through the plugin: a URL with
	// {base_url} where the provider's base URL goes.
	ModelProxy string `json:"model_proxy,omitempty"`
	// ReplacesCompaction turns GoCode's automatic compaction off while
	// the plugin is on, since the plugin manages the context itself.
	ReplacesCompaction bool `json:"replaces_compaction,omitempty"`
	// MCPServers are added to the agent's MCP servers.
	MCPServers []MCPServer `json:"mcp_servers,omitempty"`
	// Skills are folders of skills, relative to the plugin's files.
	Skills []string `json:"skills,omitempty"`
}

// PluginService is a program GoCode starts, unless Health already answers.
type PluginService struct {
	Command []string `json:"command"`
	// Health is a URL that answers 2xx once the program is serving.
	Health string `json:"health"`
}
