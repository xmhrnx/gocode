package agent

import (
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"gocode/internal/settings"
	"gocode/internal/tools"
)

func permissionEnv(t *testing.T) tools.Env {
	root := t.TempDir()
	work := filepath.Join(root, "project")
	return tools.Env{WorkDir: work, Protected: []string{filepath.Join(root, "secrets")}}
}

func pathArgs(path string) json.RawMessage {
	raw, _ := json.Marshal(map[string]string{"path": path})
	return raw
}

func commandArgs(command string) json.RawMessage {
	raw, _ := json.Marshal(map[string]string{"command": command})
	return raw
}

func TestFullAccessStaysInProjectFolder(t *testing.T) {
	env := permissionEnv(t)
	perms := NewPermissions(ModeFullAccess, settings.Default().Agent)
	if v := perms.Check(tools.WriteFile{}, env, pathArgs("main.go")); v.Policy != settings.PolicyAllow {
		t.Errorf("inside: %+v", v)
	}
	outside := filepath.Join(filepath.Dir(env.WorkDir), "other", "x.go")
	v := perms.Check(tools.WriteFile{}, env, pathArgs(outside))
	if v.Policy != settings.PolicyAsk || len(v.Outside) != 1 || v.Outside[0] != outside {
		t.Errorf("outside: %+v", v)
	}
	if v := perms.Check(tools.Bash{}, env, commandArgs("go test ./...")); v.Policy != settings.PolicyAllow {
		t.Errorf("command inside: %+v", v)
	}
	if v := perms.Check(tools.Bash{}, env, commandArgs("rm -rf ../other 2>/dev/null")); v.Policy != settings.PolicyAsk {
		t.Errorf("command outside: %+v", v)
	}
}

func TestProtectedPathsAreDeniedInEveryMode(t *testing.T) {
	env := permissionEnv(t)
	secret := filepath.Join(env.Protected[0], "key")
	for _, mode := range []Mode{ModeAsk, ModeAutoEdit, ModeFullAccess, ModeUnrestricted} {
		perms := NewPermissions(mode, settings.Default().Agent)
		if v := perms.Check(tools.ReadFile{}, env, pathArgs(secret)); v.Policy != settings.PolicyDeny {
			t.Errorf("%s read: %+v", mode, v)
		}
		if v := perms.Check(tools.Bash{}, env, commandArgs("cat "+secret)); v.Policy != settings.PolicyDeny {
			t.Errorf("%s command: %+v", mode, v)
		}
	}
}

func TestUnrestrictedAccessExpires(t *testing.T) {
	env := permissionEnv(t)
	now := time.Now()
	perms := NewPermissions(ModeAsk, settings.Default().Agent)
	perms.now = func() time.Time { return now }
	perms.SetMode(ModeUnrestricted, 30*time.Minute)
	outside := pathArgs(filepath.Join(filepath.Dir(env.WorkDir), "x"))
	if v := perms.Check(tools.WriteFile{}, env, outside); v.Policy != settings.PolicyAllow {
		t.Errorf("granted: %+v", v)
	}
	if got := perms.OutsideUntil(); !got.Equal(now.Add(30 * time.Minute)) {
		t.Errorf("until = %v", got)
	}
	now = now.Add(31 * time.Minute)
	if perms.Mode() != ModeFullAccess {
		t.Errorf("mode after expiry = %s", perms.Mode())
	}
	if v := perms.Check(tools.WriteFile{}, env, outside); v.Policy != settings.PolicyAsk {
		t.Errorf("expired: %+v", v)
	}
}

func TestAllowAlwaysCoversOnlyProjectFolder(t *testing.T) {
	env := permissionEnv(t)
	perms := NewPermissions(ModeAsk, settings.Default().Agent)
	perms.AllowAlways("write_file")
	if v := perms.Check(tools.WriteFile{}, env, pathArgs("a.txt")); v.Policy != settings.PolicyAllow {
		t.Errorf("inside: %+v", v)
	}
	if v := perms.Check(tools.WriteFile{}, env, pathArgs("../a.txt")); v.Policy != settings.PolicyAsk {
		t.Errorf("outside: %+v", v)
	}
}

func TestAllowedPathsAreReadWithoutAsking(t *testing.T) {
	env := permissionEnv(t)
	skills := filepath.Join(env.Protected[0], "skills")
	env.Allowed = []string{skills}
	reference := filepath.Join(skills, "giode", "references", "window.md")
	perms := NewPermissions(ModeFullAccess, settings.Default().Agent)
	if v := perms.Check(tools.ReadFile{}, env, pathArgs(reference)); v.Policy != settings.PolicyAllow {
		t.Errorf("read: %+v", v)
	}
	if v := perms.Check(tools.WriteFile{}, env, pathArgs(reference)); v.Policy != settings.PolicyAsk {
		t.Errorf("write: %+v", v)
	}
	if v := perms.Check(tools.ReadFile{}, env, pathArgs(filepath.Join(env.Protected[0], "key"))); v.Policy != settings.PolicyDeny {
		t.Errorf("rest of the protected folder: %+v", v)
	}
}

func TestToolFoldersAreSearchedWithoutAsking(t *testing.T) {
	env := permissionEnv(t)
	system := filepath.Join(filepath.Dir(env.WorkDir), "usr")
	env.Protected = append(env.Protected, system)
	env.Tools = []string{system}
	gobin := filepath.Join(system, "local", "go", "bin")
	for _, mode := range []Mode{ModeAutoEdit, ModeFullAccess} {
		perms := NewPermissions(mode, settings.Default().Agent)
		if v := perms.Check(tools.ListDir{}, env, pathArgs(gobin)); v.Policy != settings.PolicyAllow {
			t.Errorf("%s list: %+v", mode, v)
		}
		if v := perms.Check(tools.Bash{}, env, commandArgs("ls "+gobin+" 2>/dev/null")); mode == ModeFullAccess && v.Policy != settings.PolicyAllow {
			t.Errorf("%s command: %+v", mode, v)
		}
		if v := perms.Check(tools.Bash{}, env, commandArgs("rm -rf "+gobin)); v.Policy != settings.PolicyDeny {
			t.Errorf("%s removal: %+v", mode, v)
		}
		if v := perms.Check(tools.WriteFile{}, env, pathArgs(filepath.Join(gobin, "x"))); v.Policy != settings.PolicyDeny {
			t.Errorf("%s write: %+v", mode, v)
		}
	}
}
