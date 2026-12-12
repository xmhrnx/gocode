package agenttools

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestLSPRejectsBadArgs(t *testing.T) {
	env := newTestEnv(t, map[string]string{"main.go": "package main\n"})
	if result := runTool(t, LSP{}, env, lspArgs{Operation: "definition", Path: "main.go", Line: 0, Character: 1}); !result.IsError {
		t.Fatal("zero line accepted")
	}
	if result := runTool(t, LSP{}, env, lspArgs{Operation: "nonsense", Path: "main.go", Line: 1, Character: 1}); !result.IsError {
		t.Fatal("unknown operation accepted")
	}
}

func TestLSPRunsGopls(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fixture is a Unix shell script")
	}
	bin := t.TempDir()
	script := filepath.Join(bin, "gopls")
	if err := os.WriteFile(script, []byte("#!/bin/sh\necho \"definition: /tmp/x.go:3:5\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	env := newTestEnv(t, map[string]string{"main.go": "package main\n"})
	result := runTool(t, LSP{}, env, lspArgs{Operation: "definition", Path: "main.go", Line: 1, Character: 1})
	if result.IsError || !strings.Contains(result.Output, "definition: /tmp/x.go:3:5") {
		t.Fatalf("gopls result: %+v", result)
	}
}
