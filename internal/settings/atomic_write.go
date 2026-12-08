package settings

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"

	"gocode/internal/fsretry"
)

// pathLocks lets one write at a time reach each file: saves run in the
// background, and on Windows two renames onto the same file at once make
// one of them fail with "Access is denied".
var pathLocks sync.Map // path -> *sync.Mutex

// WriteFileAtomic writes data to a temporary file beside path and renames
// it into place, so a crash mid-write never leaves a truncated file.
func WriteFileAtomic(path string, data []byte) error {
	return WriteFileAtomicFunc(path, func(w io.Writer) error {
		_, err := w.Write(data)
		return err
	})
}

// WriteFileAtomicFunc is WriteFileAtomic for content written by write,
// which streams it to the file instead of holding all of it in memory.
func WriteFileAtomicFunc(path string, write func(io.Writer) error) error {
	lock, _ := pathLocks.LoadOrStore(filepath.Clean(path), &sync.Mutex{})
	lock.(*sync.Mutex).Lock()
	defer lock.(*sync.Mutex).Unlock()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create %s: %w", filepath.Dir(path), err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	defer os.Remove(tmp.Name())
	buffered := bufio.NewWriterSize(tmp, 64<<10)
	if err := write(buffered); err != nil {
		tmp.Close()
		return fmt.Errorf("write %s: %w", path, err)
	}
	if err := buffered.Flush(); err != nil {
		tmp.Close()
		return fmt.Errorf("write %s: %w", path, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close %s: %w", path, err)
	}
	return fsretry.Do(func() error { return os.Rename(tmp.Name(), path) })
}
