package tools

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// resolvePath turns a path given by the model into a clean absolute path,
// refusing paths protected in the settings. Relative paths resolve against
// the project root and "~/" against the user's home directory.
func resolvePath(env Env, path string) (string, error) {
	abs, err := expandPath(env, path)
	if err != nil {
		return "", err
	}
	if protected := ProtectedPath(env, abs); protected != "" {
		return "", protectedError(abs, protected)
	}
	return abs, nil
}

// resolveReadPath is resolvePath for reading, which the tool folders
// allow even where they're protected.
func resolveReadPath(env Env, path string) (string, error) {
	abs, err := expandPath(env, path)
	if err != nil {
		return "", err
	}
	if protected := ProtectedForReading(env, abs); protected != "" {
		return "", protectedError(abs, protected)
	}
	return abs, nil
}

// expandPath is resolvePath without the protection check.
func expandPath(env Env, path string) (string, error) {
	path = nativePath(strings.TrimSpace(path))
	if path == "" {
		return "", errors.New("path is required")
	}
	if runtime.GOOS == "windows" {
		canonical, err := canonicalWindowsPath(path)
		if err != nil {
			return "", err
		}
		path = canonical
	}
	if path == "~" || strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		path = filepath.Join(home, path[1:])
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(env.WorkDir, path)
	}
	return filepath.Clean(path), nil
}

// displayPath shows abs relative to the project root when it lies inside
// it, so results stay short and can be passed back to other tools as-is.
func displayPath(env Env, abs string) string {
	if env.WorkDir == "" {
		return abs
	}
	rel, err := filepath.Rel(env.WorkDir, abs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return abs
	}
	return filepath.ToSlash(rel)
}

// ResolvePath is the exported form of resolvePath.
func ResolvePath(env Env, path string) (string, error) { return resolvePath(env, path) }

// ResolveReadPath is the exported form of resolveReadPath.
func ResolveReadPath(env Env, path string) (string, error) { return resolveReadPath(env, path) }

// ResolveWritePath is the exported form of resolveWritePath.
func ResolveWritePath(env Env, path string) (string, error) { return resolveWritePath(env, path) }

// DisplayPath is the exported form of displayPath.
func DisplayPath(env Env, abs string) string { return displayPath(env, abs) }

// ExpandPath is the exported form of expandPath.
func ExpandPath(env Env, path string) (string, error) { return expandPath(env, path) }

// resolveWritePath restricts native mutations even if a caller uses a tool
// directly.
func resolveWritePath(env Env, path string) (string, error) {
	abs, err := resolvePath(env, path)
	if err != nil {
		return "", err
	}
	if !InProject(env, abs) {
		return "", errors.New("the destination must be inside the project")
	}
	return abs, nil
}
