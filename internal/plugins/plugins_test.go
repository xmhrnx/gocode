package plugins

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"gocode/internal/providers"
	"gocode/internal/settings"
)

func TestKnownPluginNeedsNoFiles(t *testing.T) {
	for _, source := range []string{"https://github.com/ranxianglei/billion-context", "github.com/ranxianglei/billion-context.git",
		"https://github.com/ranxianglei/billion-context/tree/master", "billion-context"} {
		p, err := Fetch(context.Background(), source, t.TempDir(), nil)
		if err != nil {
			t.Fatalf("%s: %v", source, err)
		}
		if p.Manifest.Name != "billion-context" || p.Dir != "" || p.Ready || p.Manifest.ModelProxy == "" {
			t.Errorf("%s: %+v", source, p)
		}
	}
	if _, err := Fetch(context.Background(), "billion-context", t.TempDir(),
		[]settings.Plugin{{Manifest: settings.PluginManifest{Name: "billion-context"}}}); err != ErrExists {
		t.Errorf("second install: %v", err)
	}
}

func TestReadClaudePlugin(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, text string) {
		path := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(".claude-plugin/plugin.json", `{"name":"tools","description":"Some tools"}`)
	write(".mcp.json", `{"mcpServers":{"db":{"command":"${CLAUDE_PLUGIN_ROOT}/bin/db","args":["--x"]},"web":{"type":"http","url":"https://e.com/mcp"}}}`)
	write("skills/review/SKILL.md", "---\nname: review\ndescription: d\n---\n")
	p, err := Fetch(context.Background(), dir, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if p.Manifest.Name != "tools" || len(p.Manifest.MCPServers) != 2 || len(p.Manifest.Skills) != 1 || !p.Ready {
		t.Fatalf("plugin = %+v", p)
	}
	servers := MCPServers([]settings.Plugin{p})
	if servers[0].Name != "tools-db" || servers[0].Command != filepath.Join(dir, "bin", "db") || servers[1].Transport != "http" {
		t.Errorf("servers = %+v", servers)
	}
	if dirs := SkillDirs([]settings.Plugin{p}); len(dirs) != 1 || dirs[0] != filepath.Join(dir, "skills") {
		t.Errorf("skill dirs = %v", dirs)
	}
}

func TestRouteProvider(t *testing.T) {
	p := settings.Plugin{Manifest: settings.PluginManifest{ModelProxy: "http://127.0.0.1:8787/bili/{base_url}"}}
	def := RouteProvider(providers.Definition{Style: providers.StyleAnthropic}, []settings.Plugin{p})
	if def.BaseURL != "http://127.0.0.1:8787/bili/https://api.anthropic.com/v1" {
		t.Errorf("anthropic = %s", def.BaseURL)
	}
	def = RouteProvider(providers.Definition{Style: providers.StyleOpenAI, BaseURL: "https://api.openai.com/v1/"}, []settings.Plugin{p})
	if def.BaseURL != "http://127.0.0.1:8787/bili/https://api.openai.com/v1" {
		t.Errorf("openai = %s", def.BaseURL)
	}
}

func TestEnsureUsesRunningService(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	defer server.Close()
	m := NewManager(nil)
	p := settings.Plugin{Enabled: true, Ready: true, Manifest: settings.PluginManifest{Name: "x",
		Service: &settings.PluginService{Command: []string{"does-not-exist"}, Health: server.URL}}}
	if err := m.Ensure(context.Background(), Active([]settings.Plugin{p})); err != nil {
		t.Fatal(err)
	}
	p.Manifest.Service.Health = "http://127.0.0.1:1/none"
	if err := m.Ensure(context.Background(), []settings.Plugin{p}); err == nil {
		t.Error("a missing program started")
	}
}
