package tools

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Pather is implemented by tools whose calls name files or folders, so the
// permission check can tell whether a call stays in the project folder and
// keep it away from protected paths.
type Pather interface {
	// Paths returns the absolute paths the call would touch.
	Paths(env Env, args json.RawMessage) []string
}

// CallPaths returns the absolute paths a call would touch, or nil when the
// tool names none.
func CallPaths(tool Tool, env Env, args json.RawMessage) []string {
	if pather, ok := tool.(Pather); ok {
		return pather.Paths(env, args)
	}
	return nil
}

// ExpandPaths turns configured paths ("~/.ssh", "$HOME/x", "/etc") into
// clean absolute ones; blank lines and relative paths are left out.
func ExpandPaths(paths []string) []string {
	home, _ := os.UserHomeDir()
	expanded := make([]string, 0, len(paths))
	for _, path := range paths {
		path = strings.TrimSpace(os.ExpandEnv(strings.TrimSpace(path)))
		if path == "" {
			continue
		}
		if home != "" && (path == "~" || strings.HasPrefix(path, "~/") || strings.HasPrefix(path, `~\`)) {
			path = filepath.Join(home, path[1:])
		}
		path = nativePath(path)
		if filepath.IsAbs(path) {
			expanded = append(expanded, filepath.Clean(path))
		}
	}
	return expanded
}

// ProtectedPath returns the protected path that abs lies in, or "" when
// it may be touched. A protected folder that holds the project folder
// doesn't keep the agent out of the project itself. Symbolic links are
// followed, so a link in the project can't lead into a protected folder.
func ProtectedPath(env Env, abs string) string {
	if len(env.Protected) == 0 {
		return ""
	}
	real := resolveExisting(abs)
	if AllowedPath(env, abs) {
		return ""
	}
	if real != abs {
		return protectedAmong(env, abs, real)
	}
	return protectedAmong(env, abs)
}

// AllowedPath reports whether abs lies in one of the allowed paths, both
// as named and with symbolic links followed, so a link in an allowed
// folder can't lead into a protected one.
func AllowedPath(env Env, abs string) bool {
	if len(env.Allowed) == 0 {
		return false
	}
	real := resolveExisting(abs)
	for _, root := range env.Allowed {
		realRoot := resolveExisting(root)
		named := Within(abs, root) || Within(abs, realRoot)
		if named && (Within(real, root) || Within(real, realRoot)) {
			return true
		}
	}
	return false
}

// allowedNamed is AllowedPath without following links, for walks, which
// don't follow them either.
func allowedNamed(env Env, abs string) bool {
	for _, root := range env.Allowed {
		if Within(abs, root) {
			return true
		}
	}
	return false
}

// protectedAmong returns the protected path any of candidates lies in.
// Protected roots are compared as written and with their symbolic links
// resolved, so a temp folder reached as /var and as /private/var names the
// same protection on macOS.
func protectedAmong(env Env, candidates ...string) string {
	workDir := resolveExisting(env.WorkDir)
	for _, protected := range env.Protected {
		realProtected := resolveExisting(protected)
		for _, path := range candidates {
			for _, root := range []string{protected, realProtected} {
				if !Within(path, root) {
					continue
				}
				if env.WorkDir != "" &&
					(Within(env.WorkDir, root) || Within(workDir, root)) &&
					(Within(path, env.WorkDir) || Within(path, workDir)) {
					continue
				}
				return protected
			}
		}
	}
	return ""
}

// InProject reports whether abs lies in the project folder, both as
// named and with symbolic links followed, so a link in the project can't
// lead a change out of it.
func InProject(env Env, abs string) bool {
	if !Within(abs, env.WorkDir) {
		return false
	}
	real := resolveExisting(abs)
	return Within(real, env.WorkDir) || Within(real, resolveExisting(env.WorkDir))
}

// Within reports whether path is root or lies inside it.
func Within(path, root string) bool {
	if root == "" {
		return false
	}
	rel, err := filepath.Rel(foldCase(root), foldCase(path))
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel))
}

// foldCase lowers paths on systems whose file names ignore case.
func foldCase(path string) string {
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		return strings.ToLower(path)
	}
	return path
}

// resolveExisting follows symbolic links in the longest part of abs that
// exists, keeping the rest as written.
func resolveExisting(abs string) string {
	rest := ""
	for path := abs; ; {
		if real, err := filepath.EvalSymlinks(path); err == nil {
			return filepath.Join(real, rest)
		}
		parent := filepath.Dir(path)
		if parent == path {
			return abs
		}
		rest = filepath.Join(filepath.Base(path), rest)
		path = parent
	}
}

// protectedError is the error a file tool returns for a protected path.
func protectedError(abs, protected string) error {
	return fmt.Errorf("%s is inside %s, which is protected in Settings → Permissions; the agent may not touch it, so do not try another way", abs, protected)
}

// pathArgs is the argument every file tool names its target with.
type pathArgs struct {
	Path string `json:"path"`
}

// pathOf returns the absolute path a file tool's call names; fallback is
// used when the call leaves the path out, "" meaning there is none.
func pathOf(env Env, raw json.RawMessage, fallback string) []string {
	var args pathArgs
	summaryArgs(raw, &args)
	if strings.TrimSpace(args.Path) == "" {
		args.Path = fallback
	}
	if args.Path == "" {
		return nil
	}
	abs, err := expandPath(env, args.Path)
	if err != nil {
		return nil
	}
	return []string{abs}
}

// DefaultProtectedPaths are the private folders the agent is kept out of
// on a fresh install: keys, credentials, browser profiles and GoCode's own
// settings. System folders aren't among them: the agent may read them,
// and like everything outside the project folder they can't be changed.
func DefaultProtectedPaths() []string {
	private := []string{
		"~/.ssh", "~/.gnupg", "~/.aws", "~/.azure", "~/.kube", "~/.docker",
		"~/.netrc", "~/.git-credentials", "~/.npmrc", "~/.pypirc",
		"~/.config/gh", "~/.config/gcloud", "~/.password-store",
	}
	switch runtime.GOOS {
	case "windows":
		return append(private,
			`~\AppData\Roaming\gocode`,
			`~\AppData\Roaming\Microsoft\Credentials`, `~\AppData\Local\Microsoft\Credentials`,
			`~\AppData\Roaming\Microsoft\Protect`,
			`~\AppData\Local\Google\Chrome\User Data`, `~\AppData\Local\Microsoft\Edge\User Data`,
			`~\AppData\Roaming\Mozilla\Firefox`,
		)
	case "darwin":
		return append(private,
			"~/Library/Application Support/gocode",
			"~/Library/Keychains", "~/Library/Cookies", "~/Library/Mail", "~/Library/Messages",
			"~/Library/Safari", "~/Library/Application Support/Google/Chrome",
			"~/Library/Application Support/Firefox",
		)
	}
	return append(private,
		"~/.config/gocode", "~/.local/share/keyrings",
		"~/.mozilla", "~/.config/google-chrome", "~/.config/chromium",
	)
}

// DefaultAllowedPaths are the folders inside the default protected paths
// the agent may use: GoCode's skills and plugins, whose instructions send
// the agent to their own files.
func DefaultAllowedPaths() []string {
	switch runtime.GOOS {
	case "windows":
		return []string{`~\AppData\Roaming\gocode\skills`, `~\AppData\Roaming\gocode\plugins`}
	case "darwin":
		return []string{"~/Library/Application Support/gocode/skills", "~/Library/Application Support/gocode/plugins"}
	}
	return []string{"~/.config/gocode/skills", "~/.config/gocode/plugins"}
}

// FoldCase lowers paths on systems whose file names ignore case.
func FoldCase(path string) string { return foldCase(path) }

// ResolveExisting follows symbolic links in the longest existing prefix.
func ResolveExisting(abs string) string { return resolveExisting(abs) }

// ProtectedAmong returns the protected path any candidate lies in.
func ProtectedAmong(env Env, candidates ...string) string { return protectedAmong(env, candidates...) }

// AllowedNamed reports whether abs lies in an allowed path without
// following links, for walks that do not follow them either.
func AllowedNamed(env Env, abs string) bool { return allowedNamed(env, abs) }

// ToolExempts reports whether a tool folder inside a protected path keeps
// that path readable.
func ToolExempts(env Env, path, protected string) bool { return toolExempts(env, path, protected) }

// PathOf returns the absolute path a file tool's call names; fallback is
// used when the call leaves the path out, "" meaning there is none.
func PathOf(env Env, raw json.RawMessage, fallback string) []string {
	return pathOf(env, raw, fallback)
}
