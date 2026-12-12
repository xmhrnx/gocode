package filetools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestEditAndOverwriteRequireARead(t *testing.T) {
	env := newTestEnv(t, map[string]string{"f.txt": "one\ntwo\n"})
	env.ReadFiles = map[string]bool{}
	env.ReadTimes = map[string]time.Time{}
	edit := runTool(t, EditFile{}, env, editFileArgs{Path: "f.txt", OldString: "one", NewString: "1"})
	if !edit.IsError || !strings.Contains(edit.Output, "before changing it") {
		t.Fatalf("edit without read: %+v", edit)
	}
	overwrite := runTool(t, WriteFile{}, env, writeFileArgs{Path: "f.txt", Content: "new\n"})
	if !overwrite.IsError || !strings.Contains(overwrite.Output, "before changing it") {
		t.Fatalf("overwrite without read: %+v", overwrite)
	}
	read := runTool(t, ReadFile{}, env, readFileArgs{Path: "f.txt"})
	if read.IsError {
		t.Fatal(read.Output)
	}
	edit = runTool(t, EditFile{}, env, editFileArgs{Path: "f.txt", OldString: "one", NewString: "1"})
	if edit.IsError {
		t.Fatalf("edit after read: %+v", edit)
	}
	overwrite = runTool(t, WriteFile{}, env, writeFileArgs{Path: "f.txt", Content: "new\n"})
	if overwrite.IsError {
		t.Fatalf("overwrite after read: %+v", overwrite)
	}
}

func TestCreatingANewFileDoesNotRequireARead(t *testing.T) {
	env := newTestEnv(t, nil)
	env.ReadFiles = map[string]bool{}
	env.ReadTimes = map[string]time.Time{}
	result := runTool(t, WriteFile{}, env, writeFileArgs{Path: "new.txt", Content: "hi\n"})
	if result.IsError {
		t.Fatalf("create failed: %+v", result)
	}
}

func TestWriteRefusesAFileChangedSinceRead(t *testing.T) {
	env := newTestEnv(t, map[string]string{"f.txt": "one\n"})
	env.ReadFiles = map[string]bool{}
	env.ReadTimes = map[string]time.Time{}
	if read := runTool(t, ReadFile{}, env, readFileArgs{Path: "f.txt"}); read.IsError {
		t.Fatal(read.Output)
	}
	path := filepath.Join(env.WorkDir, "f.txt")
	// Pretend the read was long ago so the new mtime is clearly newer.
	env.ReadTimes[path] = time.Now().Add(-10 * time.Second)
	if err := os.WriteFile(path, []byte("changed outside\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	result := runTool(t, EditFile{}, env, editFileArgs{Path: "f.txt", OldString: "one", NewString: "1"})
	if !result.IsError || !strings.Contains(result.Output, "changed on disk") {
		t.Fatalf("stale edit: %+v", result)
	}
}
