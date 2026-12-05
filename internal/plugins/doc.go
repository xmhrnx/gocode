// Package plugins installs and runs add-ons: programs that sit between
// the agent and the model API (a context-compression proxy), MCP servers
// and skills. A plugin is described by a gocode-plugin.json in its files;
// Claude Code plugins (.claude-plugin, skills/, .mcp.json) are read too,
// and a few well-known tools are set up from a built-in description.
package plugins
