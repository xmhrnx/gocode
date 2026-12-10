package skills

// GoCode is the built-in self-help skill. The model loads it only when needed.
func GoCode() Skill {
	return Skill{
		Name: "gocode", Source: SourceBuiltin,
		Description: "Answer questions about GoCode itself, including setup, providers, models, project rules, skills, permissions, MCP, the browser extension, and troubleshooting tool calls.",
		inline: `# GoCode

- For source details, check the GoCode README and docs for the version in use. Don't guess menu labels, provider limits or tool arguments. The active tool schemas are the source of truth for this chat.
- Settings → Providers configures API endpoints and credentials. The chat model picker selects the model. Do not ask the user to paste API keys into chat.
- Settings → Prompts controls global prompts. Project instructions come from AGENTS.md and supported compatibility rule files. Nested rules apply only inside their stated folder.
- Settings → Skills lists shipped, installed and shared skills and lets the user disable them by name. The chat also sees skills from its project. A matching description means you can load that skill with the skill tool. A skill cannot enable a disabled tool, grant access or install another harness's plugins.
- Settings → Permissions sets tool and capability policies. Ask before changes is the default composer mode. Full access allows tool calls without asking, including searches outside the project, subject to protected paths and the outside-write check. Always allow applies to the tool for the rest of the chat. Shell commands run with the user's OS permissions.
- Settings → MCP servers manages external tools. An MCP tool appearing in a catalog does not mean it can run without review.
- Settings → Browser enables the local bridge. The GoCode browser extension must be installed and connected. Open its toolbar popup and choose “Open a new tab” or “Share this tab”. Use the current extension for page inspection and screenshots. If no browser tool is offered, don't claim a visual check.
- When troubleshooting, start with the actual error, whether the tool was offered, the permission mode and the selected provider/model. Report evidence and the smallest useful next step. Do not expose credentials or diagnostics the user did not request.`,
	}
}
