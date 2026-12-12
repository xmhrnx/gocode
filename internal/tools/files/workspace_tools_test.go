package filetools

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFileToolsKeepOutsideFilesIntact(t *testing.T) {
	env := newTestEnv(t, map[string]string{"note.txt": "first\n"})
	out := filepath.Join(t.TempDir(), "untouched.txt")
	if err := os.WriteFile(out, []byte("outside\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if res := runTool(t, WriteFile{}, env, writeFileArgs{Path: out, Content: "second\n"}); !res.IsError {
		t.Fatalf("write accepted for %s", out)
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
