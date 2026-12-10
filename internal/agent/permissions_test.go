package agent

import (
	"encoding/json"
	"path/filepath"
	"testing"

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

func TestFullAccessLooksAnywhereButChangesOnlyTheProject(t *testing.T) {
	env := permissionEnv(t)
	perms := NewPermissions(ModeFullAccess, settings.Default().Agent)
	outside := filepath.Join(filepath.Dir(env.WorkDir), "other", "x.go")
	allowed := map[string]struct {
		tool tools.Tool
		args json.RawMessage
	}{
		"write inside":   {tools.WriteFile{}, pathArgs("main.go")},
		"command inside": {tools.Bash{}, commandArgs("go test ./...")},
		"read outside":   {tools.ReadFile{}, pathArgs(outside)},
		"look outside":   {tools.Bash{}, commandArgs("ls ../other && cat ../other/x.go 2>/dev/null")},
	}
	for name, call := range allowed {
		if v := perms.Check(call.tool, env, call.args); v.Policy != settings.PolicyAllow {
			t.Errorf("%s: %+v", name, v)
		}
	}
	denied := map[string]struct {
		tool tools.Tool
		args json.RawMessage
	}{
		"write outside":  {tools.WriteFile{}, pathArgs(outside)},
		"edit outside":   {tools.EditFile{}, pathArgs("../other/x.go")},
		"remove outside": {tools.Bash{}, commandArgs("rm -rf ../other 2>/dev/null")},
		"redirect":       {tools.Bash{}, commandArgs("echo x > ../other/x.go")},
	}
	for name, call := range denied {
		if v := perms.Check(call.tool, env, call.args); v.Policy != settings.PolicyDeny || len(v.Outside) == 0 {
			t.Errorf("%s: %+v", name, v)
		}
	}
}

func TestChangesOutsideAreDeniedInEveryMode(t *testing.T) {
	env := permissionEnv(t)
	for _, mode := range []Mode{ModeAsk, ModeAutoEdit, ModeFullAccess} {
		perms := NewPermissions(mode, settings.Default().Agent)
		perms.AllowAlways("write_file")
		if v := perms.Check(tools.WriteFile{}, env, pathArgs("../a.txt")); v.Policy != settings.PolicyDeny {
			t.Errorf("%s: %+v", mode, v)
		}
	}
}

func TestProtectedPathsAreDeniedInEveryMode(t *testing.T) {
	env := permissionEnv(t)
	secret := filepath.Join(env.Protected[0], "key")
	for _, mode := range []Mode{ModeAsk, ModeAutoEdit, ModeFullAccess} {
		perms := NewPermissions(mode, settings.Default().Agent)
		if v := perms.Check(tools.ReadFile{}, env, pathArgs(secret)); v.Policy != settings.PolicyDeny {
			t.Errorf("%s read: %+v", mode, v)
		}
		if v := perms.Check(tools.Bash{}, env, commandArgs("cat "+secret)); v.Policy != settings.PolicyDeny {
			t.Errorf("%s command: %+v", mode, v)
		}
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
	if v := perms.Check(tools.WriteFile{}, env, pathArgs(reference)); v.Policy != settings.PolicyDeny {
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
