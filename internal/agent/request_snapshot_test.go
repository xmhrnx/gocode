package agent

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gocode/internal/llm"
	"gocode/internal/prompts"
	"gocode/internal/settings"
	"gocode/internal/skills"
	"gocode/internal/tools"

	"gocode/internal/toolset"
)

func TestReadOnlyRequestAdvertisesOnlyReachableTools(t *testing.T) {
	s := settings.Default()
	s.Agent.NetworkPolicy = settings.PolicyDeny
	cfg := Config{
		Tools: toolset.Default(), Permissions: NewPermissions(ModeReadOnly, s.Agent),
		ToolGuidance: prompts.ToolGuidance, WebSearch: true,
	}
	req := cfg.request(nil)
	var names []string
	for _, spec := range req.Tools {
		names = append(names, spec.Name)
	}
	for _, denied := range []string{"write_file", "edit_file", "bash", "web_fetch", "download_file"} {
		if slices.Contains(names, denied) || strings.Contains(req.System, "`"+denied+"`") {
			t.Errorf("denied tool %s leaked into the request", denied)
		}
	}
	if req.WebSearch || !slices.Contains(names, "read_file") || !strings.Contains(req.System, "`read_file`") {
		t.Fatalf("wrong read-only request: %+v", req)
	}
}

func TestBudgetFollowsModelUserAndNewToolOutput(t *testing.T) {
	cfg := Config{ContextWindow: 50_000, ModelMaxTokens: 48_000, MaxTokens: 20_000}
	reply := llm.Message{Role: llm.RoleUser, Parts: []llm.Part{llm.ToolResultPart(llm.ToolResult{Content: strings.Repeat("x", 90_000)})}}
	if cfg.request(nil).MaxTokens != 20_000 || cfg.request([]llm.Message{reply}).MaxTokens >= 20_000 {
		t.Fatal("budget did not reserve space for the newly appended result")
	}
	cfg.ModelMaxTokens = 8_192
	if got := cfg.request(nil).MaxTokens; got != 8_192 {
		t.Fatalf("model cap was not enforced: %d", got)
	}
	if got := (Config{}).request(nil).MaxTokens; got != fallbackOutputTokens {
		t.Fatalf("fallback = %d", got)
	}
}

func TestNestedRulesStayScopedAndDeduplicated(t *testing.T) {
	root := t.TempDir()
	for name, body := range map[string]string{
		"AGENTS.md":           "root rule",
		"web/AGENTS.md":       "web rule",
		"web/admin/CLAUDE.md": "admin rule",
		"web/admin/app.html":  "app body",
		"docs/AGENTS.md":      "unrelated rule",
	} {
		writeFixture(t, root, name, body)
	}
	perm := NewPermissions(ModeAsk, settings.Default().Agent)
	cfg := Config{Tools: toolset.Default(), LoadProjectRules: true, Permissions: perm, Env: tools.Env{WorkDir: root}}
	call := llm.ToolCall{ID: "one", Name: "read_file", Arguments: json.RawMessage(`{"path":"web/admin/app.html"}`)}
	scopes := &scopedRules{}
	got, err := runToolCalls(t.Context(), cfg, []llm.ToolCall{call}, &loopGuard{}, func(Event) {}, scopes)
	if err != nil {
		t.Fatal(err)
	}
	result := got.Parts[0].ToolResult.Content
	for _, want := range []string{"app body", "web rule", "admin rule", `under "web/"`, `under "web/admin/"`} {
		if !strings.Contains(result, want) {
			t.Errorf("missing %q in %s", want, result)
		}
	}
	if strings.Contains(result, "root rule") || strings.Contains(result, "unrelated rule") {
		t.Fatalf("incorrect rule scope: %s", result)
	}
	if got := scopes.discover(cfg, filepath.Join(root, "web/admin/app.html")); got != "" {
		t.Fatalf("repeat re-injected rules: %s", got)
	}
	set := settings.Default().Agent
	set.ReadPolicy = settings.PolicyAsk
	cfg.Permissions = NewPermissions(ModeAsk, set)
	if got := (&scopedRules{}).discover(cfg, filepath.Join(root, "web/admin/app.html")); got != "" {
		t.Fatalf("read permission asked but rules were injected: %s", got)
	}
	cfg.Permissions = perm
	cfg.Env.Protected = []string{filepath.Join(root, "web/admin/CLAUDE.md")}
	if got := (&scopedRules{}).discover(cfg, filepath.Join(root, "web/admin/app.html")); strings.Contains(got, "admin rule") {
		t.Fatal("protected rule leaked")
	}
}

func TestAgentsSkillsDrawFromSameAdvertisedCatalog(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, ".agents/skills/design/frontend/SKILL.md", "---\nname: frontend\ndescription: Build and verify a UI\n---\nInspect the rendered page.\n")
	available, problems := skills.Discover("", root)
	if len(problems) != 0 || len(available) != 1 {
		t.Fatalf("skills=%v problems=%v", available, problems)
	}
	tool := skills.NewCatalogTool(available)
	if !strings.Contains(tool.Spec().Description, "frontend: Build and verify a UI") {
		t.Fatal("skill inventory not in the advertised definition")
	}
	result := tool.Run(context.Background(), tools.Env{}, json.RawMessage(`{"name":"frontend"}`))
	if result.IsError || !strings.Contains(result.Output, "Inspect the rendered page.") {
		t.Fatal(result.Output)
	}
}

func writeFixture(t *testing.T, root, name, body string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
}
