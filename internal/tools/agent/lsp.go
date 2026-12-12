package agenttools

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"gocode/internal/llm"

	"gocode/internal/tools"
)

// LSP answers semantic code questions through gopls when it is installed:
// where a symbol is defined, who references it, what implements it, and
// what its type is. Text search still handles ordinary navigation; this is
// the precise tool for ambiguous names and interface work.
type LSP struct{}

type lspArgs struct {
	Operation string `json:"operation"`
	Path      string `json:"path"`
	Line      int    `json:"line"`
	Character int    `json:"character"`
}

const lspTimeout = 20 * time.Second

// Spec describes lsp to the model.
func (LSP) Spec() llm.ToolSpec {
	return llm.ToolSpec{
		Name: "lsp",
		Description: "Ask the Go language server about a symbol at a file position. Operations: definition, references, implementation, hover. " +
			"Use search and read for ordinary navigation; use lsp when text matches are ambiguous or before changing a definition, an implementation or an interface. " +
			"Requires gopls on PATH or in the Go tool folder.",
		Parameters: json.RawMessage(`{
  "type": "object",
  "properties": {
    "operation": {"type": "string", "enum": ["definition", "references", "implementation", "hover"], "description": "The semantic query."},
    "path": {"type": "string", "description": "File path, absolute or relative to the project root."},
    "line": {"type": "integer", "minimum": 1, "description": "1-based line number of the symbol."},
    "character": {"type": "integer", "minimum": 1, "description": "1-based column of the symbol."}
  },
  "required": ["operation", "path", "line", "character"],
  "additionalProperties": false
}`),
	}
}

// Access reports that lsp only reads the workspace through the server.
func (LSP) Access() tools.Access { return tools.AccessRead }

// Summary names the query.
func (LSP) Summary(raw json.RawMessage) string {
	var args lspArgs
	tools.SummaryArgs(raw, &args)
	return fmt.Sprintf("LSP %s %s:%d:%d", args.Operation, tools.Shorten(args.Path, 40), args.Line, args.Character)
}

// Run asks gopls one query.
func (LSP) Run(ctx context.Context, env tools.Env, raw json.RawMessage) tools.Result {
	var args lspArgs
	if err := tools.DecodeArgs(raw, &args); err != nil {
		return tools.Errorf("%v", err)
	}
	switch args.Operation {
	case "definition", "references", "implementation", "hover":
	default:
		return tools.Errorf("operation must be definition, references, implementation or hover")
	}
	if args.Path == "" || args.Line < 1 || args.Character < 1 {
		return tools.Errorf("path, line and character are required; lines and columns are 1-based")
	}
	abs, err := tools.ResolveReadPath(env, args.Path)
	if err != nil {
		return tools.Errorf("%v", err)
	}
	gopls, ok := findGopls(env)
	if !ok {
		return tools.Errorf("gopls isn't installed. Install it with `go install golang.org/x/tools/gopls@latest`, or use grep/read for this lookup.")
	}
	runCtx, cancel := context.WithTimeout(ctx, lspTimeout)
	defer cancel()
	position := fmt.Sprintf("%s:%d:%d", abs, args.Line, args.Character)
	cmd := exec.CommandContext(runCtx, gopls, args.Operation, position)
	cmd.Dir = env.WorkDir
	cmd.Env = tools.CommandEnv(env)
	stdout := tools.NewHeadTailBuffer(tools.OutputLimit(env))
	stderr := tools.NewHeadTailBuffer(tools.OutputLimit(env))
	cmd.Stdout, cmd.Stderr = stdout, stderr
	cmd.WaitDelay = tools.CommandWaitDelay
	err = cmd.Run()
	if err != nil {
		if errorsIsDeadline(runCtx) {
			return tools.Errorf("gopls did not answer within %s", lspTimeout)
		}
		text := strings.TrimSpace(strings.TrimSpace(stdout.String()) + "\n" + strings.TrimSpace(stderr.String()))
		if text != "" {
			return tools.Errorf("gopls %s failed: %s", args.Operation, text)
		}
		return tools.Errorf("gopls %s failed: %v", args.Operation, err)
	}
	text := strings.TrimSpace(stdout.String())
	if text == "" {
		text = strings.TrimSpace(stderr.String())
	}
	if text == "" {
		return tools.Result{Output: "No results from gopls."}
	}
	return tools.Result{Output: text}
}
