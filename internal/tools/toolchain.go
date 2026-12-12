package tools

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// DefaultToolPaths are where compilers, SDKs and other tools are usually
// installed. The agent may look in them and run what they hold without
// asking, protected or not, so it can find the tools a task needs; it
// may not change them. The folders on PATH are added to these.
func DefaultToolPaths() []string {
	home := []string{"~/go", "~/sdk", "~/.cargo", "~/.rustup", "~/.local/bin", "~/.nvm", "~/.bun", "~/.deno",
		"~/.pyenv", "~/.sdkman", "~/.dotnet", "~/flutter", "~/.gradle/wrapper", "~/.m2/wrapper"}
	switch runtime.GOOS {
	case "windows":
		for i, path := range home {
			home[i] = strings.ReplaceAll(path, "/", `\`)
		}
		return append(home,
			`C:\Program Files`, `C:\Program Files (x86)`, `C:\ProgramData\chocolatey`,
			`~\AppData\Local\Programs`, `~\AppData\Local\Microsoft\WinGet`, `~\AppData\Roaming\npm`,
			`~\AppData\Local\Android\Sdk`, `~\scoop`, `C:\msys64`, `C:\tools`,
		)
	case "darwin":
		return append(home,
			"/usr/bin", "/usr/local", "/opt/homebrew", "/opt/local", "/bin", "/usr/sbin", "/sbin",
			"/Library/Developer", "/Applications/Xcode.app", "/Library/Java", "~/Library/Android/sdk",
		)
	}
	return append(home,
		"/usr", "/bin", "/sbin", "/opt", "/snap", "/var/lib/snapd/snap", "/nix", "/home/linuxbrew/.linuxbrew",
		"~/Android/Sdk",
	)
}

// PathDirs are the folders on PATH, and for each "bin" folder the one
// holding it, where a toolchain keeps the rest of itself. The root of a
// drive, the home folder and the folders above it are left out.
func PathDirs() []string {
	home, _ := os.UserHomeDir()
	var dirs []string
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		dir = filepath.Clean(strings.Trim(dir, `"`))
		if !filepath.IsAbs(dir) {
			continue
		}
		// A toolchain's bin folder brings the rest of the toolchain, but
		// not when that's a hidden folder in the home folder (~/.local
		// holds other programs' data, not a toolchain).
		if parent := filepath.Dir(dir); strings.EqualFold(filepath.Base(dir), "bin") &&
			!(home != "" && filepath.Dir(parent) == home && strings.HasPrefix(filepath.Base(parent), ".")) {
			dir = parent
		}
		if filepath.Dir(dir) == dir || (home != "" && Within(home, dir)) {
			continue
		}
		dirs = append(dirs, dir)
	}
	return dirs
}

// ToolPath reports whether abs lies in one of the tool folders, as named
// and with symbolic links followed.
func ToolPath(env Env, abs string) bool {
	if len(env.Tools) == 0 {
		return false
	}
	real := resolveExisting(abs)
	for _, root := range env.Tools {
		if Within(abs, root) && (Within(real, root) || Within(real, resolveExisting(root))) {
			return true
		}
	}
	return false
}

// ProtectedForReading is ProtectedPath for looking and running: a tool
// folder inside a protected one, such as a compiler under a protected
// Program Files, stays readable. A protected folder inside a tool folder,
// such as keyrings under ~/.local, stays protected.
func ProtectedForReading(env Env, abs string) string {
	protected := ProtectedPath(env, abs)
	if protected == "" {
		return ""
	}
	real := resolveExisting(abs)
	for _, path := range []string{abs, real} {
		if !toolExempts(env, path, protected) {
			return protected
		}
	}
	return ""
}

// toolExempts reports whether path lies in a tool folder that lies in
// protected. Both folders are compared as written and with symlinks
// resolved, since macOS temp folders are reached under /var and
// /private/var.
func toolExempts(env Env, path, protected string) bool {
	realProtected := resolveExisting(protected)
	for _, root := range env.Tools {
		for _, candidate := range []string{root, resolveExisting(root)} {
			if Within(path, candidate) &&
				(Within(candidate, protected) || Within(candidate, realProtected)) {
				return true
			}
		}
	}
	return false
}
