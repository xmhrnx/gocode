package chat

import (
	"path/filepath"
	"slices"

	"gocode/internal/agent"
	"gocode/internal/browser"
	"gocode/internal/computer"
	"gocode/internal/plugins"
	"gocode/internal/prompts"
	"gocode/internal/skills"
	"gocode/internal/tools"
	filetools "gocode/internal/tools/files"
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
			ReadOutputBytes:       readOutputBudget(c.contextWindow()),
			ReadFiles:             c.readFiles,
			ReadTimes:             c.readTimes,
			Diagnose:              filetools.DiagnoseFile,
			SessionsDir:           c.services.Sessions.Dir,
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
		permissions, desktop, textOnly := c.perms, c.computer, run.TextOnlyToolResults
		run.LiveTools = func() []tools.Tool {
			live := slices.Clone(mcpTools())
			if tool, ok := desktop.Tool(); ok && !textOnly && !slices.Contains(disabled, computer.ToolName) && permissions.Offers(tool) {
				live = append(live, tool)
			}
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
