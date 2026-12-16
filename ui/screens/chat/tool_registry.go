package chat

import (
	"errors"
	"fmt"
	"slices"

	"gocode/internal/browser"
	"gocode/internal/integrations"
	"gocode/internal/plugins"
	"gocode/internal/secrets"
	"gocode/internal/skills"
	"gocode/internal/tools"
	webtools "gocode/internal/tools/web"
	"gocode/internal/websearch"

	filetools "gocode/internal/tools/files"
	"gocode/internal/toolset"
)

// toolRegistry returns the fixed tools for a run. Skills, the connected
// browser and MCP tools are added to each request by LiveTools.
func (c *ChatTab) toolRegistry() *tools.Registry {
	all := c.builtinTools()
	if show := c.services.ShowBrowser; show != nil {
		all = append(all, browser.ResearchTool{Show: show, Evaluate: c.services.EvaluateBrowser})
	}
	if search, ok := c.webSearchTool(); ok {
		all = append(all, search)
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
	return webtools.WebSearch{Searcher: searcher, Results: cfg.Results}, true
}

// skillLister returns a function listing the enabled skills for this
// chat's folder. It reads the disk, so it runs on the run's goroutine.
func (c *ChatTab) skillLister() func() []skills.Skill {
	userDir, workDir := c.services.SkillsDir, c.session.WorkDir
	pluginDirs := plugins.SkillDirs(plugins.Active(c.services.Settings.Plugins))
	disabled := slices.Clone(c.services.Settings.Skills.Disabled)
	return func() []skills.Skill {
		found, _ := skills.DiscoverLocal(userDir, workDir, pluginDirs...) // broken skills are shown in Settings → Skills
		return skills.Enabled(found, disabled)
	}
}

// builtinTools are the built-in tools, with downloads handed to
// GoDownload when it can take them.
func (c *ChatTab) builtinTools() []tools.Tool {
	builtin := toolset.Builtin()
	services := c.services
	allowed := !slices.Contains(services.Settings.Integrations.Disabled, "godownload") // read here, on the UI goroutine
	for i, t := range builtin {
		if _, ok := t.(filetools.DownloadFile); ok {
			builtin[i] = filetools.DownloadFile{Via: integrations.GoDownload{Runner: services.Apps, Tools: services.MCP.Tools,
				Allowed: func() bool { return allowed }}}
		}
	}
	return builtin
}
