package agent

import "gocode/internal/llm"

const fallbackOutputTokens = 32_000
const maxAutomaticOutputTokens = 256_000

// outputBudget fits the reply to the model's advertised limit, the user's
// optional ceiling, and the room left after the actual request is shaped.
func (c Config) outputBudget(input int) int {
	limit := c.ModelMaxTokens
	if c.MaxTokens > 0 {
		if limit <= 0 {
			limit = c.MaxTokens
		} else {
			limit = min(limit, c.MaxTokens)
		}
	} else if limit <= 0 {
		limit = fallbackOutputTokens
	} else {
		limit = min(limit, maxAutomaticOutputTokens)
	}
	if c.ContextWindow > 0 {
		limit = min(limit, max(1, c.ContextWindow-input-max(128, c.ContextWindow/100)))
	}
	return limit
}

func requestTokens(req llm.Request) int {
	count := 8 + textTokens(req.System)
	for _, spec := range req.Tools {
		count += 16 + textTokens(spec.Name) + textTokens(spec.Description) + byteTokens(len(spec.Parameters))
	}
	return count + messageTokens(req.Messages)
}

func messageTokens(messages []llm.Message) int {
	total := 0
	for _, msg := range messages {
		total += 8
		for _, p := range msg.Parts {
			total += 4 + textTokens(p.Text) + textTokens(p.Signature) + byteTokens(len(p.Raw))
			switch {
			case p.ToolCall != nil:
				total += textTokens(p.ToolCall.Name) + byteTokens(len(p.ToolCall.Arguments))
			case p.ToolResult != nil:
				total += textTokens(p.ToolResult.Content)
				if p.ToolResult.Image != nil {
					total += 1_200 // bounded tool screenshot
				}
			case p.Image != nil:
				total += 1_200
			case p.Document != nil:
				total += max(textTokens(p.Document.Text), byteTokens(len(p.Document.Data)/4))
			}
		}
	}
	return total
}

func textTokens(s string) int { return byteTokens(len(s)) }
func byteTokens(n int) int    { return (n + 2) / 3 } // cushion for code and non-ASCII text
