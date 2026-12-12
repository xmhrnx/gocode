package agent

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"gocode/internal/settings"
	"gocode/internal/tools"
	filetools "gocode/internal/tools/files"
	shelltools "gocode/internal/tools/shell"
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
		"write inside":   {filetools.WriteFile{}, pathArgs("main.go")},
		"command inside": {shelltools.Bash{}, commandArgs("go test ./...")},
		"read outside":   {filetools.ReadFile{}, pathArgs(outside)},
		"look outside":   {shelltools.Bash{}, commandArgs("ls ../other && cat ../other/x.go 2>/dev/null")},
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
		"write outside":  {filetools.WriteFile{}, pathArgs(outside)},
		"edit outside":   {filetools.EditFile{}, pathArgs("../other/x.go")},
		"remove outside": {shelltools.Bash{}, commandArgs("rm -rf ../other 2>/dev/null")},
		"redirect":       {shelltools.Bash{}, commandArgs("echo x > ../other/x.go")},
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
		if v := perms.Check(filetools.WriteFile{}, env, pathArgs("../a.txt")); v.Policy != settings.PolicyDeny {
			t.Errorf("%s: %+v", mode, v)
		}
	}
}

func TestProtectedPathsAreDeniedInEveryMode(t *testing.T) {
	env := permissionEnv(t)
	secret := filepath.Join(env.Protected[0], "key")
	for _, mode := range []Mode{ModeAsk, ModeAutoEdit, ModeFullAccess} {
		perms := NewPermissions(mode, settings.Default().Agent)
		if v := perms.Check(filetools.ReadFile{}, env, pathArgs(secret)); v.Policy != settings.PolicyDeny {
			t.Errorf("%s read: %+v", mode, v)
		}
		if v := perms.Check(shelltools.Bash{}, env, commandArgs("cat "+secret)); v.Policy != settings.PolicyDeny {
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
	if v := perms.Check(filetools.ReadFile{}, env, pathArgs(reference)); v.Policy != settings.PolicyAllow {
		t.Errorf("read: %+v", v)
	}
	if v := perms.Check(filetools.WriteFile{}, env, pathArgs(reference)); v.Policy != settings.PolicyDeny {
		t.Errorf("write: %+v", v)
	}
	if v := perms.Check(filetools.ReadFile{}, env, pathArgs(filepath.Join(env.Protected[0], "key"))); v.Policy != settings.PolicyDeny {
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
		if v := perms.Check(filetools.ListDir{}, env, pathArgs(gobin)); v.Policy != settings.PolicyAllow {
			t.Errorf("%s list: %+v", mode, v)
		}
		if v := perms.Check(shelltools.Bash{}, env, commandArgs("ls "+gobin+" 2>/dev/null")); mode == ModeFullAccess && v.Policy != settings.PolicyAllow {
			t.Errorf("%s command: %+v", mode, v)
		}
		if v := perms.Check(shelltools.Bash{}, env, commandArgs("rm -rf "+gobin)); v.Policy != settings.PolicyDeny {
			t.Errorf("%s removal: %+v", mode, v)
		}
		if v := perms.Check(filetools.WriteFile{}, env, pathArgs(filepath.Join(gobin, "x"))); v.Policy != settings.PolicyDeny {
			t.Errorf("%s write: %+v", mode, v)
		}
	}
}

func TestReadOnlyShellCommandsMentioningToolPathsAreAllowed(t *testing.T) {
	env := permissionEnv(t)
	perms := NewPermissions(ModeAsk, settings.Default().Agent)
	allowed := []string{
		"ls /usr/local/go/bin 2>/dev/null; echo PATH=$PATH",
		"find /usr/local/go -maxdepth 2 -name go 2>/dev/null; ls /opt/homebrew/bin",
		"grep -rn install /usr/local/go/src 2>/dev/null",
	}
	for _, command := range allowed {
		if v := perms.Check(shelltools.Bash{}, env, commandArgs(command)); v.Policy != settings.PolicyAllow {
			t.Errorf("%q: %+v", command, v)
		}
	}
	// A build is not a read: it may ask under the default execute policy,
	// but it must not be denied for naming the toolchain on PATH.
	if v := perms.Check(shelltools.Bash{}, env, commandArgs("export PATH=/usr/local/go/bin:$HOME/go/bin:$PATH && go test ./...")); v.Policy == settings.PolicyDeny || len(v.Outside) != 0 {
		t.Errorf("build command: %+v", v)
	}
}

func TestScratchWritesAreAllowedAndOtherOutsideWritesAreNot(t *testing.T) {
	env := permissionEnv(t)
	perms := NewPermissions(ModeAsk, settings.Default().Agent)
	for _, command := range []string{
		"echo log > /tmp/gocode-test.log",
		"rm -rf /tmp/gocode-test.log",
	} {
		if v := perms.Check(shelltools.Bash{}, env, commandArgs(command)); v.Policy != settings.PolicyAllow {
			t.Errorf("%q: %+v", command, v)
		}
	}
	for _, command := range []string{
		"echo x > /work/other/x.txt",
		"cp a.txt /work/other/x.txt",
		"rm -rf /work/other",
	} {
		if v := perms.Check(shelltools.Bash{}, env, commandArgs(command)); v.Policy != settings.PolicyDeny {
			t.Errorf("%q: %+v", command, v)
		}
	}
}
