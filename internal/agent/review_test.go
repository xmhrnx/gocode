package agent

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"gocode/internal/browser"
	"gocode/internal/llm"
	"gocode/internal/settings"
	"gocode/internal/tools"
	filetools "gocode/internal/tools/files"
	shelltools "gocode/internal/tools/shell"
)

func TestAlwaysAllowRestoresSessionWideToolApproval(t *testing.T) {
	env := tools.Env{WorkDir: t.TempDir()}
	perm := NewPermissions(ModeAsk, settings.Default().Agent)
	tool := shelltools.Bash{}
	asks := 0
	cfg := Config{Permissions: perm, Env: env, Ask: func(_ context.Context, req PermissionRequest) PermissionAnswer {
		asks++
		if !strings.HasSuffix(req.Preview, "\ngo test ./...") {
			t.Errorf("approval did not show the actual command: %q", req.Preview)
		}
		return PermissionAnswer{Decision: DecisionAllowAlways}
	}}
	for _, command := range []string{"go test ./...", "go build ./..."} {
		call := llm.ToolCall{Name: "bash", Arguments: commandArgs(command)}
		if result, ok := authorize(t.Context(), cfg, tool, call, "Run Go", 1); !ok {
			t.Fatalf("command was not authorized: %+v", result)
		}
	}
	if asks != 1 {
		t.Fatalf("expected one approval for bash in the session, got %d", asks)
	}
	if v := perm.Check(tool, env, commandArgs("echo data > ../outside.txt")); v.Policy != settings.PolicyDeny {
		t.Fatalf("tool approval bypassed the outside-write guard: %+v", v)
	}
	if v := NewPermissions(ModeAsk, settings.Default().Agent).Check(tool, env, commandArgs("go build ./...")); v.Policy != settings.PolicyAsk {
		t.Fatalf("tool approval leaked to a new session: %+v", v)
	}
}

func TestBrowserUsesOriginalNetworkPermission(t *testing.T) {
	cfg := settings.Default().Agent
	p := NewPermissions(ModeAsk, cfg)
	tool := browser.Tool{}
	call := []byte(`{"action":"open","url":"http://localhost:3000"}`)
	if v := p.Check(tool, tools.Env{}, call); v.Policy != settings.PolicyAsk {
		t.Fatalf("default browser policy: %+v", v)
	}
	p.SetMode(ModeFullAccess)
	if v := p.Check(tool, tools.Env{}, call); v.Policy != settings.PolicyAllow {
		t.Fatalf("Full access should allow browser calls without an extra review: %+v", v)
	}
}

func TestOutsideFileSearchDoesNotRequireApprovalUnderDefaultReadPolicy(t *testing.T) {
	outside := t.TempDir()
	writeFixture(t, outside, "found.txt", "outside search fixture\n")
	cfg := Config{Permissions: NewPermissions(ModeAsk, settings.Default().Agent),
		Env: tools.Env{WorkDir: t.TempDir()}, Tools: tools.NewRegistry(filetools.Glob{}),
		Ask: func(context.Context, PermissionRequest) PermissionAnswer {
			t.Error("normal outside search should not prompt under the original Read default")
			return PermissionAnswer{Decision: DecisionDeny}
		},
	}
	args, _ := json.Marshal(map[string]string{"path": outside, "pattern": "*.txt"})
	result := runToolCall(t.Context(), cfg, llm.ToolCall{Name: "glob", Arguments: args}, 1, func(Event) {})
	if result.IsError || !strings.Contains(result.Output, "found.txt") {
		t.Fatalf("outside search failed: %+v", result)
	}
}

func TestToolDiscoveryDoesNotInterruptProjectRun(t *testing.T) {
	project, root := t.TempDir(), t.TempDir()
	bin := filepath.Join(root, "bin")
	if err := os.Mkdir(bin, 0700); err != nil {
		t.Fatal(err)
	}
	goName := "go"
	if runtime.GOOS == "windows" {
		goName = "go.exe"
	}
	writeFixture(t, root, "VERSION", "go1.26.11\n")
	if err := os.WriteFile(filepath.Join(bin, goName), []byte("do not execute"), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	protected := t.TempDir()
	cfg := Config{Permissions: NewPermissions(ModeFullAccess, settings.Default().Agent),
		Tools: tools.NewRegistry(shelltools.Bash{}, tools.FindTools{}),
		Env:   tools.Env{WorkDir: project, Shell: filepath.Join(project, "missing-shell"), Protected: []string{protected}},
		Ask: func(context.Context, PermissionRequest) PermissionAnswer {
			t.Error("a native discovery or a blocked action interrupted the user")
			return PermissionAnswer{Decision: DecisionDeny}
		},
	}
	for _, call := range []llm.ToolCall{
		{Name: "find_tools", Arguments: []byte(`{"names":["go","unused-tool"]}`)},
		{Name: "bash", Arguments: commandArgs("where.exe go && go version")},
		{Name: "bash", Arguments: commandArgs("Get-Command go -EA SilentlyContinue; go env GOVERSION")},
	} {
		if got := runToolCall(t.Context(), cfg, call, 1, func(Event) {}); got.IsError || !strings.Contains(got.Output, "go1.26.11") {
			t.Errorf("could not discover tools without a shell: %+v", got)
		}
	}
	for _, command := range []string{`ls "` + protected + `"`, "rm -rf ../other", "echo data > ../other"} {
		call := llm.ToolCall{Name: "bash", Arguments: commandArgs(command)}
		if got := runToolCall(t.Context(), cfg, call, 1, func(Event) {}); !got.IsError {
			t.Errorf("%q: expected the boundary to block the call: %+v", command, got)
		}
	}
	if _, err := os.Stat(filepath.Join(project, "missing-shell")); !os.IsNotExist(err) {
		t.Fatal("fixture unexpectedly has a shell")
	}
}

func TestGitInspectionAvailableWithoutShellInReadOnly(t *testing.T) {
	p := NewPermissions(ModeReadOnly, settings.Default().Agent)
	env := tools.Env{WorkDir: t.TempDir()}
	if p.Offers(shelltools.Bash{}) || !p.Offers(shelltools.GitInspect{}) ||
		p.Check(shelltools.GitInspect{}, env, nil).Policy != settings.PolicyAllow {
		t.Fatal("read-only repository inspection is not reachable")
	}
}
