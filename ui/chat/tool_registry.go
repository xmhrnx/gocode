package chat

import (
	"errors"
	"fmt"
	"slices"

	"gocode/internal/browser"
	"gocode/internal/integrations"
	"gocode/internal/secrets"
	"gocode/internal/plugins"
	"gocode/internal/skills"
	"gocode/internal/tools"
	"gocode/internal/websearch"
)

// toolRegistry returns the tools for a run: the built-in ones, web search
// when a service is set up, the browser when its bridge is on, the skill
// loader and the app opener. MCP servers' tools are added at every step
// (liveTools), as apps the agent opens bring theirs.
func (c *ChatTab) toolRegistry() *tools.Registry {
	all := append(c.builtinTools(), skills.NewTool(c.skillLister()))
	if search, ok := c.webSearchTool(); ok {
		all = append(all, search)
	}
	if c.services.Settings.Browser.Enabled {
		all = append(all, browser.Tool{Bridge: c.services.Browser})
	}
	if open, ok := c.openAppTool(); ok {
		all = append(all, open)
	}
	return tools.NewRegistry(all...)
}

// webSearchTool returns the web_search tool for the service set in
// Settings → Web search, if one is.
func (c *ChatTab) webSearchTool() (tools.Tool, bool) {
	cfg := c.services.Settings.WebSearch
	if cfg.Service == "" {
		return nil, false
	}
	keys, client := c.services.Keys, c.services.HTTP
	searcher := websearch.Lazy(func() (websearch.Searcher, error) {
		key := ""
		if websearch.NeedsKey(cfg.Service) {
			var err error
			if key, err = keys.Get(websearch.KeyName(cfg.Service)); err != nil && !errors.Is(err, secrets.ErrNotFound) {
				return nil, fmt.Errorf("couldn't read the search key: %w", err)
			}
		}
		return websearch.New(websearch.Config{Service: cfg.Service, Key: key, URL: cfg.SearXNGURL, Client: client})
	})
	return tools.WebSearch{Searcher: searcher, Results: cfg.Results}, true
}

// skillLister returns a function listing the enabled skills for this
// chat's folder. It reads the disk, so it runs on the run's goroutine.
func (c *ChatTab) skillLister() func() []skills.Skill {
	userDir, workDir := c.services.SkillsDir, c.session.WorkDir
	pluginDirs := plugins.SkillDirs(plugins.Active(c.services.Settings.Plugins))
	disabled := slices.Clone(c.services.Settings.Skills.Disabled)
	return func() []skills.Skill {
		found, _ := skills.Discover(userDir, workDir, pluginDirs...) // broken skills are shown in Settings → Skills
		return skills.Enabled(found, disabled)
	}
}

// builtinTools are the built-in tools, with downloads handed to
// GoDownload when it can take them.
func (c *ChatTab) builtinTools() []tools.Tool {
	builtin := tools.Builtin()
	services := c.services
	allowed := !slices.Contains(services.Settings.Integrations.Disabled, "godownload") // read here, on the UI goroutine
	for i, t := range builtin {
		if _, ok := t.(tools.DownloadFile); ok {
			builtin[i] = tools.DownloadFile{Via: integrations.GoDownload{Runner: services.Apps, Tools: services.MCP.Tools,
				Allowed: func() bool { return allowed }}}
		}
	}
	return builtin
}
