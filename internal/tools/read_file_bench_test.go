package tools

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func BenchmarkReadFileFirstPage(b *testing.B) {
	dir := b.TempDir()
	path := filepath.Join(dir, "large.txt")
	content := strings.Repeat(strings.Repeat("source ", 18)+"\n", 80000)
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		b.Fatal(err)
	}
	env := Env{WorkDir: dir}
	args := json.RawMessage(`{"path":"large.txt"}`)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if res := (ReadFile{}).Run(b.Context(), env, args); res.IsError {
			b.Fatal(res.Output)
		}
	}
}
