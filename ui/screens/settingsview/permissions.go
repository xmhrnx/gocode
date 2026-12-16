package settingsview

import (
	"gocode/internal/agent"
	"gocode/internal/browser"
	"gocode/internal/computer"
	"gocode/internal/settings"
	"gocode/internal/tools"
	"gocode/ui/core"

	"gocode/internal/toolset"
)

var policies = []option[settings.Policy]{
	{settings.PolicyAsk, "Ask every time"},
	{settings.PolicyAllow, "Allow"},
	{settings.PolicyDeny, "Never allow"},
}

func permissionEntries(s *core.Services) []entry {
	a := &s.Settings.Agent
	entries := []entry{
		{title: "Reading files", description: "Reading, listing and searching unprotected files, including outside the project.",
			keywords: "read permission access", control: choice(s, &a.ReadPolicy, policies)},
		{title: "Changing files", description: "Creating and editing files. You see a diff before approving.",
			keywords: "write edit permission access", control: choice(s, &a.WritePolicy, policies)},
		{title: "Running commands", description: "Running shell commands, tests and builds.",
			keywords: "bash shell execute permission access", control: choice(s, &a.ExecutePolicy, policies)},
		{title: "Fetching web pages", description: "Downloading pages and documentation from the internet.",
			keywords: "web fetch network internet permission", control: choice(s, &a.NetworkPolicy, policies)},
		{title: "Protected paths", description: "Folders and files the agent may never touch, in any mode, one per line. ~ is your home folder.",
			keywords: "protected blocked forbidden paths folders private system files secrets keys deny", wide: true,
			control: pathListEditor(s, &a.ProtectedPaths, tools.DefaultProtectedPaths())},
		{title: "Allowed paths", description: "Folders inside protected paths the agent may use anyway, one per line: by default GoCode's skills and plugins, whose instructions point at their own files. Reading them never asks; like everything outside the project, they can't be changed.",
			keywords: "allowed whitelist exceptions paths folders protected skills plugins references", wide: true,
			control: pathListEditor(s, &a.AllowedPaths, tools.DefaultAllowedPaths())},
		{title: "Tool folders", description: "Where compilers, SDKs and other tools are installed, one per line. The agent may look in them and run what they hold without asking, in any mode, even where they're protected, so it can find the tools a task needs; changing them is never allowed. The folders on your PATH are included too.",
			keywords: "tools toolchain compilers sdk path find installed program files usr local homebrew go node python", wide: true,
			control: pathListEditor(s, &a.ToolPaths, tools.DefaultToolPaths())},
	}
	for _, spec := range append(toolset.Default().Specs(nil), browser.ResearchTool{}.Spec(), computer.Tool{}.Spec(), agent.TaskSpec()) {
		entries = append(entries, entry{
			title: "Tool: " + spec.Name, description: firstSentence(spec.Description),
			keywords: "tool enable disable " + spec.Name, control: toolSwitch(s, spec.Name),
		})
	}
	return entries
}
