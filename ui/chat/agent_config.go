package chat

import (
	"path/filepath"
	"slices"

	"gocode/internal/agent"
	"gocode/internal/browser"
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
	if model, ok := c.modelInfo(); ok {
		run.ModelMaxTokens = model.MaxOutputTokens
		run.TextOnlyToolResults = model.ImageInput != nil && !*model.ImageInput
	}
	if c.useTools {
		run.ToolGuidance = prompts.ToolGuidance
		run.LoadProjectRules = cfg.LoadProjectRules
		disabled := slices.Clone(cfg.DisabledTools)
		c.registry = c.toolRegistry()
		run.Tools = c.registry
		mcpTools := c.services.MCP.Tools
		bridge, browserEnabled := c.services.Browser, c.services.Settings.Browser.Enabled
		listSkills := c.skillLister()
		env := run.Env
		browserSkill := !slices.Contains(c.services.Settings.Skills.Disabled, skills.BrowserVerificationName)
		permissions := c.perms
		run.LiveTools = func() []tools.Tool {
			live := slices.Clone(mcpTools())
			inspect := false
			if browserEnabled && bridge != nil && !slices.Contains(disabled, browser.ToolName) {
				tool := browser.Tool{Bridge: bridge}
				if status := bridge.Status(); status.Connected && permissions.Offers(tool) {
					live = append(live, tool)
					inspect = status.Inspection
				}
			}
			if !slices.Contains(disabled, "skill") {
				available := skills.Readable(listSkills(), env)
				if inspect && browserSkill && !slices.ContainsFunc(available, func(skill skills.Skill) bool {
					return skill.Name == skills.BrowserVerificationName
				}) {
					available = append(available, skills.BrowserVerification())
				}
				if len(available) != 0 {
					live = append(live, skills.NewCatalogTool(available))
				}
			}
			return live
		}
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
