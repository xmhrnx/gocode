package agent

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"gocode/internal/browser"
	"gocode/internal/llm"
	"gocode/internal/projectexec"
	"gocode/internal/settings"
	"gocode/internal/tools"
)

func TestShellApprovalShowsAndRemembersOnlyTheExactCall(t *testing.T) {
	env := tools.Env{WorkDir: t.TempDir()}
	p := NewPermissions(ModeFullAccess, settings.Default().Agent)
	approved := commandArgs("go version")
	other := commandArgs("go env GOOS")
	if got := p.Check(tools.Bash{}, env, approved); got.Policy != settings.PolicyAsk {
		t.Fatalf("new shell command skipped approval: %+v", got)
	}
	p.AllowAgain(tools.Bash{}, env, approved)
	if got := p.Check(tools.Bash{}, env, approved); got.Policy != settings.PolicyAllow {
		t.Fatalf("same approval was not reusable: %+v", got)
	}
	if got := p.Check(tools.Bash{}, env, other); got.Policy != settings.PolicyAsk {
		t.Fatalf("approval leaked to another command: %+v", got)
	}
	if got := p.Check(tools.Bash{}, env, []byte(`{"description":"Read the Go version","workdir":".","command":"go version"}`)); got.Policy != settings.PolicyAllow {
		t.Fatalf("changing only the label should not require approval: %+v", got)
	}
	otherEnv := env
	otherEnv.WorkDir = t.TempDir()
	if got := p.Check(tools.Bash{}, otherEnv, approved); got.Policy != settings.PolicyAsk {
		t.Fatalf("approval leaked to a different project: %+v", got)
	}
	tool := tools.Bash{}
	cfg := Config{Permissions: p, Env: env, Ask: func(_ context.Context, req PermissionRequest) PermissionAnswer {
		if !strings.HasPrefix(req.Preview, "Working directory: "+env.WorkDir) || !strings.Contains(req.Preview, "\nShell: ") || !strings.HasSuffix(req.Preview, "\ngo env GOOS") || req.Review == "" {
			t.Errorf("review lacks the exact command or scope: %+v", req)
		}
		p.SetMode(ModeReadOnly)
		return PermissionAnswer{Decision: DecisionAllowAlways}
	}}
	_, ok, _ := authorize(t.Context(), cfg, tool, llm.ToolCall{Name: "bash", Arguments: other}, "A model-generated summary", 1)
	if ok {
		t.Fatal("tool was approved after permissions changed")
	}
}

func TestBrowserObservationsCanFollowNetworkPolicy(t *testing.T) {
	cfg := settings.Default().Agent
	cfg.NetworkPolicy = settings.PolicyAllow
	p := NewPermissions(ModeAutoEdit, cfg)
	tool := browser.Tool{}
	if v := p.Check(tool, tools.Env{}, []byte(`{"action":"inspect","tab":7}`)); v.Policy != settings.PolicyAllow || v.OneShot {
		t.Fatalf("passive inspection should not require another prompt: %+v", v)
	}
	for _, call := range []string{`{"action":"click","tab":7,"ref":1}`, `{"action":"evaluate","script":"return 1"}`, `{"action":"open","url":"http://localhost:3000"}`} {
		if v := p.Check(tool, tools.Env{}, []byte(call)); v.Policy != settings.PolicyAsk || !v.OneShot {
			t.Errorf("browser mutation skipped review: %+v", v)
		}
	}
	cfg.NetworkPolicy = settings.PolicyDeny
	p.SetPolicies(cfg)
	if v := p.Check(tool, tools.Env{}, []byte(`{"action":"inspect","tab":7}`)); v.Policy != settings.PolicyDeny {
		t.Fatalf("network denial was ignored: %+v", v)
	}
}

func TestExplicitDenyAndRiskyReviewsWinInEveryMode(t *testing.T) {
	env := tools.Env{WorkDir: t.TempDir()}
	writeFixture(t, env.WorkDir, "app.txt", "existing\n")
	for _, mode := range []Mode{ModeAsk, ModeAutoEdit, ModeFullAccess} {
		cfg := settings.Default().Agent
		cfg.NetworkPolicy = settings.PolicyAllow
		cfg.WritePolicy = settings.PolicyDeny
		perms := NewPermissions(mode, cfg)
		if perms.Offers(tools.DownloadFile{}) || perms.Check(tools.DownloadFile{}, env, pathArgs("new.bin")).Policy != settings.PolicyDeny {
			t.Fatalf("%s: download bypassed write denial", mode)
		}
		cfg.WritePolicy = settings.PolicyAllow
		perms.SetPolicies(cfg)
		v := perms.Check(tools.WriteFile{}, env, pathArgs("app.txt"))
		if mode != ModeFullAccess && (v.Policy != settings.PolicyAsk || !v.OneShot) {
			t.Fatalf("%s: replacing an existing file must be reviewed: %+v", mode, v)
		}
		if mode == ModeFullAccess && v.Policy != settings.PolicyAllow {
			t.Fatalf("project mode prompted for a native in-project replacement: %+v", v)
		}
		for _, command := range []string{"rm -rf build", "git reset --hard HEAD", "git clean -fd", "git push --force origin main", "sudo true"} {
			if v := perms.Check(tools.Bash{}, env, commandArgs(command)); v.Policy != settings.PolicyDeny {
				t.Fatalf("%s: %q not denied: %+v", mode, command, v)
			}
		}
	}
	perms := NewPermissions(ModeAutoEdit, settings.Default().Agent)
	if v := perms.Check(tools.EditFile{}, env, pathArgs("app.txt")); v.Policy != settings.PolicyAllow {
		t.Fatalf("targeted workspace edits should remain frictionless: %+v", v)
	}
	if v := perms.Check(tools.ReadFile{}, env, pathArgs(filepath.Join(filepath.Dir(env.WorkDir), "other.txt"))); v.Policy != settings.PolicyAsk ||
		!strings.Contains(v.Review, "outside") {
		t.Fatalf("unconfigured outside read was not reviewed: %+v", v)
	}
}

func TestProjectShellOnlyAutoRunsWithConfinement(t *testing.T) {
	cfg := settings.Default().Agent
	p := NewPermissions(ModeFullAccess, cfg)
	tool := tools.Bash{}
	env := tools.Env{WorkDir: t.TempDir()}
	call := commandArgs("go test ./...")
	if got := p.Check(tool, env, call); got.Policy != settings.PolicyAsk {
		t.Fatalf("unconfined shell skipped review: %+v", got)
	}
	env.ProjectShell = new(projectexec.Sandbox) // policy test only; never launch this handle
	if got := p.Check(tool, env, call); got.Policy != settings.PolicyAllow {
		t.Fatalf("confined shell prompted: %+v", got)
	}
	p.SetMode(ModeAsk)
	if got := p.Check(tool, env, call); got.Policy != settings.PolicyAsk {
		t.Fatalf("Ask mode lost shell review: %+v", got)
	}
	p.SetMode(ModeFullAccess)
	cfg.WritePolicy = settings.PolicyDeny
	p.SetPolicies(cfg)
	if got := p.Check(tool, env, call); got.Policy != settings.PolicyDeny {
		t.Fatalf("confined shell bypassed Write denial: %+v", got)
	}
}

func TestGitInspectionAvailableWithoutShellInReadOnly(t *testing.T) {
	p := NewPermissions(ModeReadOnly, settings.Default().Agent)
	env := tools.Env{WorkDir: t.TempDir()}
	if p.Offers(tools.Bash{}) || !p.Offers(tools.GitInspect{}) ||
		p.Check(tools.GitInspect{}, env, nil).Policy != settings.PolicyAllow {
		t.Fatal("read-only repository inspection is not reachable")
	}
}
