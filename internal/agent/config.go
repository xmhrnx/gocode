package agent

import (
	"gocode/internal/llm"
	"gocode/internal/tools"
)

// Config is what one run needs.
type Config struct {
	Client llm.Client
	Model  string
	System string
	// ToolGuidance renders guidance using the tools this step will send.
	ToolGuidance     func([]llm.ToolSpec) string
	LoadProjectRules bool
	// TextOnlyToolResults omits inline tool screenshots for text-only models.
	TextOnlyToolResults bool
	// Tools is nil for a plain chat without tools.
	Tools *tools.Registry
	// LiveTools, when set, returns tools that can come and go during a
	// run, such as those of MCP servers and apps started meanwhile; they
	// are added to Tools at every step.
	LiveTools   func() []tools.Tool
	ToolEnabled func(tools.Tool) bool
	Env         tools.Env
	Permissions *Permissions
	Ask         Asker

	MaxSteps        int
	MaxTokens       int
	ModelMaxTokens  int
	Temperature     *float64
	ReasoningEffort string
	MaxRetries      int
	// WebSearch lets the provider search the web itself, where it can.
	WebSearch bool

	// ContextWindow is the model's context size in tokens; CompactAtPercent
	// of it triggers compaction (0 turns automatic compaction off).
	ContextWindow    int
	CompactAtPercent int
	CompactPrompt    string

	// Subagents adds the task tool, which runs a sub-agent; SubagentPrompt
	// is added to the sub-agent's system prompt.
	Subagents      bool
	SubagentPrompt string

	// Inbox, when set, returns (and forgets) messages the user sent while
	// the run was going; they reach the model at its next step.
	Inbox func() []llm.Message
}

func (c Config) request(history []llm.Message) llm.Request {
	req := llm.Request{
		Model: c.Model, System: c.System, Messages: history,
		Temperature:     c.Temperature,
		ReasoningEffort: c.ReasoningEffort, WebSearch: c.WebSearch && c.Tools != nil && c.Permissions.OffersHostedSearch(),
	}
	if c.Tools != nil {
		req.Tools = c.Tools.Specs(c.offers)
		if c.ToolGuidance != nil {
			req.System += "\n\n" + c.ToolGuidance(req.Tools)
		}
	}
	req.Messages = boundToolImages(pruneToolResults(history, c.toolProtectBytes()), c.TextOnlyToolResults)
	req.MaxTokens = c.outputBudget(requestTokens(req))
	return req
}

func (c Config) offers(t tools.Tool) bool {
	return (c.ToolEnabled == nil || c.ToolEnabled(t)) && c.Permissions.Offers(t)
}

// drainInbox returns the parts of the messages waiting in the inbox.
func (c Config) drainInbox() []llm.Part {
	if c.Inbox == nil {
		return nil
	}
	var parts []llm.Part
	for _, msg := range c.Inbox() {
		parts = append(parts, msg.Parts...)
	}
	return parts
}
