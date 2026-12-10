package tools

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"gocode/internal/llm"
)

// FindTools locates CLI programs without running any of them.
type FindTools struct{}

const maxToolNames = 24

var cliName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.+-]{0,79}$`)

func (FindTools) Spec() llm.ToolSpec {
	return llm.ToolSpec{Name: "find_tools",
		Description: "Find installed CLI programs (Go, Node, npm, Git, Python, etc.) by name. Checks PATH and common toolchain locations with no shell or executable launch. Ask for several names in one call. Includes Go's installed version when its distribution records it.",
		Parameters:  json.RawMessage(`{"type":"object","properties":{"names":{"type":"array","items":{"type":"string"},"minItems":1,"maxItems":24,"description":"Executable names, such as go, node, npm, git, python or python3."}},"required":["names"],"additionalProperties":false}`)}
}

func (FindTools) Access() Access                 { return AccessRead }
func (FindTools) Summary(json.RawMessage) string { return "Find installed CLI tools" }

func (FindTools) Run(ctx context.Context, env Env, raw json.RawMessage) Result {
	var args struct {
		Names []string `json:"names"`
	}
	if err := decodeArgs(raw, &args); err != nil {
		return Errorf("%v", err)
	}
	if len(args.Names) == 0 || len(args.Names) > maxToolNames {
		return Errorf("provide between 1 and %d executable names", maxToolNames)
	}
	for _, name := range args.Names {
		if !cliName.MatchString(name) {
			return Errorf("%q is not an executable name; pass a name such as go or node, not a path or command", name)
		}
	}
	search := toolSearch(env)
	var lines []string
	for _, name := range args.Names {
		if err := ctx.Err(); err != nil {
			return Errorf("%v", err)
		}
		match, ok := search.find(name)
		if !ok {
			lines = append(lines, name+": not found on PATH or in known toolchain locations")
			continue
		}
		line := name + ": " + match.path
		if !match.onPath {
			line += " (not on PATH)"
		}
		if executableName(name) == "go" {
			if version := goVersion(env, match.path); version != "" {
				line += " · " + version
			}
		}
		lines = append(lines, line)
	}
	return Result{Output: truncateHead(strings.Join(lines, "\n"), outputLimit(env))}
}

type cliSearch struct {
	env     Env
	dirs    []string
	pathLen int
}

func toolSearch(env Env) cliSearch {
	s := cliSearch{env: env}
	seen := map[string]bool{}
	add := func(dir string) {
		dir = filepath.Clean(strings.Trim(dir, `"`))
		if filepath.IsAbs(dir) && !seen[foldCase(dir)] {
			seen[foldCase(dir)] = true
			s.dirs = append(s.dirs, dir)
		}
	}
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		add(dir)
	}
	s.pathLen = len(s.dirs)
	if root := os.Getenv("GOROOT"); filepath.IsAbs(root) {
		add(filepath.Join(root, "bin"))
	}
	for _, dir := range append(ExpandPaths(DefaultToolPaths()), env.Tools...) {
		add(dir)
		add(filepath.Join(dir, "bin"))
		add(filepath.Join(dir, "go", "bin"))
	}
	return s
}

type cliMatch struct {
	path   string
	onPath bool
}

func (s cliSearch) find(name string) (cliMatch, bool) {
	variants := []string{name}
	if runtime.GOOS == "windows" && filepath.Ext(name) == "" {
		variants = []string{name + ".exe", name + ".cmd", name + ".bat", name + ".com", name}
	}
	for i, dir := range s.dirs {
		for _, base := range variants {
			path := filepath.Join(dir, base)
			info, err := os.Stat(path)
			if err == nil && info.Mode().IsRegular() && (runtime.GOOS == "windows" || info.Mode().Perm()&0111 != 0) && ProtectedForReading(s.env, path) == "" {
				return cliMatch{path: path, onPath: i < s.pathLen}, true
			}
		}
	}
	return cliMatch{}, false
}

func executableName(name string) string {
	return strings.TrimSuffix(strings.ToLower(name), ".exe")
}

func goRoot(binary string) string {
	if real, err := filepath.EvalSymlinks(binary); err == nil {
		binary = real
	}
	return filepath.Dir(filepath.Dir(binary))
}

func goVersion(env Env, binary string) string {
	path := filepath.Join(goRoot(binary), "VERSION")
	if ProtectedForReading(env, path) != "" {
		return ""
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 4096 || info.Size() == 0 {
		return ""
	}
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 256), 4096)
	if scanner.Scan() && strings.HasPrefix(scanner.Text(), "go") && cliName.MatchString(scanner.Text()) {
		return scanner.Text()
	}
	return ""
}

func inspectGo(env Env, search cliSearch, action string, keys []string) Result {
	match, ok := search.find("go")
	if !ok {
		return Errorf("Go was not found on PATH or in known toolchain locations")
	}
	installed := goVersion(env, match.path)
	if action == "go-version" {
		if installed == "" {
			return Result{Output: "Go found at " + match.path + " (version not recorded by this installation)"}
		}
		return Result{Output: "go version " + installed + " " + runtime.GOOS + "/" + runtime.GOARCH}
	}
	values := make(map[string]string, len(keys))
	for _, key := range keys {
		value := os.Getenv(key)
		if value == "" {
			switch key {
			case "GOROOT":
				value = goRoot(match.path)
			case "GOPATH":
				if home, err := os.UserHomeDir(); err == nil {
					value = filepath.Join(home, "go")
				}
			case "GOOS":
				value = runtime.GOOS
			case "GOARCH":
				value = runtime.GOARCH
			case "GOVERSION":
				value = installed
			case "GOEXE":
				if runtime.GOOS == "windows" {
					value = ".exe"
				}
			}
		}
		values[key] = value
	}
	if action == "go-env-json" {
		data, _ := json.MarshalIndent(values, "", "  ")
		return Result{Output: string(data)}
	}
	if len(keys) == 1 {
		return Result{Output: values[keys[0]]}
	}
	var lines []string
	for _, key := range keys {
		lines = append(lines, fmt.Sprintf("%s=%s", key, values[key]))
	}
	return Result{Output: strings.Join(lines, "\n")}
}
