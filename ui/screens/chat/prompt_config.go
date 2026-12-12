package chat

import (
	"gocode/internal/prompts"
	"gocode/internal/shell"
)

// promptVars snapshots what the system prompt needs.
func (c *ChatTab) promptVars() promptInputs {
	p := c.services.Settings.Prompts
	template := prompts.Or(p.Agent, prompts.DefaultAgentFor(c.model.Model))
	if !c.useTools {
		template = prompts.Or(p.Chat, prompts.DefaultChat())
	}
	return promptInputs{
		template: template, rules: p.CustomRules,
		loadRules: c.useTools && c.services.Settings.Agent.LoadProjectRules,
		vars:      prompts.Vars{WorkDir: c.session.WorkDir, Shell: c.shell()},
	}
}

// systemPrompt builds the prompt; it reads project files, so it runs on
// the run's goroutine.
func (c *ChatTab) systemPrompt(in promptInputs) string {
	return prompts.Build(in.template, in.rules, in.vars, in.loadRules)
}

func (c *ChatTab) shell() string {
	if configured := c.services.Settings.Agent.Shell; configured != "" {
		return configured
	}
	return shell.Default()
}

// readOutputBudget keeps one file read from filling a small context. A
// large-context model gets a whole source file; a small one gets a page
// that still leaves room for the transcript and the reply.
func readOutputBudget(contextWindow int) int {
	const maxRead = 200_000
	if contextWindow <= 0 {
		return maxRead
	}
	return min(maxRead, max(16_000, contextWindow*2))
}
