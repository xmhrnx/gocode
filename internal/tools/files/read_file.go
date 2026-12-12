package filetools

import (
	"context"
	"encoding/json"
	"math"
	"os"

	"gocode/internal/llm"

	"gocode/internal/tools"
)

// ReadFile reads a text file with line numbers.
type ReadFile struct{}

type readFileArgs struct {
	Path   string `json:"path"`
	Offset int    `json:"offset"`
	Limit  int    `json:"limit"`
}

const (
	defaultReadLimit = 2000
	maxReadLineBytes = 2000
)

// Spec describes read_file to the model.
func (ReadFile) Spec() llm.ToolSpec {
	return llm.ToolSpec{
		Name: "read_file",
		Description: "Read a text file. Returns lines prefixed with their line number (right-aligned) and a tab, like `cat -n`; " +
			"the prefix is not part of the file. Reads up to 2000 lines from `offset`; page through longer files with `offset` and `limit`. " +
			"Lines over 2000 characters are truncated. Binary files and directories are refused (use list_dir for directories). " +
			"Read a file before editing it.",
		Parameters: json.RawMessage(`{
  "type": "object",
  "properties": {
    "path": {"type": "string", "description": "File path, absolute or relative to the project root."},
    "offset": {"type": "integer", "minimum": 1, "description": "1-based line number to start reading at. Defaults to 1."},
    "limit": {"type": "integer", "minimum": 1, "description": "Maximum number of lines to return. Defaults to 2000."}
  },
  "required": ["path"],
  "additionalProperties": false
}`),
	}
}

// tools.Access reports that read_file only reads.
func (ReadFile) Access() tools.Access { return tools.AccessRead }

// Summary names the file being read.
func (ReadFile) Summary(raw json.RawMessage) string {
	var args readFileArgs
	tools.SummaryArgs(raw, &args)
	return "Read " + args.Path
}

// Run reads the requested lines.
func (ReadFile) Run(ctx context.Context, env tools.Env, raw json.RawMessage) tools.Result {
	var args readFileArgs
	if err := tools.DecodeArgs(raw, &args); err != nil {
		return tools.Errorf("%v", err)
	}
	if args.Offset < 0 || args.Limit < 0 {
		return tools.Errorf("offset and limit must be positive")
	}
	abs, err := tools.ResolveReadPath(env, args.Path)
	if err != nil {
		return tools.Errorf("%v", err)
	}
	if msg := checkReadable(abs); msg != "" {
		return tools.Errorf("%s", msg)
	}
	f, err := os.Open(abs)
	if err != nil {
		return tools.Errorf("cannot open %s: %v", args.Path, err)
	}
	defer f.Close()
	offset, limit := max(args.Offset, 1), args.Limit
	if limit == 0 {
		limit = defaultReadLimit
	}
	if offset > math.MaxInt32 || limit > math.MaxInt32 {
		return tools.Errorf("offset and limit must be below %d", math.MaxInt32)
	}
	out, err := numberedLines(ctx, f, offset, limit, readBudget(env))
	if err != nil {
		return tools.Errorf("reading %s: %v", args.Path, err)
	}
	markRead(env, abs)
	return tools.Result{Output: out, ReadPath: abs}
}
