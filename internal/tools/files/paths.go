package filetools

import (
	"encoding/json"

	"gocode/internal/tools"
)

// Paths implements tools.Pather.
func (ReadFile) Paths(env tools.Env, raw json.RawMessage) []string {
	return tools.PathOf(env, raw, "")
}

// Paths implements tools.Pather.
func (WriteFile) Paths(env tools.Env, raw json.RawMessage) []string {
	return tools.PathOf(env, raw, "")
}

// Paths implements tools.Pather.
func (EditFile) Paths(env tools.Env, raw json.RawMessage) []string {
	return tools.PathOf(env, raw, "")
}

// Paths implements tools.Pather.
func (ListDir) Paths(env tools.Env, raw json.RawMessage) []string {
	return tools.PathOf(env, raw, ".")
}

// Paths implements tools.Pather.
func (Glob) Paths(env tools.Env, raw json.RawMessage) []string {
	return tools.PathOf(env, raw, ".")
}

// Paths implements tools.Pather.
func (Grep) Paths(env tools.Env, raw json.RawMessage) []string {
	return tools.PathOf(env, raw, ".")
}

// Paths implements tools.Pather.
func (DownloadFile) Paths(env tools.Env, raw json.RawMessage) []string {
	return tools.PathOf(env, raw, "")
}

// WritePaths implements tools.WritePather: a download's destination is a
// write even though the tool itself is classified as network access.
func (DownloadFile) WritePaths(env tools.Env, raw json.RawMessage) []string {
	return tools.PathOf(env, raw, "")
}
