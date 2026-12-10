package tools

import (
	"encoding/json"
	"fmt"

	"gocode/internal/shell"
)

// Preview shows the exact command, rather than trusting its model-authored
// description as the basis for approval.
func (Bash) Preview(env Env, raw json.RawMessage) (string, error) {
	var args bashArgs
	if err := decodeArgs(raw, &args); err != nil {
		return "", err
	}
	dir, err := commandDir(env, args.WorkDir)
	if err != nil {
		return "", err
	}
	program := env.Shell
	if program == "" {
		program = shell.Default()
	}
	if real := resolveExisting(dir); real != dir {
		dir += " (resolves to " + real + ")"
	}
	return fmt.Sprintf("Working directory: %s\nShell: %s\n%s", dir, program, args.Command), nil
}
