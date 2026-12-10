package agent

import (
	"context"
	"fmt"

	"gocode/internal/llm"
	"gocode/internal/projectexec"
	"gocode/internal/tools"
)

// runner is one run of the agent loop.
type runner struct {
	cfg     Config
	history []llm.Message
	added   []llm.Message
	emit    func(Event)
	guard   loopGuard
	// base is the run's fixed tools, which LiveTools are added to.
	base *tools.Registry
	// lastInputTokens is the size of the last request, which tells when
	// the conversation nears the context window.
	lastInputTokens  int
	lastSentMessages int
	inFlightMessages int
	rules            scopedRules
}

// Run continues the conversation in history until the model replies
// without calling tools, the step limit (if any) is reached, or ctx ends.
// It reports progress through emit, on the calling goroutine, and returns
// the messages it added. On cancellation the messages added so far are
// returned with ctx's error, and every tool call left has a result, so
// the conversation stays valid for the next request.
func Run(ctx context.Context, cfg Config, history []llm.Message, emit func(Event)) ([]llm.Message, error) {
	if cfg.Env.ProjectShell == nil && cfg.Tools != nil && cfg.Permissions != nil && cfg.Permissions.Mode() == ModeFullAccess {
		if tool, ok := cfg.Tools.Lookup("bash"); ok && cfg.Permissions.Offers(tool) && (cfg.ToolEnabled == nil || cfg.ToolEnabled(tool)) {
			cfg.Env.ProjectShell = projectexec.Prepare(ctx, cfg.Env.WorkDir, cfg.Env.Protected)
			if cfg.Env.ProjectShell != nil {
				defer cfg.Env.ProjectShell.Close()
			}
		}
	}
	if cfg.Subagents && cfg.Tools != nil {
		cfg.Tools = cfg.Tools.With(taskTool{parent: cfg})
	}
	r := &runner{cfg: cfg, history: history, emit: emit, base: cfg.Tools}
	err := r.loop(ctx)
	return r.added, err
}

func (r *runner) loop(ctx context.Context) error {
	truncations := 0
	for step := 0; r.cfg.MaxSteps <= 0 || step < r.cfg.MaxSteps; step++ {
		if r.base != nil && r.cfg.LiveTools != nil {
			r.cfg.Tools = r.base.With(r.cfg.LiveTools()...)
		}
		req := r.request()
		if r.cfg.needsCompaction(r.inputEstimate(req)) {
			if err := r.compact(ctx); err != nil {
				return err
			}
			req = r.request()
		}
		reply, stop, err := r.callModel(ctx, req)
		if len(reply.Parts) > 0 {
			r.append(reply)
		}
		calls := reply.ToolCalls()
		if err != nil {
			if len(calls) > 0 {
				r.append(cancelledResults(calls))
			}
			return err
		}
		if stop == llm.StopOutputLimit && len(calls) == 0 {
			if r.deliverInbox() {
				truncations = 0
				continue
			}
			if truncations >= 2 {
				return fmt.Errorf("response still cut short after two continuations; increase the output limit or narrow the task")
			}
			if r.cfg.MaxSteps > 0 && step+1 >= r.cfg.MaxSteps {
				return fmt.Errorf("response cut short at the configured step limit")
			}
			truncations++
			r.emit(Event{Kind: EventNotice, Text: "The model reached its output limit. Continuing from the last completed step."})
			r.append(llm.Message{Role: llm.RoleUser, Synthetic: true, Parts: []llm.Part{llm.TextPart(
				"GoCode harness: the previous response reached the output limit. Continue the current task from where it stopped. " +
					"Inspect the current state if needed. Do not repeat completed work. If a tool call was cut short, reissue it with complete arguments.",
			)}})
			continue
		}
		if stop != llm.StopOutputLimit {
			truncations = 0
		}
		if len(calls) == 0 {
			if stop == llm.StopPaused {
				continue // the provider paused its own tool use; sending the reply back resumes it
			}
			if !r.deliverInbox() {
				return nil
			}
			continue
		}
		results, err := runToolCalls(ctx, r.cfg, calls, &r.guard, r.emit, &r.rules)
		// Messages sent meanwhile ride along with the results, after them,
		// as providers require tool results first.
		results.Parts = append(results.Parts, r.cfg.drainInbox()...)
		r.append(results)
		if err != nil {
			return err
		}
	}
	r.emit(Event{Kind: EventNotice, Text: fmt.Sprintf("Stopped after %d steps (the limit set in Settings → Agent). Send a message to continue.", r.cfg.MaxSteps)})
	return nil
}

// deliverInbox adds messages the user sent while the model was replying,
// reporting whether there were any, so the run goes on to answer them.
func (r *runner) deliverInbox() bool {
	parts := r.cfg.drainInbox()
	if len(parts) == 0 {
		return false
	}
	r.append(llm.Message{Role: llm.RoleUser, Parts: parts})
	return true
}

// callModel streams one reply. A request rejected as too long for the
// context window is compacted and sent once more.
func (r *runner) callModel(ctx context.Context, req llm.Request) (llm.Message, string, error) {
	reply, stop, err := r.stream(ctx, req)
	if err == nil || len(reply.Parts) > 0 || r.cfg.CompactAtPercent <= 0 || !isContextOverflow(err) {
		return reply, stop, err
	}
	if compactErr := r.compact(ctx); compactErr != nil {
		return reply, "", fmt.Errorf("%w (compacting to make it fit failed too: %v)", err, compactErr)
	}
	return r.stream(ctx, r.request())
}

func (r *runner) inputEstimate(req llm.Request) int {
	measured := r.lastInputTokens
	if measured > 0 && r.lastSentMessages <= len(req.Messages) {
		measured += messageTokens(req.Messages[r.lastSentMessages:])
	}
	return max(measured, requestTokens(req))
}

func (r *runner) request() llm.Request {
	req := r.cfg.request(r.history)
	req.MaxTokens = r.cfg.outputBudget(r.inputEstimate(req))
	return req
}

func (r *runner) stream(ctx context.Context, req llm.Request) (llm.Message, string, error) {
	r.inFlightMessages = len(req.Messages)
	reply, stop, err := streamReplyStop(ctx, r.cfg, req, r.track)
	if len(reply.Parts) == 0 && !r.cfg.TextOnlyToolResults && unsupportedToolImage(err) && hasToolImage(req.Messages) {
		r.cfg.TextOnlyToolResults = true
		return streamReplyStop(ctx, r.cfg, r.request(), r.track)
	}
	return reply, stop, err
}

func hasToolImage(messages []llm.Message) bool {
	for _, msg := range messages {
		for _, p := range msg.Parts {
			if p.ToolResult != nil && p.ToolResult.Image != nil {
				return true
			}
		}
	}
	return false
}

func (r *runner) compact(ctx context.Context) error {
	history, checkpoint, err := compact(ctx, r.cfg, r.history)
	if err != nil {
		return err
	}
	r.history, r.lastInputTokens, r.lastSentMessages = history, 0, 0
	r.rules = scopedRules{}
	r.emit(Event{Kind: EventCompacted, Text: checkpoint.Summary, KeepMessages: checkpoint.Keep})
	return nil
}

// track passes events on, remembering the request size from usage.
func (r *runner) track(ev Event) {
	if ev.Kind == EventUsage && ev.Usage != nil {
		r.lastSentMessages = r.inFlightMessages
		r.lastInputTokens = ev.Usage.InputTokens + ev.Usage.CacheReadTokens + ev.Usage.CacheWriteTokens
	}
	r.emit(ev)
}

func (r *runner) append(msg llm.Message) {
	r.history = append(r.history, msg)
	r.added = append(r.added, msg)
	r.emit(Event{Kind: EventMessage, Message: &msg})
}
