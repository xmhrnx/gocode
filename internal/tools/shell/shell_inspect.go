package shelltools

import (
	"context"
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"strings"

	"gocode/internal/llm"

	"gocode/internal/tools"
	filetools "gocode/internal/tools/files"
)

// BashInspection translates a small set of common discovery commands into
// native reads. The original string is never given to a shell on this path.
// A mixed batch is translated only if every command has a native handler.
func BashInspection(tool tools.Tool, raw json.RawMessage) tools.Tool {
	if _, ok := tool.(Bash); !ok {
		return tool
	}
	var args bashArgs
	if tools.DecodeArgs(raw, &args) != nil || len(args.Command) > 16<<10 {
		return tool
	}
	if calls := inspectionBatch(args.Command); len(calls) != 0 {
		return shellInspection{args: args, calls: calls}
	}
	return tool
}

type shellInspection struct {
	args  bashArgs
	calls []inspection
}

type inspection struct {
	when  string // empty, &&, or ||
	kind  string
	args  []string
	quiet bool
}

func (shellInspection) Spec() llm.ToolSpec             { return (Bash{}).Spec() }
func (shellInspection) Access() tools.Access           { return tools.AccessRead }
func (shellInspection) Summary(json.RawMessage) string { return "Inspect files or installed tools" }

var inspectionSeparators = regexp.MustCompile(`&&|\|\||[;\n]`)
var discardProbeErrors = regexp.MustCompile(`(?i)\s+2\s*>\s*(?:/dev/null|nul|\$null)\s*$`)

func inspectionBatch(command string) []inspection {
	command = strings.TrimSpace(command)
	var calls []inspection
	start, next := 0, ""
	parse := func(segment string) bool {
		step, ok := parseInspection(strings.TrimSpace(segment))
		if !ok || len(calls) == tools.MaxToolNames {
			return false
		}
		step.when = next
		calls = append(calls, step)
		return true
	}
	for _, at := range inspectionSeparators.FindAllStringIndex(command, tools.MaxToolNames+1) {
		if !parse(command[start:at[0]]) {
			return nil
		}
		next, start = command[at[0]:at[1]], at[1]
	}
	if !parse(command[start:]) {
		return nil
	}
	return calls
}

func parseInspection(segment string) (inspection, bool) {
	var step inspection
	if loc := discardProbeErrors.FindStringIndex(segment); loc != nil {
		step.quiet, segment = true, segment[:loc[0]]
	}
	if strings.HasPrefix(strings.ToLower(segment), "get-command ") {
		if prefix, suffix, ok := strings.Cut(segment, "|"); ok && strings.EqualFold(strings.Join(strings.Fields(suffix), " "), "Select-Object -ExpandProperty Source") {
			segment = prefix
		}
	}
	// This grammar only accepts literal arguments. Shell substitutions,
	// arbitrary pipelines and file redirections never become native probes.
	words := inspectionWords(segment)
	if len(words) == 0 {
		return step, false
	}
	name, args := tools.ExecutableName(words[0]), words[1:]
	switch name {
	case "command", "type":
		if len(args) < 2 || (name == "command" && args[0] != "-v") || (name == "type" && args[0] != "-P" && args[0] != "-p") {
			return step, false
		}
		name, args = "which", args[1:]
	case "get-command":
		if len(args) >= 2 && strings.EqualFold(args[0], "-Name") {
			args = args[1:]
		}
		if len(args) >= 3 && (strings.EqualFold(args[len(args)-2], "-ErrorAction") || strings.EqualFold(args[len(args)-2], "-EA")) && strings.EqualFold(args[len(args)-1], "SilentlyContinue") {
			args = args[:len(args)-2]
		}
		args = strings.FieldsFunc(strings.Join(args, " "), func(r rune) bool { return r == ' ' || r == ',' })
		name = "which"
	}
	switch name {
	case "which", "where":
		if len(args) == 0 || len(args) > tools.MaxToolNames || slices.ContainsFunc(args, func(s string) bool { return !tools.ValidCLIName(s) }) {
			return step, false
		}
		step.kind, step.args = "lookup", args
	case "go":
		if len(args) == 1 && (args[0] == "version" || args[0] == "--version") {
			step.kind = "go-version"
		} else if len(args) > 0 && args[0] == "env" {
			step.kind, step.args = "go-env", args[1:]
			if len(step.args) != 0 && step.args[0] == "-json" {
				step.kind, step.args = "go-env-json", step.args[1:]
			}
			if slices.ContainsFunc(step.args, func(s string) bool { return !slices.Contains(goEnvKeys, s) }) {
				return step, false
			}
			if len(step.args) == 0 {
				step.args = goEnvKeys
			}
		} else {
			return step, false
		}
	case "pwd", "get-location", "true":
		if len(args) != 0 {
			return step, false
		}
		step.kind = name
	case "echo":
		if len(args) == 1 && slices.Contains([]string{"$PATH", "${PATH}", "$env:PATH", "%PATH%"}, args[0]) {
			step.kind = "path"
		} else if !slices.ContainsFunc(args, func(s string) bool { return strings.ContainsAny(s, "$%*?[]{}\\") }) {
			step.kind, step.args = "echo", args
		} else {
			return step, false
		}
	case "find":
		if len(args) != 3 || invalidProbePath(args[0]) || args[1] != "-name" || !validSearchName(args[2]) {
			return step, false
		}
		step.kind, step.args = "find", []string{args[0], args[2]}
	case "ls", "dir", "get-childitem", "test-path":
		if len(args) >= 3 && strings.EqualFold(args[len(args)-2], "-ErrorAction") && strings.EqualFold(args[len(args)-1], "SilentlyContinue") {
			step.quiet, args = true, args[:len(args)-2]
		}
		if name == "get-childitem" {
			if path, pattern, ok := powershellSearch(args); ok {
				step.kind, step.args = "find", []string{path, pattern}
				return step, true
			}
		}
		for len(args) > 0 && slices.Contains([]string{"-l", "-a", "-la", "-al", "-lh", "-lah", "-d", "-ld", "-name", "-force", "-path", "-literalpath"}, strings.ToLower(args[0])) {
			if name != "test-path" && (args[0] == "-d" || args[0] == "-ld") {
				name = "stat"
			}
			args = args[1:]
		}
		if len(args) == 0 && name != "test-path" {
			args = []string{"."}
		}
		if len(args) == 0 || slices.ContainsFunc(args, invalidProbePath) {
			return step, false
		}
		step.kind, step.args = name, args
	default:
		if !tools.ValidCLIName(words[0]) || len(args) != 1 || !versionFlag(name, args[0]) {
			return step, false
		}
		step.kind, step.args = "version-lookup", words[:1]
	}
	return step, true
}

var goEnvKeys = []string{"GOROOT", "GOPATH", "GOBIN", "GOOS", "GOARCH", "GOVERSION", "GOEXE"}

func versionFlag(name, flag string) bool {
	return flag == "--version" || (flag == "-V" && strings.HasPrefix(name, "python")) ||
		(flag == "-v" && slices.Contains([]string{"node", "npm", "pnpm", "yarn", "bun"}, name))
}

func invalidProbePath(s string) bool {
	return s == "" || strings.HasPrefix(s, "-") || strings.ContainsAny(s, "$%*?[]{}<>|&;")
}

var searchName = regexp.MustCompile(`^[a-zA-Z0-9_.*?+-]{1,80}$`)

func validSearchName(s string) bool { return searchName.MatchString(s) }

func powershellSearch(args []string) (path, pattern string, ok bool) {
	recurse := false
	for i := 0; i < len(args); i++ {
		switch strings.ToLower(args[i]) {
		case "-recurse":
			recurse = true
		case "-file", "-name":
		case "-path", "-literalpath":
			i++
			if i >= len(args) || path != "" || invalidProbePath(args[i]) {
				return "", "", false
			}
			path = args[i]
		case "-filter":
			i++
			if i >= len(args) || pattern != "" || !validSearchName(args[i]) {
				return "", "", false
			}
			pattern = args[i]
		default:
			if path != "" || invalidProbePath(args[i]) {
				return "", "", false
			}
			path = args[i]
		}
	}
	return path, pattern, recurse && path != "" && pattern != ""
}

func inspectionWords(s string) []string {
	var words []string
	for s = strings.TrimSpace(s); s != ""; s = strings.TrimSpace(s) {
		var word string
		if s[0] == '\'' || s[0] == '"' {
			end := strings.IndexByte(s[1:], s[0]) + 1
			if end == 0 || (end+1 < len(s) && !strings.ContainsRune(" \t", rune(s[end+1]))) {
				return nil
			}
			word, s = s[1:end], s[end+1:]
		} else if end := strings.IndexAny(s, " \t"); end >= 0 {
			word, s = s[:end], s[end:]
		} else {
			word, s = s, ""
		}
		if strings.ContainsAny(word, "\r\n`\"'()<>|&;") {
			return nil
		}
		words = append(words, word)
	}
	return words
}

func (t shellInspection) Paths(env tools.Env, _ json.RawMessage) []string {
	var paths []string
	if t.args.WorkDir != "" {
		if path, err := tools.ExpandPath(env, t.args.WorkDir); err == nil {
			paths = append(paths, path)
			env.WorkDir = path
		}
	}
	for _, step := range t.calls {
		pathsToCheck := step.args
		switch step.kind {
		case "find":
			pathsToCheck = pathsToCheck[:1]
		case "ls", "dir", "get-childitem", "test-path", "stat":
		default:
			continue
		}
		for _, arg := range pathsToCheck {
			if path, err := tools.ExpandPath(env, arg); err == nil {
				paths = append(paths, path)
			}
		}
	}
	return paths
}

func (t shellInspection) Run(ctx context.Context, env tools.Env, _ json.RawMessage) tools.Result {
	work := t.args.WorkDir
	if work == "" {
		work = "."
	}
	// A native read can inspect another directory. The actual shell runner
	// still requires an in-project workdir for every command it launches.
	dir, err := tools.ResolveReadPath(env, work)
	if err != nil {
		return tools.Errorf("%v", err)
	}
	info, err := os.Stat(dir)
	if err != nil {
		return tools.Errorf("inspection workdir: %v", err)
	}
	if !info.IsDir() {
		return tools.Errorf("inspection workdir is not a directory")
	}
	env.WorkDir = dir
	var last tools.Result
	var output []string
	for _, step := range t.calls {
		if err := ctx.Err(); err != nil {
			return tools.Errorf("%v", err)
		}
		if (step.when == "&&" && last.IsError) || (step.when == "||" && !last.IsError) {
			continue
		}
		switch step.kind {
		case "lookup", "version-lookup", "go-version", "go-env", "go-env-json":
			last = step.lookup(env)
		case "ls", "dir", "get-childitem", "test-path", "stat":
			last = step.list(ctx, env)
		case "find":
			last = filetools.RunGlob(ctx, env, step.args[0], "**/"+step.args[1])
		case "pwd", "get-location":
			last = tools.Result{Output: dir}
		case "path":
			last = tools.Result{Output: os.Getenv("PATH")}
		case "echo":
			last = tools.Result{Output: strings.Join(step.args, " ")}
		default: // true
			last = tools.Result{}
		}
		if last.Output != "" && (!last.IsError || !step.quiet) {
			output = append(output, last.Output)
		}
	}
	last.Output = tools.TruncateHead(strings.Join(output, "\n"), tools.OutputLimit(env))
	if last.Output == "" {
		last.Output = "(no output)"
	}
	return last
}

func (step inspection) lookup(env tools.Env) tools.Result {
	if strings.HasPrefix(step.kind, "go-") {
		return tools.InspectGo(env, step.kind, step.args)
	}
	var lines []string
	var missing bool
	for _, name := range step.args {
		path, onPath, ok := tools.FindCLIInfo(env, name)
		if !ok {
			missing = true
			lines = append(lines, name+": not found on PATH or in known toolchain locations")
			continue
		}
		line := path
		if !onPath {
			line += " (not on PATH)"
		}
		if step.kind == "version-lookup" {
			line += " (installed; this discovery check did not execute it to get a version)"
		}
		lines = append(lines, line)
	}
	return tools.Result{Output: strings.Join(lines, "\n"), IsError: missing}
}

func (step inspection) list(ctx context.Context, env tools.Env) tools.Result {
	var lines []string
	var last tools.Result
	for _, arg := range step.args {
		path, err := tools.ResolveReadPath(env, arg)
		if err != nil {
			return tools.Errorf("%v", err)
		}
		info, err := os.Stat(path)
		if step.kind == "test-path" {
			if err == nil {
				lines = append(lines, "True")
			} else if os.IsNotExist(err) {
				lines = append(lines, "False")
			} else {
				return tools.Errorf("%v", err)
			}
			continue
		}
		if err != nil {
			return tools.Errorf("%v", err)
		}
		if !info.IsDir() || step.kind == "stat" {
			lines = append(lines, path)
			continue
		}
		last = filetools.RunListDir(ctx, env, path, 1)
		if last.IsError {
			return last
		}
		lines = append(lines, last.Output)
	}
	last.Output = strings.Join(lines, "\n")
	return last
}
