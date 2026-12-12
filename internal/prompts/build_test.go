package prompts

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildExpandsVarsAndAppendsRules(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "AGENTS.md"), []byte("use tabs"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := Build("wd={{workdir}}", "be brief", Vars{WorkDir: dir}, true)
	for _, want := range []string{"wd=" + dir, "be brief", "use tabs"} {
		if !strings.Contains(got, want) {
			t.Errorf("prompt lacks %q:\n%s", want, got)
		}
	}
}

func TestOrFallsBackOnBlank(t *testing.T) {
	if Or("  ", "x") != "x" || Or("y", "x") != "y" {
		t.Fatal("Or misbehaves")
	}
}

func TestDefaultAgentForModelFamilies(t *testing.T) {
	base := DefaultAgent()
	for _, model := range []string{"gpt-5", "claude-sonnet", "gemini-3", "qwen4", "deepseek-v4", "kimi-k3"} {
		if got := DefaultAgentFor(model); len(got) <= len(base) || got == base {
			t.Errorf("%s got no model guidance", model)
		}
	}
	if got := DefaultAgentFor("some-unknown-model"); got != base {
		t.Errorf("unknown model changed the prompt: %q", got)
	}
}

func TestProjectTreeSkipsNoiseAndIncludesFiles(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{
		"main.go":                 "package main",
		"ui/app.go":               "package ui",
		"ui/components/button.go": "package components",
		"node_modules/x/index.js": "x",
		".git/config":             "x",
	} {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	tree := ProjectTree(dir)
	for _, want := range []string{"main.go", "ui/", "app.go", "components/", "button.go"} {
		if !strings.Contains(tree, want) {
			t.Errorf("tree lacks %q:\n%s", want, tree)
		}
	}
	for _, unwanted := range []string{"node_modules", ".git"} {
		if strings.Contains(tree, unwanted) {
			t.Errorf("tree includes %q:\n%s", unwanted, tree)
		}
	}
}

func TestBuildIncludesProjectTree(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := Build("prompt", "", Vars{WorkDir: dir}, true)
	if !strings.Contains(got, "# Project tree") || !strings.Contains(got, "main.go") {
		t.Fatalf("prompt lacks tree:\n%s", got)
	}
}

func TestBuildIncludesProjectMemory(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".gocode"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".gocode", "MEMORY.md"), []byte("# Project memory\n- run make check before committing\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := Build("prompt", "", Vars{WorkDir: dir}, true)
	if !strings.Contains(got, "# Project memory") || !strings.Contains(got, "run make check before committing") {
		t.Fatalf("prompt lacks memory:\n%s", got)
	}
}
