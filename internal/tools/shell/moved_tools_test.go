package shelltools

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"gocode/internal/tools"
)

func TestBashRunsProgramFromToolFolder(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fixture is a Unix shell script")
	}
	work := t.TempDir()
	toolDir := t.TempDir()
	bin := filepath.Join(toolDir, "bin")
	if err := os.MkdirAll(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(bin, "gocode-test-tool")
	if err := os.WriteFile(script, []byte("#!/bin/sh\necho from-tool-folder\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	env := tools.Env{WorkDir: work, Shell: "/bin/sh", Tools: []string{toolDir}}
	result := (Bash{}).Run(t.Context(), env, []byte(`{"command":"gocode-test-tool"}`))
	if result.IsError {
		t.Fatalf("run failed: %s", result.Output)
	}
	if !strings.Contains(result.Output, "from-tool-folder") {
		t.Fatalf("output = %q", result.Output)
	}
}

func TestGitInspectShowsChangesWithoutTouchingIndex(t *testing.T) {
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("Git is not installed")
	}
	env := newTestEnv(t, map[string]string{"note.txt": "first\n"})
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command(git, args...)
		cmd.Dir = env.WorkDir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	run("init", "-q")
	run("add", "note.txt")
	run("-c", "user.name=Fixture", "-c", "user.email=fixture@example.invalid", "commit", "-qm", "first")
	run("config", "diff.external", "echo EXTERNAL_DIFF_SHOULD_NOT_RUN")
	file := filepath.Join(env.WorkDir, "note.txt")
	if err := os.WriteFile(file, []byte("second\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	index := filepath.Join(env.WorkDir, ".git", "index")
	before, err := os.Stat(index)
	if err != nil {
		t.Fatal(err)
	}
	for action, want := range map[string]string{"status": " M note.txt", "diff": "+second", "log": "first"} {
		res := runTool(t, GitInspect{}, env, gitInspectArgs{Action: action})
		if res.IsError || !strings.Contains(res.Output, want) || strings.Contains(res.Output, "EXTERNAL_DIFF_SHOULD_NOT_RUN") {
			t.Fatalf("%s: %+v", action, res)
		}
	}
	after, err := os.Stat(index)
	if err != nil || !before.ModTime().Equal(after.ModTime()) {
		t.Fatal("reading the repository changed the index")
	}
	run("config", "filter.fixture.clean", "echo FILTER_SHOULD_NOT_RUN")
	if res := runTool(t, GitInspect{}, env, gitInspectArgs{Action: "diff"}); !res.IsError || !strings.Contains(res.Output, "may run external code") {
		t.Fatalf("worktree inspection trusted a repository filter: %+v", res)
	}
	if res := runTool(t, GitInspect{}, env, gitInspectArgs{Action: "staged_diff"}); res.IsError {
		t.Fatalf("repository filter should not prevent index inspection: %+v", res)
	}
}

func TestBashRejectsOutsideWorkingDirectory(t *testing.T) {
	env := newTestEnv(t, map[string]string{"sub/marker.txt": ""})
	outDir := t.TempDir()
	outside, _ := json.Marshal(bashArgs{Command: "echo should not run > marker.txt", WorkDir: outDir})
	if res := (Bash{}).Run(t.Context(), env, outside); !res.IsError || !strings.Contains(res.Output, "workdir must be inside") {
		t.Fatalf("outside working directory accepted: %+v", res)
	}
	if _, err := os.Stat(filepath.Join(outDir, "marker.txt")); !os.IsNotExist(err) {
		t.Fatalf("command wrote outside the project: %v", err)
	}
	preview, err := (Bash{}).Preview(env, json.RawMessage(`{"command":"go test ./...","workdir":"sub","description":"something else"}`))
	if err != nil || !strings.Contains(preview, filepath.Join(env.WorkDir, "sub")) || !strings.Contains(preview, "go test ./...") {
		t.Fatalf("preview=%q err=%v", preview, err)
	}
}

func TestCommandPaths(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the cases use Unix paths")
	}
	home, _ := os.UserHomeDir()
	env := tools.Env{WorkDir: "/work/project", Protected: []string{"/opt/Program Files"}}
	tests := []struct {
		command string
		want    []string
	}{
		{"go test ./... 2>/dev/null", nil},
		{"cat ../notes.txt", []string{"/work/notes.txt"}},
		{"ls $HOME/.ssh", []string{filepath.Join(home, ".ssh")}},
		{"cp a.txt /tmp/b.txt", []string{"/tmp/b.txt"}},
		{`ls "/opt/Program Files/x"`, []string{"/opt/Program", "/opt/Program Files/x"}},
		{"curl https://example.com/a", nil},
		{"echo PATH=$PATH", nil},
	}
	for _, tt := range tests {
		got := commandPaths(env, tt.command)
		if strings.Join(got, "|") != strings.Join(tt.want, "|") {
			t.Errorf("%q: got %q, want %q", tt.command, got, tt.want)
		}
	}
}

func TestAllowedPathsInsideProtectedOnes(t *testing.T) {
	env := newTestEnv(t, nil)
	config := t.TempDir()
	skills := filepath.Join(config, "skills")
	reference := filepath.Join(skills, "giode", "references", "window.md")
	if err := os.MkdirAll(filepath.Dir(reference), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(reference, []byte("docs"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(config, "keys.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	env.Protected, env.Allowed = []string{config}, []string{skills}
	if _, err := tools.ResolvePath(env, reference); err != nil {
		t.Errorf("allowed file: %v", err)
	}
	if _, err := tools.ResolvePath(env, filepath.Join(config, "keys.json")); err == nil {
		t.Error("the rest of the protected folder was allowed")
	}
	if got := commandPaths(env, "cat "+reference); len(got) != 1 || got[0] != reference {
		t.Errorf("command paths = %v", got)
	}
	// A link in the allowed folder doesn't lead around the protection.
	if err := os.Symlink(config, filepath.Join(skills, "up")); err != nil {
		t.Skip("no symlinks:", err)
	}
	if _, err := tools.ResolvePath(env, filepath.Join(skills, "up", "keys.json")); err == nil {
		t.Error("link out of the allowed folder was allowed")
	}
}

func TestModifies(t *testing.T) {
	for command, want := range map[string]bool{
		"where go":                          false,
		"ls /usr/local/go/bin 2>/dev/null":  false,
		`dir "C:\Program Files\Go" 2>nul`:   false,
		"go version && go env GOROOT":       false,
		"cat x | grep -i sdk":               false,
		"rm -rf /usr/local/go":              true,
		"echo x > /usr/local/go/VERSION":    true,
		"sed -i s/a/b/ /etc/hosts":          true,
		`Remove-Item C:\tools\x -Recurse`:   true,
		"cp a /opt/b":                       true,
		"sudo apt-get install -y golang-go": true,
		`reg query HKLM\SOFTWARE\GoLang`:    false,
		`reg add HKCU\Software\X /v a`:      true,
		`attrib C:\Go\VERSION`:              false,
		`attrib +r C:\Go\VERSION`:           true,
		"git log --format=%H -1":            false,
		"xargs rm -rf /tmp/x":               true,
		"xargs grep install":                false,
		"find /tmp -name x -exec rm {} \\;": true,
	} {
		if got := Modifies(command); got != want {
			t.Errorf("Modifies(%q) = %v", command, got)
		}
	}
}
