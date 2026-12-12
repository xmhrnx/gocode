package shelltools

import (
	"encoding/json"
	"os"
	"regexp"
	"runtime"
	"strings"

	"gocode/internal/tools"
)

// Paths implements Pather. A command can reach any file, so this is a best
// effort: it finds the absolute, home-relative and parent-relative paths
// the command names, which is what a command that leaves the project
// folder almost always does.
func (Bash) Paths(env tools.Env, raw json.RawMessage) []string {
	var args bashArgs
	tools.SummaryArgs(raw, &args)
	paths := []string(nil)
	if args.WorkDir != "" {
		if abs, err := tools.ExpandPath(env, args.WorkDir); err == nil {
			paths = append(paths, abs)
			env.WorkDir = abs
		}
	}
	return append(paths, commandPaths(env, args.Command)...)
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
func commandPaths(env tools.Env, command string) []string {
	if home, err := os.UserHomeDir(); err == nil {
		command = homeVariable.ReplaceAllLiteralString(command, home)
	}
	command = expandVariables(command)
	seen := map[string]bool{}
	var paths []string
	add := func(abs string) {
		if !seen[abs] {
			seen[abs] = true
			paths = append(paths, abs)
		}
	}
	for _, token := range commandWords(command) {
		if harmlessPaths[token] || strings.HasPrefix(token, "/dev/fd/") {
			continue
		}
		if !namesPath(token) {
			// A relative path stays in the project unless a link in it
			// leads out ("h/.bashrc" with h a link to the home folder).
			if strings.ContainsAny(token, `/\`) && env.WorkDir != "" {
				if abs, err := tools.ExpandPath(env, token); err == nil && !tools.InProject(env, abs) {
					add(abs)
				}
			}
			continue
		}
		if abs, err := tools.ExpandPath(env, token); err == nil {
			add(abs)
		}
	}
	// Paths with spaces ("C:\Program Files") don't survive splitting into
	// words, so protected paths are also looked for in the text itself.
	for _, protected := range env.Protected {
		for _, named := range mentions(command, protected) {
			abs, err := tools.ExpandPath(env, named)
			switch {
			case err != nil:
				add(protected)
			case !tools.AllowedPath(env, abs):
				add(abs)
			}
		}
	}
	return paths
}

// variable is an environment variable in a command: %NAME%, $env:NAME,
// ${NAME} or $NAME.
var variable = regexp.MustCompile(`%(\w+)%|(?i:\$env:)(\w+)|\$\{(\w+)\}|\$(\w+)`)

// expandVariables replaces the environment variables that are set with
// their values, so "%ProgramFiles%\Go" is seen as the path it names. PATH
// is left alone: expanding it would turn every entry into a path the
// command merely mentions, which is not a path it reads or writes.
func expandVariables(command string) string {
	return variable.ReplaceAllStringFunc(command, func(match string) string {
		m := variable.FindStringSubmatch(match)
		for _, name := range m[1:] {
			if name == "" {
				continue
			}
			if strings.EqualFold(name, "PATH") {
				return match
			}
			if value, ok := os.LookupEnv(name); ok && value != "" {
				return value
			}
		}
		return match
	})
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

// mentions returns the paths in command that start with path as a whole
// word, each running on to the end of its word ("C:\Program Files\x").
func mentions(command, path string) []string {
	folded, path := tools.FoldCase(command), tools.FoldCase(path)
	var found []string
	for start := 0; ; {
		i := strings.Index(folded[start:], path)
		if i < 0 {
			return found
		}
		i += start
		end := i + len(path)
		// "\\?\" before a drive path is another way to name it.
		before := i == 0 || strings.ContainsRune(shellBoundary+`?\`, rune(folded[i-1]))
		after := end == len(folded) || strings.ContainsRune(shellBoundary+`/\`, rune(folded[end]))
		if before && after {
			for end < len(command) && !strings.ContainsRune(pathEnd, rune(command[end])) {
				end++
			}
			found = append(found, command[i:end])
		}
		start = i + 1
	}
}

// pathEnd ends a path found in a command; unlike shellBoundary it leaves
// spaces in, which paths such as "Program Files" hold.
const pathEnd = "\t\r\n;|&()<>`\"'=,"
