package chat

import (
	"fmt"

	"time"

	"gocode/internal/llm"
)

// turnStats sums the timing of the model calls in the turn that ends at
// message index: the turn's length, from its first call to its last, and
// its output speed over the time the model was writing.
func (c *ChatTab) turnStats(index int) (took time.Duration, perSecond float64, ok bool) {
	var first, last time.Time
	var tokens int
	var writing time.Duration
	for i := c.lastUserMessage(index+1) + 1; i <= index && i < len(c.session.Messages); i++ {
		stats := c.session.Messages[i].Stats
		if stats == nil || c.session.Messages[i].Role != llm.RoleAssistant {
			continue
		}
		if first.IsZero() {
			first = stats.Started
		}
		last = stats.Ended
		tokens += stats.OutputTokens
		if !stats.FirstOutput.IsZero() {
			writing += stats.Ended.Sub(stats.FirstOutput)
		}
	}
	if first.IsZero() {
		return 0, 0, false
	}
	if tokens > 0 && writing > 200*time.Millisecond {
		perSecond = float64(tokens) / writing.Seconds()
	}
	return last.Sub(first), perSecond, true
}

// formatDuration shows a turn's length: tenths of a second under a
// minute, then as the working time is shown.
func formatDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
	return workingTime(d)
}
