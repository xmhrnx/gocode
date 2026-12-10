package chat

import (
	"context"
	"errors"
	"time"

	"gocode/internal/agent"
	"gocode/internal/catalog"
	"gocode/internal/chime"
	"gocode/internal/llm"
	"gocode/internal/tools"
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

// send adds the composer's content as a user message and starts a run.
func (c *ChatTab) send() {
	msg, ok := c.composer.takeMessage()
	if !ok {
		return
	}
	c.composer.editor.Focus()
	if err := c.submit(msg); err != nil {
		c.composer.restore(msg)
		c.services.Error(err.Error())
	}
}

// errNoModel is why a message can't be sent before a model is picked.
var errNoModel = errors.New("Pick a model first: click the model button below the message box.")

// submit sends msg: queued while the agent works, else starting a run.
func (c *ChatTab) submit(msg llm.Message) error {
	if c.run != nil {
		c.queue.push(msg) // delivered at the agent's next step
		c.changed()
		return nil
	}
	if c.model.IsZero() {
		return errNoModel
	}
	if err := c.ensureFolder(fallbackTitle(msg.Text())); err != nil {
		return err
	}
	c.session.Messages = append(c.session.Messages, msg)
	title := c.prepareTitle(msg.Text())
	c.startRun()
	if c.run != nil {
		c.run.title = title
	}
	return nil
}

// startRun runs the agent on the conversation so far.
func (c *ChatTab) startRun() {
	def, ok := catalog.Find(c.services.Settings, c.model.Provider)
	if !ok {
		c.addNotice(noticeError, "The provider "+c.model.Provider+" isn't configured. Open Settings → Providers.")
		return
	}
	cfg := c.agentConfig()
	history := c.session.ModelHistory(agent.SummaryMessage)
	ctx, cancel := context.WithCancel(context.Background())
	c.run = newActiveRun(cancel)
	c.services.Settings.Models.MarkUsed(c.model.String())
	c.services.SettingsChanged()
	app, connect, vars := c.services.App, c.modelClient(def), c.promptVars()
	go func() {
		client, err := connect(ctx)
		if err == nil {
			cfg.Client = client
			cfg.System = c.systemPrompt(vars)
			events := eventQueue{post: app.Post, apply: func(batch []agent.Event) {
				for _, ev := range batch {
					c.handleEvent(ev)
				}
				c.changed()
			}}
			_, err = agent.Run(ctx, cfg, history, events.push)
		}
		app.Post(func() { c.finishRun(err) })
	}()
	c.changed()
}

// stop cancels the run in progress.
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

func (c *ChatTab) stop() {
	if c.run != nil {
		c.run.cancel()
	}
}

// sendQueuedNow interrupts the agent and sends the queued messages, so it
// carries on from them instead of waiting for its next step.
func (c *ChatTab) sendQueuedNow() {
	if c.run == nil || len(c.queue.texts()) == 0 {
		return
	}
	c.run.sendNow = true
	c.run.cancel()
	c.changed()
}

func (c *ChatTab) finishRun(err error) {
	sendNow := c.run != nil && c.run.sendNow && errors.Is(err, context.Canceled)
	var title func(context.Context) string
	if c.run != nil {
		title = c.run.title
	}
	c.run = nil
	queued := c.queue.drain()
	switch {
	case sendNow:
		// Stopped to send the queued messages. A run stopped while tools
		// ran has already put them after the tool results.
		c.appendUserMessages(queued)
		c.save()
		c.startRun()
		if c.run != nil {
			c.run.title = title
		}
		return
	case len(queued) > 0 && err == nil:
		// Sent just as the run ended: answer them in a new run.
		c.session.Messages = append(c.session.Messages, queued...)
		c.save()
		c.startRun()
		if c.run != nil {
			c.run.title = title
		}
		return
	case len(queued) > 0:
		c.composer.restoreQueued(queued) // the run stopped; let the user decide
	}
	// The plan shows the run's progress; a model that didn't tick its
	// last items off would otherwise leave a stale plan on screen. The
	// list stays in the transcript, in its todo_write calls.
	c.todos = nil
	switch {
	case err == nil:
		c.generateTitle(title)
		c.services.PlaySound(chime.Done)
	case errors.Is(err, context.Canceled):
		c.addNotice(noticeInfo, "Stopped.")
	default:
		c.addNotice(noticeError, err.Error())
		c.services.PlaySound(chime.Failure)
	}
	c.save()
	c.changed()
}

// appendUserMessages adds messages to the conversation, joining them to
// a last message of tool results, as providers want one user turn there.
func (c *ChatTab) appendUserMessages(messages []llm.Message) {
	n := len(c.session.Messages)
	if n > 0 && c.session.Messages[n-1].Role == llm.RoleUser {
		last := &c.session.Messages[n-1]
		for _, msg := range messages {
			last.Parts = append(last.Parts, msg.Parts...)
		}
		return
	}
	c.session.Messages = append(c.session.Messages, messages...)
}

// setTodos receives the agent's task list.
func (c *ChatTab) setTodos(todos []tools.Todo) {
	c.todos = todos
	c.changed()
}

// draftMessage returns the reply streamed so far.
func (r *activeRun) draftMessage() llm.Message {
	return llm.Message{Role: llm.RoleAssistant, Parts: r.draft.Parts()}
}
