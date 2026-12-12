package agent

import (
	"context"
	"fmt"
	"strings"

	"gocode/internal/llm"
	"gocode/internal/settings"
	"gocode/internal/tools"
)

const cancelledOutput = "The user cancelled this tool call."

// runToolCalls runs each call in order and returns a message with all the
// results. When ctx ends, the calls not yet run get a cancelled result.
func runToolCalls(ctx context.Context, cfg Config, calls []llm.ToolCall, guard *loopGuard, emit func(Event), rules *scopedRules) (llm.Message, error) {
	msg := llm.Message{Role: llm.RoleUser}
	for i, call := range calls {
		if ctx.Err() != nil {
			msg.Parts = append(msg.Parts, cancelledResults(calls[i:]).Parts...)
			return msg, ctx.Err()
		}
		result := runToolCall(ctx, cfg, call, guard.observe(call), emit)
		if !result.IsError && rules != nil {
			result.Output += rules.discover(cfg, result.ReadPath)
		}
		msg.Parts = append(msg.Parts, llm.ToolResultPart(llm.ToolResult{
			CallID: call.ID, Name: call.Name, Content: result.Output, IsError: result.IsError, Image: result.Image,
		}))
	}
	return msg, ctx.Err()
}

func runToolCall(ctx context.Context, cfg Config, call llm.ToolCall, repeats int, emit func(Event)) tools.Result {
	tool, ok := lookupTool(cfg.Tools, call.Name)
	if !ok || (cfg.ToolEnabled != nil && !cfg.ToolEnabled(tool)) {
		result := tools.Errorf("Unknown tool %q.", call.Name)
		emit(Event{Kind: EventToolFinished, Call: &call, Result: &result})
		return result
	}
	summary := tool.Summary(call.Arguments)
	emit(Event{Kind: EventToolStarted, Call: &call, Summary: summary})
	result, approved := authorize(ctx, cfg, tool, call, summary, repeats)
	switch runner, isRunner := tool.(callRunner); {
	case approved && isRunner:
		result = runner.runCall(ctx, call, emit)
	case approved:
		env := cfg.Env
		env.TextOnlyToolResults = cfg.TextOnlyToolResults
		env.Progress = func(p tools.Progress) { emit(Event{Kind: EventToolProgress, Call: &call, Progress: &p}) }
		result = tool.Run(ctx, env, call.Arguments)
	}
	emit(Event{Kind: EventToolFinished, Call: &call, Summary: summary, Result: &result})
	return result
}

// authorize applies the permission policy, asking the user when needed.
// It returns the result to report when the call must not run.
func authorize(ctx context.Context, cfg Config, tool tools.Tool, call llm.ToolCall, summary string, repeats int) (tools.Result, bool) {
	verdict := cfg.Permissions.Check(tool, cfg.Env, call.Arguments)
	if repeats >= repeatLimit && verdict.Policy == settings.PolicyAllow {
		verdict.Policy = settings.PolicyAsk // a call stuck in a loop is worth a look, even when allowed
		summary = fmt.Sprintf("Repeated %d times in a row: %s", repeats, summary)
	}
	switch verdict.Policy {
	case settings.PolicyAllow:
		return tools.Result{}, true
	case settings.PolicyDeny:
		return tools.Errorf("%s", verdict.Reason), false
	}
	if cfg.Ask == nil {
		return tools.Errorf("This action requires user approval."), false
	}
	detail := preview(tool, cfg.Env, call)
	if detail == "" {
		detail = string(call.Arguments)
	}
	answer := cfg.Ask(ctx, PermissionRequest{
		Call: call, Access: tool.Access(), Summary: summary, Preview: detail,
		Outside: verdict.Outside,
	})
	switch {
	case ctx.Err() != nil:
		return tools.Result{Output: cancelledOutput, IsError: true}, false
	case answer.Decision == DecisionAllowAlways:
		cfg.Permissions.AllowAlways(call.Name)
		return tools.Result{}, true
	case answer.Decision == DecisionAllow:
		return tools.Result{}, true
	}
	output := "The user denied this tool call."
	if answer.Feedback != "" {
		output += " Their feedback: " + answer.Feedback
	}
	return tools.Result{Output: output, IsError: true}, false
}

func preview(tool tools.Tool, env tools.Env, call llm.ToolCall) string {
	previewer, ok := tool.(tools.Previewer)
	if !ok {
		return ""
	}
	text, err := previewer.Preview(env, call.Arguments)
	if err != nil {
		return "" // the call itself will report the problem
	}
	return text
}

func cancelledResults(calls []llm.ToolCall) llm.Message {
	msg := llm.Message{Role: llm.RoleUser}
	for _, call := range calls {
		msg.Parts = append(msg.Parts, llm.ToolResultPart(llm.ToolResult{
			CallID: call.ID, Name: call.Name, Content: cancelledOutput, IsError: true,
		}))
	}
	return msg
}

// toolAliases maps names models use for other coding harnesses to GoCode's
// tool names. Names are normalized by dropping separators and case.
var toolAliases = map[string]string{
	"read": "read_file", "readfile": "read_file", "readtext": "read_file",
	"write": "write_file", "writefile": "write_file", "creatfile": "write_file",
	"edit": "edit_file", "editfile": "edit_file", "patch": "edit_file", "replace": "edit_file",
	"ls": "list_dir", "list": "list_dir", "listdir": "list_dir", "listfiles": "list_dir",
	"search": "grep", "grep": "grep", "searchfiles": "grep",
	"find": "glob", "glob": "glob", "findfiles": "glob",
	"todo": "todo_write", "todowrite": "todo_write", "todos": "todo_write",
	"fetch": "web_fetch", "webfetch": "web_fetch",
	"searchweb": "web_search", "websearch": "web_search",
	"shell": "bash", "run": "bash", "exec": "bash", "execute": "bash", "terminal": "bash",
	"task": "task", "agent": "task", "subagent": "task",
	"skill": "skill", "skills": "skill", "browse": "browser",
}

// lookupTool resolves a model's tool name, tolerating capitalization and
// the short names other harnesses use.
func lookupTool(registry *tools.Registry, name string) (tools.Tool, bool) {
	if tool, ok := registry.Lookup(name); ok {
		return tool, true
	}
	if tool, ok := registry.LookupFold(name); ok {
		return tool, true
	}
	normalized := normalizeToolName(name)
	if canonical, ok := toolAliases[normalized]; ok {
		if tool, ok := registry.Lookup(canonical); ok {
			return tool, true
		}
	}
	return nil, false
}

func normalizeToolName(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	return strings.Map(func(r rune) rune {
		switch r {
		case '_', '-', ' ', '.', '/':
			return -1
		}
		return r
	}, name)
}
