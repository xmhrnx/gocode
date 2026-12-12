package agenttools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"gocode/internal/tools"
)

// newTestEnv returns an Env rooted in a fresh directory holding files.
func newTestEnv(t *testing.T, files map[string]string) tools.Env {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return tools.Env{WorkDir: dir}
}

// runTool calls tool with args encoded as JSON.
func runTool(t *testing.T, tool tools.Tool, env tools.Env, args any) tools.Result {
	t.Helper()
	raw, err := json.Marshal(args)
	if err != nil {
		t.Fatal(err)
	}
	return tool.Run(context.Background(), env, raw)
}
