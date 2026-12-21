# GoCode tool permissions

New chats start in **Full access**: searches, tool installations, project
edits and shell commands run without per-call prompts, subject to protected
paths and checks on writes outside the project. Select **Ask before changes**
in the composer to review each action; the command, network and edit settings
then control when GoCode asks for approval.

| Mode | What GoCode allows without an extra prompt |
| --- | --- |
| Ask before changes | Actions allowed by the four capability settings |
| Auto-accept edits | The above, plus edits inside the project |
| Full access (default) | All available tools, including outside reads and shell commands, subject to path checks |
| Read-only | Reads and configured network tools that do not write files |
| Chat only | No GoCode tools |

**Always allow** applies to the tool for the rest of the chat, not just the
current arguments. An unchanged tool call repeated three times in a row
can still ask for confirmation. Protected paths and recognized outside
writes are checked before applying the chat mode or a remembered approval.
Commands may write inside the project and to direct children of the system
temporary folder; other outside writes are denied. GoCode runs shell
commands with your OS permissions. Its path checks on shell commands are
not an OS sandbox.

Use `find_tools` to check PATH and common toolchain locations without
starting a shell. GoCode can also answer common discovery commands using
native reads after applying the usual shell permission policy. `git_inspect`
can check status, diffs and recent commits without asking to run a shell.

## What informed these choices

- OpenCode keeps its base prompt short and injects guidance for available tools.
  Its browser plugin gives the model a concrete wait, snapshot, interact and
  resnapshot recipe. GoCode adapts that to its own shared-tab browser bridge.
  The `opencode` skill ships with OpenCode for questions about OpenCode itself.
  Local `.claude` and `.agents` compatibility folders are a separate source of
  skills. [Prompt renderer](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/core/src/session/system-prompt.ts) · [Browser skill](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/plugin-browser/src/skill.ts) · [Built-in skill plugin](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/core/src/plugin/skill.ts) · [Compatibility discovery](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/core/src/config/plugin/skill.ts)
## Chat cost

The chat corner prefers the charge reported by the provider, including an
explicit zero. When GoCode receives token usage but no charge, it can estimate
with the endpoint's listing or models.dev text-token prices for the
exact provider and model. Custom entries use the catalog when their API URL
and protocol identify a provider. Estimates include available cache rates
and context tiers. For cache writes with multiple TTL prices and a single
usage count, GoCode uses the first published rate. Provider-reported charges can
account for additional modalities, tools, subscriptions, and time-dependent
rates. Missing usage or pricing appears as unavailable. The label tracks model
requests in the chat, including chat titles, sub-agents, and compaction.

The desktop app checks the public [models.dev catalog](https://models.dev/api.json)
in the background every five minutes. It reuses cached prices across restarts
and falls back to bundled rates for missing entries. Each request uses the
rates available when it starts, with a second lookup at completion if pricing
was missing. Refreshes leave recorded chat totals intact.

Maintainers can refresh the bundled fallback with `python3 scripts/update-model-prices.py /path/to/models.dev`.
[OpenCode cost calculation](https://github.com/anomalyco/opencode/blob/d7bf439309c52ae005b3a88e211ed4da4aea0773/packages/core/src/session/usage.ts) · [models.dev source snapshot](https://github.com/anomalyco/models.dev/tree/b1ab34cc41fa51f8232c772bdc8f94cee89c24a4)
