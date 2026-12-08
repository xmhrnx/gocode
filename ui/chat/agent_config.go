package chat

import (
	"path/filepath"
	"slices"

	"gocode/internal/agent"
	"gocode/internal/plugins"
	"gocode/internal/prompts"
	"gocode/internal/shell"
	"gocode/internal/skills"
	"gocode/internal/tools"
)

type promptInputs struct {
	template, rules string
	loadRules       bool
	vars            prompts.Vars
	skills          func() []skills.Skill
	useSkills       bool
}

// agentConfig snapshots the settings for a run; it is called on the UI
// goroutine so the run never reads settings the user is changing.
func (c *ChatTab) agentConfig() agent.Config {
	cfg := c.services.Settings.Agent
	run := agent.Config{
		Model: c.model.Model, Permissions: c.perms, Ask: c.ask,
		MaxSteps: cfg.MaxSteps, MaxTokens: cfg.MaxOutputTokens,
		ReasoningEffort: c.requestEffort(), MaxRetries: c.services.Settings.Network.MaxRetries,
		WebSearch:      c.services.Settings.WebSearch.ProviderSearch,
		ContextWindow:  c.contextWindow(),
		Inbox:          c.queue.drain,
		SubagentPrompt: prompts.DefaultSubagent(),
		CompactPrompt:  prompts.Or(c.services.Settings.Prompts.Compact, prompts.DefaultCompact()),
		Env: tools.Env{
			WorkDir: c.session.WorkDir, Shell: c.shell(),
			// GoCode's own folder, which holds the API keys, is protected
			// wherever it is, whatever the list says; its skills and
			// plugins stay readable.
			Protected:             append(tools.ExpandPaths(cfg.ProtectedPaths), filepath.Dir(c.services.SkillsDir)),
			Allowed:               append(tools.ExpandPaths(cfg.AllowedPaths), c.services.SkillsDir, c.services.PluginsDir),
			Tools:                 append(tools.ExpandPaths(cfg.ToolPaths), tools.PathDirs()...),
			CommandTimeoutSeconds: cfg.CommandTimeoutSeconds,
			MaxOutputBytes:        cfg.MaxToolOutputKB * 1024,
			Todos: func(todos []tools.Todo) {
				c.services.App.Post(func() { c.setTodos(todos) })
			},
		},
	}
	if cfg.AutoCompact && !plugins.ReplacesCompaction(plugins.Active(c.services.Settings.Plugins)) {
		run.CompactAtPercent = cfg.CompactAtPercent
	}
	if cfg.UseTemperature {
		temperature := cfg.Temperature
		run.Temperature = &temperature
	}
	if c.useTools {
		disabled := slices.Clone(cfg.DisabledTools)
		c.registry = c.toolRegistry()
		run.Tools = c.registry
		run.LiveTools = c.services.MCP.Tools
		run.ToolEnabled = func(t tools.Tool) bool { return !slices.Contains(disabled, t.Spec().Name) }
		run.Subagents = !slices.Contains(disabled, agent.TaskToolName)
	}
	return run
}

// promptVars snapshots what the system prompt needs.
func (c *ChatTab) promptVars() promptInputs {
	p := c.services.Settings.Prompts
	template := prompts.Or(p.Agent, prompts.DefaultAgent())
	if !c.useTools {
		template = prompts.Or(p.Chat, prompts.DefaultChat())
	}
	return promptInputs{
		template: template, rules: p.CustomRules,
		loadRules: c.useTools && c.services.Settings.Agent.LoadProjectRules,
		vars:      prompts.Vars{WorkDir: c.session.WorkDir, Shell: c.shell()},
		skills:    c.skillLister(),
		useSkills: c.useTools,
	}
}

// systemPrompt builds the prompt; it reads project files, so it runs on
// the run's goroutine.
func (c *ChatTab) systemPrompt(in promptInputs) string {
	prompt := prompts.Build(in.template, in.rules, in.vars, in.loadRules)
	if section := skills.PromptSection(in.skills()); in.useSkills && section != "" {
		prompt += "\n\n" + section
	}
	return prompt
}

func (c *ChatTab) shell() string {
	if configured := c.services.Settings.Agent.Shell; configured != "" {
		return configured
	}
	return shell.Default()
}
