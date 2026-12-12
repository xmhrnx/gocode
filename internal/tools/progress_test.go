package tools

import (
	"strings"
	"sync"
	"testing"
)

type recorder struct {
	mu   sync.Mutex
	seen []Progress
}

func (r *recorder) env(dir string) Env {
	return Env{WorkDir: dir, Progress: func(p Progress) { r.mu.Lock(); r.seen = append(r.seen, p); r.mu.Unlock() }}
}

func (r *recorder) last() Progress {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.seen) == 0 {
		return Progress{Fraction: -2}
	}
	return r.seen[len(r.seen)-1]
}

func TestScannerReadsPercentagesFromRedrawnLines(t *testing.T) {
	var r recorder
	s := newProgressScanner(r.env(""))
	s.Write([]byte("Downloading model.bin\n 12%|██        | 1.2G/10G\r"))
	if got := r.last(); got.Fraction != 0.12 || !strings.Contains(got.Detail, "1.2G/10G") {
		t.Fatalf("got %+v", got)
	}
	s.Write([]byte(" 100%|██████████| 10G/10G\n"))
	if got := r.last(); got.Fraction != 1 {
		t.Fatalf("got %+v", got)
	}
}
