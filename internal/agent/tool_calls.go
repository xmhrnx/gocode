package agent

import (
	"context"
	"fmt"
	"slices"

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
	tool, ok := cfg.Tools.Lookup(call.Name)
	if !ok || (cfg.ToolEnabled != nil && !cfg.ToolEnabled(tool)) {
		result := tools.Errorf("Unknown tool %q.", call.Name)
		emit(Event{Kind: EventToolFinished, Call: &call, Result: &result})
		return result
	}
	tool = tools.BashInspection(tool, call.Arguments)
	summary := tool.Summary(call.Arguments)
	emit(Event{Kind: EventToolStarted, Call: &call, Summary: summary})
	result, approved, decision := authorize(ctx, cfg, tool, call, summary, repeats)
	switch runner, isRunner := tool.(callRunner); {
	case approved && isRunner:
		result = runner.runCall(ctx, call, emit)
	case approved:
		env := cfg.Env
		env.NativeDownloads = decision.NativeDownloads
		env.NoShellNetwork = !cfg.Permissions.OffersHostedSearch()
		env.TextOnlyToolResults = cfg.TextOnlyToolResults
		env.Progress = func(p tools.Progress) { emit(Event{Kind: EventToolProgress, Call: &call, Progress: &p}) }
		result = tool.Run(ctx, env, call.Arguments)
	}
	emit(Event{Kind: EventToolFinished, Call: &call, Summary: summary, Result: &result})
	return result
}

// authorize applies the permission policy, asking the user when needed.
// It returns the result to report when the call must not run.
func authorize(ctx context.Context, cfg Config, tool tools.Tool, call llm.ToolCall, summary string, repeats int) (tools.Result, bool, Verdict) {
	verdict := cfg.Permissions.Check(tool, cfg.Env, call.Arguments)
	if repeats >= repeatLimit && verdict.Policy == settings.PolicyAllow {
		if cfg.Permissions.Mode() == ModeFullAccess {
			return tools.Errorf("This exact tool call has already repeated %d times. Use a different check or report what is blocking progress.", repeats), false, verdict
		}
		verdict.OneShot = true
		verdict.Policy = settings.PolicyAsk // a call stuck in a loop is worth a look, even when allowed
		summary = fmt.Sprintf("Repeated %d times in a row: %s", repeats, summary)
	}
	switch verdict.Policy {
	case settings.PolicyAllow:
		return tools.Result{}, true, verdict
	case settings.PolicyDeny:
		return tools.Errorf("%s", verdict.Reason), false, verdict
	}
	if cfg.Ask == nil {
		return tools.Errorf("This action requires user approval."), false, verdict
	}
	detail := preview(tool, cfg.Env, call)
	if detail == "" {
		detail = string(call.Arguments)
	}
	answer := cfg.Ask(ctx, PermissionRequest{
		Call: call, Access: tool.Access(), Summary: summary, Preview: detail,
		Outside: verdict.Outside, Review: verdict.Review, OneShot: verdict.OneShot,
	})
	if ctx.Err() != nil {
		return tools.Result{Output: cancelledOutput, IsError: true}, false, verdict
	}
	if answer.Decision == DecisionAllow || answer.Decision == DecisionAllowAlways {
		checked := cfg.Permissions.Check(tool, cfg.Env, call.Arguments)
		if checked.Policy == settings.PolicyDeny {
			return tools.Errorf("%s", checked.Reason), false, checked
		}
		nextDetail := preview(tool, cfg.Env, call)
		if nextDetail == "" {
			nextDetail = string(call.Arguments)
		}
		if nextDetail != detail || checked.Review != verdict.Review || checked.NativeDownloads != verdict.NativeDownloads || !slices.Equal(checked.Outside, verdict.Outside) {
			return tools.Errorf("The action or its target changed while awaiting approval. Review it again."), false, checked
		}
		if answer.Decision == DecisionAllowAlways && !verdict.OneShot && !checked.OneShot {
			cfg.Permissions.AllowAgain(tool, cfg.Env, call.Arguments)
		}
		return tools.Result{}, true, checked
	}
	output := "The user denied this tool call."
	if answer.Feedback != "" {
		output += " Their feedback: " + answer.Feedback
	}
	return tools.Result{Output: output, IsError: true}, false, verdict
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
