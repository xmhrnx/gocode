// Package toolset assembles the built-in tools from their domain packages.
package toolset

import (
	"gocode/internal/tools"
	agenttools "gocode/internal/tools/agent"
	filetools "gocode/internal/tools/files"
	shelltools "gocode/internal/tools/shell"
	webtools "gocode/internal/tools/web"
)

// Builtin returns every built-in tool.
func Builtin() []tools.Tool {
	return []tools.Tool{
		filetools.ReadFile{},
		filetools.WriteFile{},
		filetools.EditFile{},
		filetools.ListDir{},
		filetools.Glob{},
		filetools.Grep{},
		tools.FindTools{},
		shelltools.GitInspect{},
		shelltools.Bash{},
		webtools.WebFetch{},
		filetools.DownloadFile{},
		agenttools.TodoWrite{},
		agenttools.Memory{},
		agenttools.SessionSearch{},
		agenttools.LSP{},
	}
}

// Default returns a registry with every built-in tool.
func Default() *tools.Registry {
	return tools.NewRegistry(Builtin()...)
}

// Tools offering previews must keep satisfying Previewer.
var (
	_ tools.Previewer = filetools.WriteFile{}
	_ tools.Previewer = filetools.EditFile{}
	_ tools.Previewer = filetools.DownloadFile{}
)
