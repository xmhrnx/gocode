package chat

import (
	"context"
	"time"

	"gocode/internal/llm"
)

// activeRun is the agent run in progress, and what it has streamed so far.
type activeRun struct {
	cancel context.CancelFunc
	// title is a background naming request to run after the foreground task.
	title func(context.Context) string
	// sendNow marks a run stopped so the queued messages go out at once.
	sendNow bool
	started time.Time
	draft   llm.PartBuilder
	running map[string]bool // tool call IDs currently running
	// finished holds results of this step's calls until the agent adds
	// them to the conversation together.
	finished  map[string]llm.ToolResult
	callUsage llm.Usage
	// outputTokens counts what the run's finished model calls wrote and
	// writing how long they spent writing it; streamedBytes is the text
	// and reasoning of the current call so far, which began arriving at
	// callWriting.
	outputTokens  int
	writing       time.Duration
	streamedBytes int
	callWriting   time.Time
	// shownRate is the speed last shown, and shownSecond the second of
	// the run it was taken in, so the number changes once a second, with
	// the time beside it, instead of every frame.
	shownRate   float64
	shownSecond int
	status      string
	ask         *pendingPermission
	// progress holds what running tool calls reported, by call ID.
	progress map[string]*callProgress
	// subagents holds the progress of running tasks, by task call ID.
	subagents map[string]*subagentProgress
}

// tokensPerSecond is how fast the run's model calls have written,
// counting only the time they were writing; 0 until there is enough to
// tell.
func (r *activeRun) tokensPerSecond() float64 {
	tokens, writing := r.outputTokens, r.writing
	if !r.callWriting.IsZero() {
		tokens += r.callTokens()
		writing += time.Since(r.callWriting)
	}
	if tokens == 0 || writing < 500*time.Millisecond {
		return 0
	}
	return float64(tokens) / writing.Seconds()
}

// shownTokensPerSecond is the speed to show: tokensPerSecond, sampled
// once a second.
func (r *activeRun) shownTokensPerSecond() float64 {
	if second := int(time.Since(r.started) / time.Second); second != r.shownSecond || r.shownRate == 0 {
		r.shownRate, r.shownSecond = r.tokensPerSecond(), second
	}
	return r.shownRate
}

// streamed counts text or reasoning that arrived, starting the call's
// writing time with the first.
func (r *activeRun) streamed(text string) {
	if r.callWriting.IsZero() {
		r.callWriting = time.Now()
	}
	r.streamedBytes += len(text)
}

// callEnded adds the finished call's output and writing time.
func (r *activeRun) callEnded() {
	if !r.callWriting.IsZero() {
		r.outputTokens += r.callTokens()
		r.writing += time.Since(r.callWriting)
	}
	r.callUsage, r.streamedBytes, r.callWriting = llm.Usage{}, 0, time.Time{}
}

// callTokens is the current call's output: as reported, or about four
// bytes of text per token until it is.
func (r *activeRun) callTokens() int {
	return max(r.callUsage.OutputTokens, r.streamedBytes/4)
}
