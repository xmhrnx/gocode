package filetools

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"gocode/internal/tools"
)

type progressRecorder struct {
	mu   sync.Mutex
	seen []tools.Progress
}

func (r *progressRecorder) env(dir string) tools.Env {
	return tools.Env{WorkDir: dir, Progress: func(p tools.Progress) {
		r.mu.Lock()
		r.seen = append(r.seen, p)
		r.mu.Unlock()
	}}
}

func (r *progressRecorder) last() tools.Progress {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.seen) == 0 {
		return tools.Progress{Fraction: -2}
	}
	return r.seen[len(r.seen)-1]
}

func TestDownloadReportsProgressAndWritesTheFile(t *testing.T) {
	body := strings.Repeat("x", 300000)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "300000")
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()
	dir := t.TempDir()
	var r progressRecorder
	args, _ := json.Marshal(downloadArgs{URL: server.URL + "/m.bin", Path: "models/m.bin"})
	result := DownloadFile{}.Run(context.Background(), r.env(dir), args)
	if result.IsError {
		t.Fatal(result.Output)
	}
	data, err := os.ReadFile(filepath.Join(dir, "models", "m.bin"))
	if err != nil || len(data) != len(body) {
		t.Fatalf("file: %d bytes, %v", len(data), err)
	}
	if got := r.last(); got.Fraction != 1 || got.Detail != "293.0 KB of 293.0 KB" {
		t.Fatalf("last progress %+v", got)
	}
	leftovers, _ := filepath.Glob(filepath.Join(dir, "models", ".*part*"))
	if len(leftovers) != 0 {
		t.Errorf("temporary files left: %v", leftovers)
	}
}
