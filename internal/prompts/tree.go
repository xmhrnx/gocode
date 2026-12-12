package prompts

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// projectTreeLimit bounds the file list put in the system prompt. A map of
// the project saves the model exploratory turns without filling its context.
const projectTreeLimit = 200

var treeSkipDirs = map[string]bool{
	".git": true, ".hg": true, ".svn": true, "node_modules": true,
	"vendor": true, "dist": true, "build": true, "target": true,
	".venv": true, "venv": true, "__pycache__": true, ".cache": true,
	".next": true, ".nuxt": true, "Pods": true, "DerivedData": true,
	".idea": true, ".gradle": true, ".mypy_cache": true, ".pytest_cache": true,
}

// ProjectTree renders a compact tree of the project, directories first,
// with a cap and a marker when it is truncated.
func ProjectTree(root string) string {
	if root == "" {
		return ""
	}
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return ""
	}
	var lines []string
	truncated := false
	var walk func(dir, prefix string, depth int)
	walk = func(dir, prefix string, depth int) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		sort.Slice(entries, func(i, j int) bool {
			di, dj := entries[i].IsDir(), entries[j].IsDir()
			if di != dj {
				return di
			}
			return strings.ToLower(entries[i].Name()) < strings.ToLower(entries[j].Name())
		})
		for _, entry := range entries {
			if len(lines) >= projectTreeLimit {
				truncated = true
				return
			}
			name := entry.Name()
			if entry.IsDir() {
				if treeSkipDirs[name] {
					continue
				}
				lines = append(lines, prefix+name+"/")
				if depth < 3 {
					walk(filepath.Join(dir, name), prefix+"  ", depth+1)
				}
				continue
			}
			if strings.HasPrefix(name, ".DS_Store") {
				continue
			}
			lines = append(lines, prefix+name)
		}
	}
	walk(root, "", 0)
	if len(lines) == 0 {
		return ""
	}
	if truncated {
		lines = append(lines, "[tree truncated; use glob or list_dir for more]")
	}
	return strings.Join(lines, "\n")
}
