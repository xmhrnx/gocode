//go:build linux

package projectexec

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestSandboxMountsWriteOnlyTheSelectedProjectAndScratch(t *testing.T) {
	root := t.TempDir()
	metadata := filepath.Join(root, ".git")
	if err := os.Mkdir(metadata, 0700); err != nil {
		t.Fatal(err)
	}
	s := &Sandbox{root: root, scratch: t.TempDir(), protected: []string{t.TempDir()}}
	args, err := s.mounts(root)
	if err != nil {
		t.Fatal(err)
	}
	var writable, readonly [][2]string
	for i, arg := range args {
		if arg == "--bind" {
			writable = append(writable, [2]string{args[i+1], args[i+2]})
		}
		if arg == "--ro-bind" {
			readonly = append(readonly, [2]string{args[i+1], args[i+2]})
		}
	}
	want := [][2]string{{s.scratch, "/tmp"}, {root, root}}
	if !slices.Equal(writable, want) {
		t.Fatalf("unexpected writable mounts: %v", writable)
	}
	for _, ro := range [][2]string{{"/", "/"}, {metadata, metadata}} {
		if !slices.Contains(readonly, ro) {
			t.Fatalf("missing read-only mount: %v", ro)
		}
	}
}

func TestWorkspaceAuditRejectsExternalHardLinks(t *testing.T) {
	project := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(outside, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if !auditableProject(t.Context(), project) {
		t.Fatal("ordinary empty project did not pass audit")
	}
	if err := os.Link(outside, filepath.Join(project, "alias")); err != nil {
		t.Skipf("hard links unavailable: %v", err)
	}
	if auditableProject(t.Context(), project) {
		t.Fatal("project hard link to an outside file passed audit")
	}
}

func TestBubblewrapRejectsWritesOutsideProject(t *testing.T) {
	root := filepath.Join(t.TempDir(), "project")
	metadata := filepath.Join(root, ".git")
	if err := os.MkdirAll(metadata, 0700); err != nil {
		t.Fatal(err)
	}
	// This symlink navigates to a disposable fixture outside the writable mount.
	outside := filepath.Join(filepath.Dir(root), "outside")
	if err := os.WriteFile(outside, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "alias")); err != nil {
		t.Fatal(err)
	}
	s := Prepare(t.Context(), root, nil)
	if s == nil {
		t.Skip("system Bubblewrap cannot initialize the project mount on this execution environment")
	}
	defer s.Close()
	script := `printf ok > inside && ! (printf bad > alias) && ! (printf bad > .git/config) && printf scratch > /tmp/scratch-fixture`
	cmd, err := s.Command(t.Context(), root, "/bin/sh", []string{"-c", script}, true)
	if err != nil {
		t.Fatal(err)
	}
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("confined command failed: %v\n%s", err, output)
	}
	for file, want := range map[string]string{outside: "keep", filepath.Join(root, "inside"): "ok", filepath.Join(s.scratch, "scratch-fixture"): "scratch"} {
		if data, err := os.ReadFile(file); err != nil || strings.TrimSpace(string(data)) != want {
			t.Errorf("%s: got %q, %v; want %q", file, data, err, want)
		}
	}
}
