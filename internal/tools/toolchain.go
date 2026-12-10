package tools

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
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
	if protected == "" || (runtime.GOOS == "linux" && protected == "/proc") {
		return protected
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
// protected.
func toolExempts(env Env, path, protected string) bool {
	for _, root := range env.Tools {
		if Within(path, root) && Within(root, protected) {
			return true
		}
	}
	return false
}

// ReadOnlyCall reports whether a call only reads: a reading tool, or a
// command that doesn't look like it changes files.
func ReadOnlyCall(tool Tool, raw json.RawMessage) bool {
	if tool.Access() == AccessRead {
		return true
	}
	if _, ok := tool.(Bash); ok {
		var args bashArgs
		summaryArgs(raw, &args)
		return !Modifies(args.Command)
	}
	return false
}

var (
	modifyingCommand = regexp.MustCompile(`(?i)(^|[\s;|&(` + "`" + `])(rm|rmdir|del|erase|rd|mv|move|ren|rename|cp|copy|xcopy|robocopy|` +
		`remove-item|move-item|copy-item|rename-item|new-item|set-content|add-content|clear-content|out-file|` +
		`chmod|chown|chgrp|ln|mklink|tee|truncate|dd|mkdir|md|touch|install|sudo|doas|runas|shred|unlink|` +
		`format|diskpart|setx|takeown)(\.exe)?($|[\s;|&)])|\bsed\s+(-\w*\s+)*-i|(?i)\breg(\.exe)?\s+(add|delete|import|copy|restore|load)\b|\battrib(\.exe)?\s+[^|;&]*[+-][rahs]\b|\bicacls(\.exe)?\s+[^|;&]*/(grant|deny|remove|reset|setowner)`)
	// redirectOut writes a file: ">" or ">>" that isn't to a null device
	// or another stream.
	redirectOut = regexp.MustCompile(`(?i)\d?>>?\s*([^&\s]+)`)
)

// Modifies reports whether a command looks like it changes files. It's a
// guess, made to err on the side of asking.
func Modifies(command string) bool {
	if modifyingCommand.MatchString(command) {
		return true
	}
	for _, m := range redirectOut.FindAllStringSubmatch(command, -1) {
		switch strings.ToLower(strings.Trim(m[1], `"'`)) {
		case "/dev/null", "nul", "$null", "/dev/stdout", "/dev/stderr":
		default:
			return true
		}
	}
	return false
}
