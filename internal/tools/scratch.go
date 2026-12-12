package tools

import (
	"os"
	"path/filepath"
	"strings"
)

func ScratchPath(env Env, abs string) bool {
	candidates := []string{abs, resolveExisting(abs)}
	roots := []string{os.TempDir(), "/tmp", "/private/tmp", "/var/tmp", "/private/var/tmp"}
	for _, root := range roots {
		if root == "" {
			continue
		}
		for _, candidate := range candidates {
			if scratchDirectChild(candidate, root) || scratchDirectChild(candidate, resolveExisting(root)) {
				return true
			}
		}
	}
	if env.WorkDir != "" {
		root := filepath.Join(env.WorkDir, ".gocode", "tmp")
		for _, candidate := range candidates {
			if Within(candidate, root) || Within(candidate, resolveExisting(root)) {
				return true
			}
		}
	}
	return false
}

func scratchDirectChild(abs, root string) bool {
	rel, err := filepath.Rel(root, abs)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return false
	}
	return !strings.Contains(rel, string(filepath.Separator))
}
