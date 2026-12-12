package tools

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// commandPATH is the PATH a shell command runs with. A desktop app often
// starts with only the system folders, so this adds the tool folders from
// settings, their bin subfolders, and the places version managers and
// compilers install to. Without it a GUI-launched GoCode cannot find go,
// gofmt, node, python or the user's package bins, and models spend their
// first turns hunting for toolchains.
func commandPATH(env Env) string {
	seen := map[string]bool{}
	var dirs []string
	add := func(dir string) {
		dir = filepath.Clean(strings.TrimSpace(strings.Trim(dir, `"`)))
		if dir == "" || !filepath.IsAbs(dir) {
			return
		}
		key := foldCase(dir)
		if seen[key] {
			return
		}
		seen[key] = true
		dirs = append(dirs, dir)
	}
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		add(dir)
	}
	for _, dir := range append(ExpandPaths(DefaultToolPaths()), env.Tools...) {
		add(dir)
		add(filepath.Join(dir, "bin"))
		add(filepath.Join(dir, "go", "bin"))
	}
	for _, dir := range extraCommandPaths() {
		add(dir)
	}
	return strings.Join(dirs, string(os.PathListSeparator))
}

// commandEnv returns the process environment with PATH replaced by the
// extended one, so a command sees the same folders in every run.
func commandEnv(env Env) []string {
	path := commandPATH(env)
	environment := make([]string, 0, len(os.Environ())+1)
	for _, item := range os.Environ() {
		name, _, _ := strings.Cut(item, "=")
		if strings.EqualFold(name, "PATH") {
			continue
		}
		environment = append(environment, item)
	}
	return append(environment, "PATH="+path)
}

// extraCommandPaths are install locations a login shell usually adds but a
// desktop-launched app does not inherit.
func extraCommandPaths() []string {
	home, _ := os.UserHomeDir()
	join := func(parts ...string) string { return filepath.Join(parts...) }
	homePath := func(parts ...string) string {
		if home == "" {
			return ""
		}
		return join(append([]string{home}, parts...)...)
	}
	switch runtime.GOOS {
	case "windows":
		return []string{
			join(os.Getenv("APPDATA"), "npm"),
			join(os.Getenv("LOCALAPPDATA"), "Programs"),
			join(os.Getenv("LOCALAPPDATA"), "Microsoft", "WinGet", "Links"),
			homePath("scoop", "shims"),
		}
	case "darwin":
		return []string{
			"/usr/local/go/bin",
			"/usr/local/bin",
			"/opt/homebrew/bin",
			"/opt/homebrew/sbin",
			"/opt/homebrew/opt/go/bin",
			homePath("go", "bin"),
			homePath(".local", "bin"),
			homePath(".local", "sdk", "go", "bin"),
			homePath(".cargo", "bin"),
			homePath(".bun", "bin"),
			homePath(".deno", "bin"),
			homePath(".npm-global", "bin"),
			homePath(".volta", "bin"),
			homePath(".pyenv", "shims"),
			homePath(".nvm", "current", "bin"),
			homePath(".local", "share", "pnpm"),
		}
	}
	return []string{
		"/usr/local/go/bin",
		"/usr/local/bin",
		homePath("go", "bin"),
		homePath(".local", "bin"),
		homePath(".local", "sdk", "go", "bin"),
		homePath(".cargo", "bin"),
		homePath(".bun", "bin"),
		homePath(".deno", "bin"),
		homePath(".npm-global", "bin"),
		homePath(".volta", "bin"),
		homePath(".pyenv", "shims"),
		homePath(".nvm", "current", "bin"),
		homePath(".local", "share", "pnpm"),
	}
}

// CommandEnv returns the environment a shell command runs with.
func CommandEnv(env Env) []string { return commandEnv(env) }

// CommandPATH returns the PATH a shell command runs with.
func CommandPATH(env Env) string { return commandPATH(env) }

// CommandWaitDelay is how long a finished command waits for its output
// pipes before the tool stops waiting.
const CommandWaitDelay = 2 * time.Second
