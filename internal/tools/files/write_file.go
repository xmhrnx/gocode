package filetools

import (
	"context"
	"encoding/json"
	"fmt"

	"gocode/internal/llm"

	"gocode/internal/tools"
)

// WriteFile creates or overwrites a file.
type WriteFile struct{}

type writeFileArgs struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

// Spec describes write_file to the model.
func (WriteFile) Spec() llm.ToolSpec {
	return llm.ToolSpec{
		Name: "write_file",
		Description: "Write a file, replacing its whole content, or create it (and any missing parent directories). " +
			"Prefer edit_file for changing part of an existing file; read an existing file before overwriting it. " +
			"An existing file keeps its permissions.",
		Parameters: json.RawMessage(`{
  "type": "object",
  "properties": {
    "path": {"type": "string", "description": "File path, absolute or relative to the project root."},
    "content": {"type": "string", "description": "The complete new content of the file."}
  },
  "required": ["path", "content"],
  "additionalProperties": false
}`),
	}
}

// tools.Access reports that write_file changes files.
func (WriteFile) Access() tools.Access { return tools.AccessWrite }

// Summary names the file being written.
func (WriteFile) Summary(raw json.RawMessage) string {
	var args writeFileArgs
	tools.SummaryArgs(raw, &args)
	return "Write " + args.Path
}

// Preview shows the change as a unified diff.
func (WriteFile) Preview(env tools.Env, raw json.RawMessage) (string, error) {
	abs, args, before, err := prepareWrite(env, raw)
	if err != nil {
		return "", err
	}
	return fileDiff(env, abs, before, args.Content), nil
}

// Run writes the file.
func (WriteFile) Run(ctx context.Context, env tools.Env, raw json.RawMessage) tools.Result {
	abs, args, before, err := prepareWrite(env, raw)
	if err != nil {
		return tools.Errorf("%v", err)
	}
	if err := requireRead(env, abs, before.exists); err != nil {
		return tools.Errorf("%v", err)
	}
	if err := requireUnchanged(env, abs); err != nil {
		return tools.Errorf("%v", err)
	}
	if err := writeText(ctx, env, abs, args.Content, before); err != nil {
		return tools.Errorf("cannot write %s: %v", args.Path, err)
	}
	markRead(env, abs)
	verb := "Created"
	if before.exists {
		verb = "Overwrote"
	}
	output := fmt.Sprintf("%s %s (%d bytes)", verb, tools.DisplayPath(env, abs), len(args.Content))
	if env.Diagnose != nil {
		if report := env.Diagnose(abs); report != "" {
			output += "\n\n" + report
		}
	}
	return tools.Result{
		Output:  output,
		Display: fileDiff(env, abs, before, args.Content),
	}
}

// prepareWrite decodes the arguments and loads the file being replaced.
func prepareWrite(env tools.Env, raw json.RawMessage) (string, writeFileArgs, existingFile, error) {
	var args writeFileArgs
	if err := tools.DecodeArgs(raw, &args); err != nil {
		return "", args, existingFile{}, err
	}
	abs, err := tools.ResolveWritePath(env, args.Path)
	if err != nil {
		return "", args, existingFile{}, err
	}
	before, err := loadExisting(env, abs)
	return abs, args, before, err
}
