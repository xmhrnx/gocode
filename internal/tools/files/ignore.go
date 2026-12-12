package filetools

import (
	"path/filepath"
	"strings"

	"gocode/internal/tools"
)

// ignoreRules decides which paths walking tools skip: the built-in
// directory names plus the patterns of the project's root .gitignore.
type ignoreRules struct {
	env      tools.Env
	root     string
	patterns []gitignorePattern
	// from and to map a walk's start folder, as named, to where its
	// links lead: walks don't follow links, but where they start can go
	// through one, so protection is checked on the real path too.
	from, to string
}

// walking records where a walk starts.
func (r *ignoreRules) walking(start string) {
	r.from, r.to = start, tools.ResolveExisting(start)
}

// realPath is where abs, inside the walk, really is.
func (r *ignoreRules) realPath(abs string) string {
	if r.from == "" || r.from == r.to {
		return abs
	}
	rel, err := filepath.Rel(r.from, abs)
	if err != nil {
		return abs
	}
	return filepath.Join(r.to, rel)
}

// ignoredDirNames are skipped by every walking tool: they are large, rarely
// what the model is looking for, and not hidden by every project's
// .gitignore.
var ignoredDirNames = map[string]bool{
	".git":         true,
	"node_modules": true,
	".venv":        true,
	"venv":         true,
	"__pycache__":  true,
	".idea":        true,
	".gradle":      true,
	".next":        true,
	".cache":       true,
}

// loadIgnoreRules reads the project's root .gitignore. An unreadable
// .gitignore only loses its patterns, since searching must still work
// without it. Protected paths are always skipped.
func loadIgnoreRules(env tools.Env) *ignoreRules {
	root := env.WorkDir
	patterns, err := parseGitignore(filepath.Join(root, ".gitignore"))
	if err != nil {
		patterns = nil
	}
	return &ignoreRules{env: env, root: root, patterns: patterns}
}

// skip reports whether the absolute path should be left out of a walk.
func (r *ignoreRules) skip(abs string, isDir bool) bool {
	if isDir && ignoredDirNames[filepath.Base(abs)] {
		return true
	}
	for _, path := range []string{abs, r.realPath(abs)} {
		if protected := tools.ProtectedAmong(r.env, path); protected != "" && !tools.AllowedNamed(r.env, path) && !tools.ToolExempts(r.env, path, protected) {
			return true
		}
	}
	rel, err := filepath.Rel(r.root, abs)
	if err != nil {
		return false
	}
	rel = filepath.ToSlash(rel)
	if rel == "." || rel == ".." || strings.HasPrefix(rel, "../") {
		return false
	}
	for _, p := range r.patterns {
		if p.matches(rel, isDir) {
			return true
		}
	}
	return false
}
