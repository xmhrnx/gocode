package shelltools

import (
	"encoding/json"
	"strings"

	"gocode/internal/tools"
)

func (Bash) WritePaths(env tools.Env, raw json.RawMessage) []string {
	var args bashArgs
	tools.SummaryArgs(raw, &args)
	if args.Command == "" {
		return nil
	}
	var paths []string
	seen := map[string]bool{}
	add := func(token string) {
		token = strings.TrimSpace(strings.Trim(token, `"'`))
		if token == "" || token == "-" || ignoredWriteTarget(token) {
			return
		}
		abs, err := tools.ExpandPath(env, expandVariables(token))
		if err != nil {
			return
		}
		if !seen[abs] {
			seen[abs] = true
			paths = append(paths, abs)
		}
	}
	for _, target := range redirectTargets(args.Command) {
		add(target)
	}
	for _, segment := range shellSegments(args.Command) {
		for _, target := range segmentWriteTargets(segment) {
			add(target)
		}
	}
	return paths
}

// ScratchPath reports whether a path is private temporary space. Shell
// commands commonly keep logs and build output there; refusing that makes
// running a dev server needlessly hard while protecting nothing. Only
// files directly in the system temp folder (or the project's own scratch
// folder) qualify, so a project that happens to live under /tmp doesn't
// make its whole tree writable without approval.
func ignoredWriteTarget(token string) bool {
	switch strings.ToLower(token) {
	case "/dev/null", "/dev/stdout", "/dev/stderr", "/dev/tty", "nul", "$null", "null":
		return true
	}
	return strings.HasPrefix(token, "/dev/fd/")
}

// shellSegments splits a command at ;, newlines, | and &. Quotes and
// escapes keep their contents together.
