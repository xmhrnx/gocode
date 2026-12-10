package tools

import (
	"encoding/json"
	"os"
	"strings"
)

// HostAction is implemented by tools whose side effects aren't controlled by
// GoCode's file tools. An external server's annotations are not a guarantee.
type HostAction interface {
	HostAction()
}

// ObservationalHostCalls is implemented only by built-in tools that can
// distinguish their own passive operations from actions with side effects.
type ObservationalHostCalls interface {
	ObservationalHostCall(json.RawMessage) bool
}

// ReviewHostAction keeps external actions from inheriting standing permission.
// Shell launches are classified separately by the agent.
func ReviewHostAction(tool Tool, args json.RawMessage) string {
	if _, host := tool.(HostAction); host {
		if _, shell := tool.(Bash); !shell {
			passive, bounded := tool.(ObservationalHostCalls)
			if !bounded || !passive.ObservationalHostCall(args) {
				return "This action can have effects outside GoCode and requires review each time."
			}
		}
	}
	return ""
}

// ReviewFileChange previews broad edits in modes that opt into file review.
func ReviewFileChange(tool Tool, env Env, args json.RawMessage) string {
	switch tool.(type) {
	case WriteFile, DownloadFile:
		for _, path := range CallPaths(tool, env, args) {
			if _, err := os.Lstat(path); err == nil {
				return "This replaces an existing file. Review the replacement before proceeding."
			}
		}
	case EditFile:
		var edit editFileArgs
		summaryArgs(args, &edit)
		if edit.ReplaceAll {
			return "This can change every occurrence in the file. Review the diff before proceeding."
		}
		if strings.TrimSpace(edit.NewString) == "" {
			if plan, err := planEdit(env, args); err == nil && plan.before.exists &&
				strings.TrimSpace(plan.before.content) != "" && strings.TrimSpace(plan.after) == "" {
				return "This empties an existing file. Review the diff before proceeding."
			}
		}
	}
	return ""
}

// Accesses includes side effects that coexist with a tool's primary access.
func Accesses(tool Tool) []Access {
	if _, ok := tool.(DownloadFile); ok {
		return []Access{AccessNetwork, AccessWrite}
	}
	return []Access{tool.Access()}
}
