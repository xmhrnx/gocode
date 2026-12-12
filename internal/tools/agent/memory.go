package agenttools

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"gocode/internal/llm"

	"gocode/internal/tools"
)

// Memory keeps short, durable project facts the agent learns across
// sessions: commands, conventions, gotchas, and where things live. It is
// not a place for secrets, file contents, or a transcript.
type Memory struct{}

type memoryArgs struct {
	Action string `json:"action"`
	Text   string `json:"text"`
}

const (
	memoryRelPath = ".gocode/MEMORY.md"
	memoryHeader  = "# Project memory\n"
	memoryLimit   = 32 << 10
)

var memorySecret = regexp.MustCompile(`(?i)(sk-[a-z0-9]{20,}|ghp_[a-z0-9]{20,}|github_pat_[a-z0-9_]{20,}|AKIA[0-9A-Z]{16}|-----BEGIN [A-Z ]*PRIVATE KEY-----)`)

// Spec describes memory to the model.
func (Memory) Spec() llm.ToolSpec {
	return llm.ToolSpec{
		Name: "memory",
		Description: "Save and manage short, durable facts about this project that should survive into later chats: build and test commands, conventions, gotchas, and where important things live. " +
			"Use action add with one short sentence, remove with the text to forget, list to see what is saved, or clear to start over. " +
			"Do not store secrets, keys, tokens, file contents, or anything a future reader could not use as a compact fact.",
		Parameters: json.RawMessage(`{
  "type": "object",
  "properties": {
    "action": {"type": "string", "enum": ["add", "remove", "list", "clear"], "description": "What to do with the memory file."},
    "text": {"type": "string", "description": "One short fact for add or remove. Ignored by list and clear."}
  },
  "required": ["action"],
  "additionalProperties": false
}`),
	}
}

// Access reports that memory changes a project file.
func (Memory) Access() tools.Access { return tools.AccessWrite }

// Summary describes the memory operation.
func (Memory) Summary(raw json.RawMessage) string {
	var args memoryArgs
	tools.SummaryArgs(raw, &args)
	switch args.Action {
	case "add":
		return "Remember " + tools.Shorten(args.Text, 60)
	case "remove":
		return "Forget " + tools.Shorten(args.Text, 60)
	case "clear":
		return "Clear project memory"
	}
	return "Read project memory"
}

// Run reads or updates .gocode/MEMORY.md in the project.
func (Memory) Run(ctx context.Context, env tools.Env, raw json.RawMessage) tools.Result {
	var args memoryArgs
	if err := tools.DecodeArgs(raw, &args); err != nil {
		return tools.Errorf("%v", err)
	}
	abs, err := tools.ResolveWritePath(env, memoryRelPath)
	if err != nil {
		return tools.Errorf("%v", err)
	}
	lines, err := readMemory(abs)
	if err != nil {
		return tools.Errorf("read memory: %v", err)
	}
	switch args.Action {
	case "list", "":
		if len(lines) == 0 {
			return tools.Result{Output: "(no project memories yet)"}
		}
		return tools.Result{Output: strings.Join(lines, "\n")}
	case "clear":
		if err := writeMemory(abs, nil); err != nil {
			return tools.Errorf("clear memory: %v", err)
		}
		return tools.Result{Output: "Project memory cleared."}
	case "add":
		text := oneLine(args.Text)
		if text == "" {
			return tools.Errorf("text is required for add")
		}
		if memorySecret.MatchString(text) {
			return tools.Errorf("that looks like a secret; never store keys, tokens or private keys in memory")
		}
		for _, line := range lines {
			if line == text {
				return tools.Result{Output: "Already remembered: " + text}
			}
		}
		lines = append(lines, text)
		if memorySize(lines) > memoryLimit {
			return tools.Errorf("project memory is full (%d KB); remove or rewrite old facts first", memoryLimit/1024)
		}
		if err := writeMemory(abs, lines); err != nil {
			return tools.Errorf("save memory: %v", err)
		}
		return tools.Result{Output: "Remembered: " + text}
	case "remove":
		text := oneLine(args.Text)
		if text == "" {
			return tools.Errorf("text is required for remove")
		}
		kept := make([]string, 0, len(lines))
		removed := 0
		for _, line := range lines {
			if line == text {
				removed++
				continue
			}
			kept = append(kept, line)
		}
		if removed == 0 {
			return tools.Errorf("no memory matches %q", text)
		}
		if err := writeMemory(abs, kept); err != nil {
			return tools.Errorf("save memory: %v", err)
		}
		return tools.Result{Output: fmt.Sprintf("Forgot %d fact(s).", removed)}
	}
	return tools.Errorf("unknown action %q; use add, remove, list or clear", args.Action)
}
