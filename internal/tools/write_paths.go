package tools

import (
	"encoding/json"
)

type WritePather interface {
	WritePaths(env Env, args json.RawMessage) []string
}

// WritePaths returns the paths a call may write, or nil when it names none.
func WritePaths(tool Tool, env Env, args json.RawMessage) []string {
	if pather, ok := tool.(WritePather); ok {
		return pather.WritePaths(env, args)
	}
	if tool.Access() == AccessWrite {
		return CallPaths(tool, env, args)
	}
	return nil
}

// WritePaths implements WritePather. It reports only the explicit write
// targets of a command: redirections and arguments of write commands.
// Merely naming a path (reading it, echoing it, putting it on PATH) is not
// a write and must not be denied.
