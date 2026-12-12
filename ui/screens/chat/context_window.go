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

// modelInfoCache keeps what modelInfo found, which the composer asks for
// every frame: finding it means building the list of every provider.
type modelInfoCache struct {
	key   modelInfoKey
	model llm.ModelInfo
	ok    bool
}

type modelInfoKey struct {
	provider, model      string
	settings, generation int
}

// modelInfo returns what the provider reported about the chat's model.
func (c *ChatTab) modelInfo() (llm.ModelInfo, bool) {
	key := modelInfoKey{c.model.Provider, c.model.Model, c.services.SettingsRevision(), c.services.Models.Generation()}
	if c.modelCache == nil || c.modelCache.key != key {
		model, ok := c.findModelInfo()
		c.modelCache = &modelInfoCache{key: key, model: model, ok: ok}
	}
	return c.modelCache.model, c.modelCache.ok
}

func (c *ChatTab) findModelInfo() (llm.ModelInfo, bool) {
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
	app, connect := c.services.App, c.modelClient(def)
	go func() {
		client, err := connect(ctx)
		var checkpoint agent.Checkpoint
		if err == nil {
			cfg.Client = client
			checkpoint, err = agent.Compact(ctx, cfg, history)
		}
		app.Post(func() {
			if err == nil {
				c.handleEvent(agent.Event{Kind: agent.EventCompacted, Text: checkpoint.Summary, KeepMessages: checkpoint.Keep})
			}
			c.finishRun(err)
		})
	}()
	c.changed()
}
