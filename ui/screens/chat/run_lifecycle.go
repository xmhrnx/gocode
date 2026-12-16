package chat

import (
	"context"
	"errors"

	"gocode/internal/agent"
	"gocode/internal/catalog"
	"gocode/internal/chime"
	"gocode/internal/llm"
	"gocode/internal/prompts"
	"gocode/internal/tools"
)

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
	msg = prompts.ExpandMessage(c.session.WorkDir, msg)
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
func (c *ChatTab) stop() {
	c.computer.Disable()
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
