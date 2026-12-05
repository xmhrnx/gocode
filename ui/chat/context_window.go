package chat

import (
	"context"
	"time"

	"gocode/internal/agent"
	"gocode/internal/catalog"
	"gocode/internal/llm"
)

// contextWindow returns the chat model's context size: what the provider
// reports for it, or the size from the settings when it reports nothing.
func (c *ChatTab) contextWindow() int {
	if model, ok := c.modelInfo(); ok && model.ContextWindow > 0 {
		return model.ContextWindow
	}
	return c.services.Settings.Agent.ContextWindow
}

// modelInfo returns what the provider reported about the chat's model.
func (c *ChatTab) modelInfo() (llm.ModelInfo, bool) {
	if def, ok := catalog.Find(c.services.Settings, c.model.Provider); ok {
		for _, model := range c.services.Models.Models(def) {
			if model.ID == c.model.Model {
				return model, true
			}
		}
	}
	return llm.ModelInfo{}, false
}

// effortLevels are the effort levels to offer for the chat's model: the
// ones its provider reports, or every level when it doesn't say.
func (c *ChatTab) effortLevels() []string {
	if model, ok := c.modelInfo(); ok && model.Efforts != nil {
		return model.Efforts
	}
	return llm.Efforts
}

// requestEffort is the effort to send: the chosen one, moved to the
// nearest level the model takes.
func (c *ChatTab) requestEffort() string {
	return llm.FitEffort(c.effort, c.effortLevels())
}

// compactNow summarizes the conversation on request, so a long chat can
// continue with a fresh context.
func (c *ChatTab) compactNow() {
	def, ok := catalog.Find(c.services.Settings, c.model.Provider)
	if c.run != nil || !ok || len(c.session.Messages) == 0 {
		return
	}
	cfg := c.agentConfig()
	history := c.session.ModelHistory(agent.SummaryMessage)
	ctx, cancel := context.WithCancel(context.Background())
	c.run = &activeRun{cancel: cancel, started: time.Now(), status: "Compacting the conversation"}
	app, keys, httpClient := c.services.App, c.services.Keys, c.services.HTTP
	go func() {
		client, err := catalog.NewClient(def, keys, httpClient)
		summary := ""
		if err == nil {
			cfg.Client = client
			summary, err = agent.Compact(ctx, cfg, history)
		}
		app.Post(func() {
			if err == nil {
				c.handleEvent(agent.Event{Kind: agent.EventCompacted, Text: summary})
			}
			c.finishRun(err)
		})
	}()
	c.changed()
}
