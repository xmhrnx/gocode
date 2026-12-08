package plugins

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"gocode/internal/proc"
)

var goos = runtime.GOOS

// extraPath are folders where tools installed for the user land but which
// an app started from the desktop may not have on its PATH.
func extraPath() []string {
	home, _ := os.UserHomeDir()
	if home == "" {
		return nil
	}
	if goos == "windows" {
		return []string{filepath.Join(os.Getenv("APPDATA"), "npm")}
	}
	return []string{filepath.Join(home, ".local", "bin"), "/usr/local/bin", "/opt/homebrew/bin",
		filepath.Join(home, ".npm-global", "bin"), filepath.Join(home, ".volta", "bin")}
}

// pathEnv is PATH with extraPath added.
func pathEnv() string {
	parts := []string{os.Getenv("PATH")}
	parts = append(parts, extraPath()...)
	return strings.Join(parts, string(os.PathListSeparator))
}

// commandFor builds a command, finding its program on the extended PATH.
func commandFor(ctx context.Context, args []string, dir string) (*exec.Cmd, error) {
	if len(args) == 0 || args[0] == "" {
		return nil, errors.New("the plugin names no command to run")
	}
	program, err := lookPath(args[0])
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, program, args[1:]...)
	proc.Hide(cmd)
	if dir != "" {
		cmd.Dir = dir
	}
	cmd.Env = append(os.Environ(), "PATH="+pathEnv())
	return cmd, nil
}

func lookPath(name string) (string, error) {
	if filepath.IsAbs(name) {
		return name, nil
	}
	if path, err := exec.LookPath(name); err == nil {
		return path, nil
	}
	suffixes := []string{""}
	if goos == "windows" {
		suffixes = []string{".cmd", ".exe", ".bat", ""}
	}
	for _, dir := range extraPath() {
		for _, suffix := range suffixes {
			path := filepath.Join(dir, name+suffix)
			if info, err := os.Stat(path); err == nil && !info.IsDir() {
				return path, nil
			}
		}
	}
	return "", fmt.Errorf("%s isn't installed or isn't on the PATH", name)
}
