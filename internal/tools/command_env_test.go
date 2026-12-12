package tools

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCommandPATHIncludesToolFolders(t *testing.T) {
	toolDir := t.TempDir()
	bin := filepath.Join(toolDir, "bin")
	if err := os.MkdirAll(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	path := commandPATH(Env{Tools: []string{toolDir}})
	for _, want := range []string{toolDir, bin} {
		if !containsPath(path, want) {
			t.Errorf("PATH %q does not contain %q", path, want)
		}
	}
}

func containsPath(path, want string) bool {
	for _, part := range filepath.SplitList(path) {
		if part == want {
			return true
		}
	}
	return false
}
