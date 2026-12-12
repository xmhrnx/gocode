package shelltools

import (
	"encoding/json"
	"fmt"

	"gocode/internal/shell"

	"gocode/internal/tools"
)

// Preview shows the exact command, rather than trusting its model-authored
// description as the basis for approval.
func (Bash) Preview(env tools.Env, raw json.RawMessage) (string, error) {
	var args bashArgs
	if err := tools.DecodeArgs(raw, &args); err != nil {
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
	if real := tools.ResolveExisting(dir); real != dir {
		dir += " (resolves to " + real + ")"
	}
	return fmt.Sprintf("Working directory: %s\nShell: %s\n%s", dir, program, args.Command), nil
}
