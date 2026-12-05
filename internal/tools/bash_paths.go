package tools

import (
	"encoding/json"
	"os"
	"regexp"
	"runtime"
	"strings"
)

// Paths implements Pather. A command can reach any file, so this is a best
// effort: it finds the absolute, home-relative and parent-relative paths
// the command names, which is what a command that leaves the project
// folder almost always does.
func (Bash) Paths(env Env, raw json.RawMessage) []string {
	var args bashArgs
	summaryArgs(raw, &args)
	return commandPaths(env, args.Command)
}

// harmlessPaths are outside every project but touch nothing of the user's.
var harmlessPaths = map[string]bool{
	"/dev/null": true, "/dev/stdin": true, "/dev/stdout": true, "/dev/stderr": true,
	"/dev/tty": true, "/dev/zero": true, "/dev/random": true, "/dev/urandom": true,
}

var (
	homeVariable  = regexp.MustCompile(`\$\{HOME\}|\$HOME\b|(?i)%USERPROFILE%|\$env:USERPROFILE\b`)
	windowsDrive  = regexp.MustCompile(`^[A-Za-z]:[\\/]`)
	shellBoundary = " \t\r\n;|&()<>`\"'=,"
)

// commandPaths returns the absolute paths a shell command names.
func commandPaths(env Env, command string) []string {
	if home, err := os.UserHomeDir(); err == nil {
		command = homeVariable.ReplaceAllLiteralString(command, home)
	}
	seen := map[string]bool{}
	var paths []string
	add := func(abs string) {
		if !seen[abs] {
			seen[abs] = true
			paths = append(paths, abs)
		}
	}
	for _, token := range commandWords(command) {
		if !namesPath(token) || harmlessPaths[token] || strings.HasPrefix(token, "/dev/fd/") {
			continue
		}
		if abs, err := expandPath(env, token); err == nil {
			add(abs)
		}
	}
	// Paths with spaces ("C:\Program Files") don't survive splitting into
	// words, so protected paths are also looked for in the text itself.
	for _, protected := range env.Protected {
		if mentions(command, protected) {
			add(protected)
		}
	}
	return paths
}

// commandWords splits a command into the words that may be paths.
func commandWords(command string) []string {
	var words []string
	for _, word := range strings.FieldsFunc(command, func(r rune) bool { return strings.ContainsRune(shellBoundary, r) }) {
		if runtime.GOOS != "windows" && !strings.Contains(word, "://") {
			words = append(words, strings.Split(word, ":")...) // PATH=/a:/b
			continue
		}
		words = append(words, word)
	}
	return words
}

// namesPath reports whether a word of a command looks like a path that
// may lead out of the project folder.
func namesPath(token string) bool {
	switch {
	case strings.HasPrefix(token, "/"), strings.HasPrefix(token, "~"), windowsDrive.MatchString(token),
		strings.HasPrefix(token, `\\`):
		return true
	}
	for _, part := range strings.FieldsFunc(token, func(r rune) bool { return r == '/' || r == '\\' }) {
		if part == ".." {
			return true
		}
	}
	return false
}

// mentions reports whether command names path as a whole word.
func mentions(command, path string) bool {
	command, path = foldCase(command), foldCase(path)
	for start := 0; ; {
		i := strings.Index(command[start:], path)
		if i < 0 {
			return false
		}
		i += start
		end := i + len(path)
		before := i == 0 || strings.ContainsRune(shellBoundary, rune(command[i-1]))
		after := end == len(command) || strings.ContainsRune(shellBoundary+`/\`, rune(command[end]))
		if before && after {
			return true
		}
		start = i + 1
	}
}
