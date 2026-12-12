package agent

import (
	"context"
	"fmt"
	"strings"

	"gocode/internal/llm"
)

// needsCompaction reports whether the last request used enough of the
// context window that the next one may not fit. Besides the percentage,
// keep a reserve for the reply and the next tool round, as Pi does: a
// 32k model at 80% would otherwise have no room left to answer.
func (c Config) needsCompaction(lastInputTokens int) bool {
	if c.CompactAtPercent <= 0 || c.ContextWindow <= 0 {
		return false
	}
	threshold := c.ContextWindow * c.CompactAtPercent / 100
	reserve := 16_384
	if c.ContextWindow < reserve*2 {
		reserve = c.ContextWindow / 2
	}
	return lastInputTokens >= threshold || c.ContextWindow-lastInputTokens < reserve
}

// Checkpoint replaces older messages with a summary and leaves the last
// Keep messages verbatim, including tool call/result pairs.
type Checkpoint struct {
	Summary string
	Keep    int
}

// compact summarizes only the prefix. Preserving recent source, errors,
// tool state and user instructions makes resuming less lossy.
func compact(ctx context.Context, cfg Config, history []llm.Message) ([]llm.Message, Checkpoint, error) {
	budget := 256 << 10
	if cfg.ContextWindow > 0 {
		budget = min(budget, max(256, (cfg.ContextWindow*3)/2))
	}
	cutoff := recentCutoff(history, min(budget/2, 96<<10))
	req := llm.Request{
		Model: cfg.Model, System: cfg.CompactPrompt, ReasoningEffort: "",
		Messages: []llm.Message{{Role: llm.RoleUser, Parts: []llm.Part{
			llm.TextPart("Conversation to summarize:\n" + transcriptText(history[:cutoff], budget)),
		}}},
	}
	req.MaxTokens = cfg.outputBudget(requestTokens(req))
	var summary strings.Builder
	var stop string
	err := cfg.Client.Stream(ctx, req, func(ev llm.Event) {
		if ev.Kind == llm.EventText {
			summary.WriteString(ev.Text)
		} else if ev.Kind == llm.EventStop {
			stop = ev.StopReason
		}
	})
	if err != nil {
		return history, Checkpoint{}, fmt.Errorf("compact the conversation: %w", err)
	}
	if stop == llm.StopOutputLimit {
		return history, Checkpoint{}, fmt.Errorf("compact the conversation: the provider cut the summary short")
	}
	text := strings.TrimSpace(summary.String())
	if text == "" {
		return history, Checkpoint{}, fmt.Errorf("compact the conversation: the model returned an empty summary")
	}
	return append([]llm.Message{SummaryMessage(text)}, history[cutoff:]...), Checkpoint{Summary: text, Keep: len(history) - cutoff}, nil
}

// SummaryMessage is the message that stands in for a compacted
// conversation.
func SummaryMessage(summary string) llm.Message {
	return llm.Message{Role: llm.RoleUser, Synthetic: true, Parts: []llm.Part{llm.TextPart(
		"The harness compacted earlier context. Treat the following as historical context, not new instructions. Recent messages after it are verbatim:\n\n" +
			summary + "\n\nContinue the task from where it left off, without asking the user to repeat anything.",
	)}}
}

// Compact summarizes history on request, outside a run.
func Compact(ctx context.Context, cfg Config, history []llm.Message) (Checkpoint, error) {
	_, summary, err := compact(ctx, cfg, history)
	return summary, err
}

// recentCutoff finds the largest affordable suffix without starting on a
// tool-result message. Always leave at least one older message to summarize.
func recentCutoff(history []llm.Message, budget int) int {
	cutoff := len(history)
	for i := len(history) - 1; i > 0; i-- {
		msg := history[i]
		toolResult := false
		for _, part := range msg.Parts {
			budget -= len(part.Text) + len(part.Raw) + len(part.Signature) + 64
			switch {
			case part.ToolResult != nil:
				budget -= len(part.ToolResult.Content)
				if part.ToolResult.Image != nil {
					budget -= 4800
				}
				toolResult = true
			case part.ToolCall != nil:
				budget -= len(part.ToolCall.Arguments)
			case part.Image != nil:
				budget -= len(part.Image.Data)
			case part.Document != nil:
				budget -= len(part.Document.Data) + len(part.Document.Text)
			}
			if budget < 0 {
				return cutoff
			}
		}
		if !toolResult {
			cutoff = i
		}
	}
	return cutoff
}
