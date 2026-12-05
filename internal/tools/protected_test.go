package tools

import (
	"os"
	"path/filepath"
	"runtime"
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

func TestCommandPaths(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the cases use Unix paths")
	}
	home, _ := os.UserHomeDir()
	env := Env{WorkDir: "/work/project", Protected: []string{"/opt/Program Files"}}
	tests := []struct {
		command string
		want    []string
	}{
		{"go test ./... 2>/dev/null", nil},
		{"cat ../notes.txt", []string{"/work/notes.txt"}},
		{"ls $HOME/.ssh", []string{filepath.Join(home, ".ssh")}},
		{"cp a.txt /tmp/b.txt", []string{"/tmp/b.txt"}},
		{`ls "/opt/Program Files/x"`, []string{"/opt/Program", "/opt/Program Files"}},
		{"curl https://example.com/a", nil},
	}
	for _, tt := range tests {
		got := commandPaths(env, tt.command)
		if strings.Join(got, "|") != strings.Join(tt.want, "|") {
			t.Errorf("%q: got %q, want %q", tt.command, got, tt.want)
		}
	}
}

func TestAllowedPathsInsideProtectedOnes(t *testing.T) {
	env := newTestEnv(t, nil)
	config := t.TempDir()
	skills := filepath.Join(config, "skills")
	reference := filepath.Join(skills, "giode", "references", "window.md")
	if err := os.MkdirAll(filepath.Dir(reference), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(reference, []byte("docs"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(config, "keys.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	env.Protected, env.Allowed = []string{config}, []string{skills}
	if _, err := resolvePath(env, reference); err != nil {
		t.Errorf("allowed file: %v", err)
	}
	if _, err := resolvePath(env, filepath.Join(config, "keys.json")); err == nil {
		t.Error("the rest of the protected folder was allowed")
	}
	if got := commandPaths(env, "cat "+reference); len(got) != 1 || got[0] != reference {
		t.Errorf("command paths = %v", got)
	}
	// A link in the allowed folder doesn't lead around the protection.
	if err := os.Symlink(config, filepath.Join(skills, "up")); err != nil {
		t.Skip("no symlinks:", err)
	}
	if _, err := resolvePath(env, filepath.Join(skills, "up", "keys.json")); err == nil {
		t.Error("link out of the allowed folder was allowed")
	}
}
