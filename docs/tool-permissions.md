# GoCode tool permissions

Select **Full access** in the composer to search, browse tool installations,
run commands, and edit project files without per-call prompts. Native reads,
including searches outside the project, are allowed by default even in
**Ask before changes**. In that mode the command, network and edit settings
control when GoCode asks for approval.

| Mode | What GoCode allows without an extra prompt |
| --- | --- |
| Ask before changes (default) | Actions allowed by the four capability settings |
| Auto-accept edits | The above, plus edits inside the project |
| Full access | All available tools, including outside reads and shell commands, subject to path checks |
| Read-only | Reads and configured network tools that do not write files |
| Chat only | No GoCode tools |

**Always allow** applies to the tool for the rest of the chat, not just the
current arguments. An unchanged tool call repeated three times in a row
can still ask for confirmation. Protected paths and recognized outside
writes are checked before applying the chat mode or a remembered approval.
GoCode runs shell commands with your OS permissions. Its path checks on
shell commands are not an OS sandbox.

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
with the endpoint's listing or the bundled text-token prices for the exact
built-in provider and model. Cache categories and context tiers are included
when available. An estimate does not include all modality, tool, subscription
or time-dependent pricing. Missing usage or pricing stays unknown rather than
becoming a zero. The label counts model requests, including chat titles,
sub-agents and compaction. It doesn't count bills from unrelated external tools.

The snapshot can be refreshed with `python3 scripts/update-model-prices.py /path/to/models.dev`.
[OpenCode cost calculation](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/core/src/session/usage.ts) · [models.dev source snapshot](https://github.com/anomalyco/models.dev/tree/839f916138b013b1b1d91050ede9190e11331275)
