package filetools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"gocode/internal/llm"

	"gocode/internal/tools"
)

// ListDir shows a directory tree.
type ListDir struct{}

type listDirArgs struct {
	Path  string `json:"path"`
	Depth int    `json:"depth"`
}

const (
	defaultListDepth = 2
	maxListDepth     = 5
	maxListEntries   = 500
)

// Spec describes list_dir to the model.
func (ListDir) Spec() llm.ToolSpec {
	return llm.ToolSpec{
		Name: "list_dir",
		Description: "List a directory as an indented tree. Directories end with \"/\" and come before files; entries are sorted by name. " +
			"Skips .git, node_modules, virtualenvs, caches and paths ignored by the root .gitignore. Stops after 500 entries. " +
			"Use glob to find files by name pattern.",
		Parameters: json.RawMessage(`{
  "type": "object",
  "properties": {
    "path": {"type": "string", "description": "Directory path, absolute or relative to the project root. Defaults to the project root."},
    "depth": {"type": "integer", "minimum": 1, "maximum": 5, "description": "How many levels deep to list; 1 lists only direct children. Defaults to 2."}
  },
  "additionalProperties": false
}`),
	}
}

// tools.Access reports that list_dir only reads.
func (ListDir) Access() tools.Access { return tools.AccessRead }

// Summary names the directory being listed.
func (ListDir) Summary(raw json.RawMessage) string {
	var args listDirArgs
	tools.SummaryArgs(raw, &args)
	if args.Path == "" {
		args.Path = "."
	}
	return "List " + args.Path
}

// Run lists the tree.
func (ListDir) Run(ctx context.Context, env tools.Env, raw json.RawMessage) tools.Result {
	var args listDirArgs
	if err := tools.DecodeArgs(raw, &args); err != nil {
		return tools.Errorf("%v", err)
	}
	if args.Path == "" {
		args.Path = "."
	}
	depth := args.Depth
	if depth <= 0 {
		depth = defaultListDepth
	}
	depth = min(depth, maxListDepth)
	abs, err := tools.ResolveReadPath(env, args.Path)
	if err != nil {
		return tools.Errorf("%v", err)
	}
	info, err := os.Stat(abs)
	if err != nil {
		return tools.Errorf("cannot list %s: %v", args.Path, err)
	}
	if !info.IsDir() {
		return tools.Errorf("%s is a file, not a directory; use read_file to read it", args.Path)
	}
	tree := &treeLister{ctx: ctx, rules: loadIgnoreRules(env), maxDepth: depth}
	tree.rules.walking(abs)
	tree.lines = append(tree.lines, strings.TrimSuffix(tools.DisplayPath(env, abs), "/")+"/")
	tree.list(abs, 1)
	if err := ctx.Err(); err != nil {
		return tools.Errorf("listing cancelled: %v", err)
	}
	if tree.capped {
		tree.lines = append(tree.lines, fmt.Sprintf("[listing stopped at %d entries; list a subdirectory or lower depth]", maxListEntries))
	}
	return tools.Result{Output: tools.TruncateHead(strings.Join(tree.lines, "\n"), tools.OutputLimit(env)), ReadPath: abs}
}
