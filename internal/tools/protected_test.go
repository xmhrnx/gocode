package tools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFileToolsRefuseProtectedPaths(t *testing.T) {
	env := newTestEnv(t, map[string]string{"a.txt": "a"})
	secrets := filepath.Join(t.TempDir(), "secrets")
	if err := os.MkdirAll(secrets, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(secrets, "key"), []byte("k"), 0o600); err != nil {
		t.Fatal(err)
	}
	env.Protected = []string{secrets}
	if _, err := resolvePath(env, filepath.Join(secrets, "key")); err == nil || !strings.Contains(err.Error(), "protected") {
		t.Errorf("err = %v", err)
	}
	// A link in the project doesn't lead around the protection.
	if err := os.Symlink(secrets, filepath.Join(env.WorkDir, "link")); err != nil {
		t.Skip("no symlinks:", err)
	}
	if _, err := resolvePath(env, "link/key"); err == nil {
		t.Error("link into a protected folder was allowed")
	}
	if _, err := resolvePath(env, "a.txt"); err != nil {
		t.Errorf("project file: %v", err)
	}
}

func TestProtectedFolderHoldingTheProject(t *testing.T) {
	root := t.TempDir()
	env := Env{WorkDir: filepath.Join(root, "project"), Protected: []string{root}}
	if got := ProtectedPath(env, filepath.Join(env.WorkDir, "main.go")); got != "" {
		t.Errorf("project file protected by %s", got)
	}
	if got := ProtectedPath(env, filepath.Join(root, "other")); got != root {
		t.Errorf("sibling: %q", got)
	}
}

func TestToolFoldersAreReadable(t *testing.T) {
	env := newTestEnv(t, nil)
	system := t.TempDir()
	goroot := filepath.Join(system, "Go")
	version := filepath.Join(goroot, "VERSION")
	if err := os.MkdirAll(goroot, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(version, []byte("go1"), 0o600); err != nil {
		t.Fatal(err)
	}
	env.Protected, env.Tools = []string{system}, []string{system}
	if _, err := resolveReadPath(env, version); err != nil {
		t.Errorf("read: %v", err)
	}
	if _, err := resolvePath(env, version); err == nil {
		t.Error("a write into a tool folder was allowed")
	}
}
