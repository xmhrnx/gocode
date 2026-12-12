package filetools

import (
	"fmt"
	"os"
	"time"

	"gocode/internal/tools"
)

// defaultReadBytes is the read_file budget. Source files deserve more room
// than a command dump; a 30 KB cap sends models to sed/cat instead.
const defaultReadBytes = 200_000

func readBudget(env tools.Env) int {
	if env.ReadOutputBytes > 0 {
		return env.ReadOutputBytes
	}
	return defaultReadBytes
}

// markRead records a successful read of abs.
func markRead(env tools.Env, abs string) {
	if env.ReadFiles != nil {
		env.ReadFiles[abs] = true
	}
	if env.ReadTimes != nil {
		env.ReadTimes[abs] = time.Now()
	}
}

// requireRead refuses to modify an existing file the model has not read in
// this session. It mirrors the edit contract the tool description states.
func requireRead(env tools.Env, abs string, exists bool) error {
	if !exists || env.ReadFiles == nil {
		return nil
	}
	if env.ReadFiles[abs] {
		return nil
	}
	return fmt.Errorf("read %s before changing it: use read_file (or list_dir for a directory), then edit the current content", abs)
}

// requireUnchanged refuses to write a file that changed on disk after the
// model's last read, so a stale edit cannot clobber user work.
func requireUnchanged(env tools.Env, abs string) error {
	if env.ReadTimes == nil {
		return nil
	}
	read, ok := env.ReadTimes[abs]
	if !ok || read.IsZero() {
		return nil
	}
	info, err := os.Stat(abs)
	if err != nil {
		return nil
	}
	// Allow a little slack for filesystems with coarse modification times.
	if info.ModTime().After(read.Add(2 * time.Second)) {
		return fmt.Errorf("%s changed on disk since it was read. Read it again before changing it", abs)
	}
	return nil
}
