package tools

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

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

func TestFileToolsKeepOutsideAndGitMetadataIntact(t *testing.T) {
	env := newTestEnv(t, map[string]string{".git/config": "fixture config\n", "note.txt": "first\n"})
	out := filepath.Join(t.TempDir(), "untouched.txt")
	if err := os.WriteFile(out, []byte("outside\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{out, ".git/config"} {
		if res := runTool(t, WriteFile{}, env, writeFileArgs{Path: path, Content: "second\n"}); !res.IsError {
			t.Fatalf("write accepted for %s", path)
		}
	}
	link := filepath.Join(env.WorkDir, "linked.txt")
	if err := os.Link(out, link); err == nil {
		if res := runTool(t, WriteFile{}, env, writeFileArgs{Path: "linked.txt", Content: "project copy\n"}); res.IsError {
			t.Fatal(res.Output)
		}
	}
	if data, err := os.ReadFile(out); err != nil || string(data) != "outside\n" {
		t.Fatalf("outside file changed: %q, %v", data, err)
	}
}

func TestDownloadPreservesFileChangedDuringRequest(t *testing.T) {
	env := newTestEnv(t, map[string]string{"download.txt": "before\n"})
	file := filepath.Join(env.WorkDir, "download.txt")
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := os.WriteFile(file, []byte("user edited this file\n"), 0o644); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		fmt.Fprintln(w, "download body")
	}))
	defer s.Close()
	res := runTool(t, DownloadFile{Client: s.Client()}, env, downloadArgs{URL: s.URL, Path: "download.txt"})
	if !res.IsError || !strings.Contains(res.Output, "changed during the download") {
		t.Fatalf("download: %+v", res)
	}
	if data, err := os.ReadFile(file); err != nil || string(data) != "user edited this file\n" {
		t.Fatalf("concurrent edit was lost: %q, %v", data, err)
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
