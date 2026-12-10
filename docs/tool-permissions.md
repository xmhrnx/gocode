# GoCode tool permissions

The model receives a permission-aware catalog of the tools currently available
to the chat. GoCode checks the arguments independently before execution. An
explicit Deny setting wins over chat modes, remembered approvals and tool hints.

| Mode | What GoCode allows without an extra prompt |
| --- | --- |
| Ask | In-scope actions permitted by the capability settings |
| Auto-accept edits | The above, plus routine project file creation and targeted edits when Write is not denied |
| Fewer prompts | Routine in-scope actions unless explicitly denied |
| Read-only | Read tools and permitted network lookups, no writes, commands or external host actions |
| Chat only | No tools |

- Routine reads and `git_inspect` don't need a shell. The Git tool provides
  status, diff, staged diff and recent commits without optional index writes,
  pagers, external diff or text-conversion commands. When the checkout
  configures executable Git filters, use staged diff or log, or review a shell
  call to inspect the worktree.
- Native file mutations use the selected project root. They reject outside
  targets and `.git` metadata. Writes replace the destination entry rather than
  writing through hard links. Outside reads need review unless covered by the
  configured read allowlist or tool directories, and protected files are denied.
- A full replacement of an existing file, replace-all edits, and edits that
  empty a file need one-off approval. Downloads require both Network and Write.
- Opening an app, external MCP calls and browser actions that can change state
  need one-off approval. Built-in browser tab listing, snapshot, inspect and
  wait follow the network policy. They don't grant access to unshared tabs.
- Shell commands show their exact command, shell and starting directory.
  GoCode blocks common destructive or elevated commands. A reusable approval
  covers only the same tool, argument payload, project and shell in the chat.
  Unavailable approval interfaces fail closed.

GoCode **does not OS-sandbox approved shell commands or external programs**.
The command review and blocklist can prevent common mistakes, but an approved
build, package script or MCP tool can still exercise the account's OS privileges.
Use a separate restricted environment if that boundary is needed. Native
project edits can also be incorrect. Keep source in version control.

## What informed these choices

- OpenCode keeps its base prompt short and injects guidance for available tools.
  Its browser plugin gives the model a concrete wait, snapshot, interact and
  resnapshot recipe. GoCode adapts that to its own shared-tab browser bridge.
  The `opencode` skill ships with OpenCode for questions about OpenCode itself.
  Local `.claude` and `.agents` compatibility folders are a separate source of
  skills. [Prompt renderer](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/core/src/session/system-prompt.ts) · [Browser skill](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/plugin-browser/src/skill.ts) · [Built-in skill plugin](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/core/src/plugin/skill.ts) · [Compatibility discovery](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/core/src/config/plugin/skill.ts)
- Codex separates command decisions from enforcement by an OS sandbox. The
  GoCode approval changes adopt the distinction, not Codex's sandbox. Aider
  checks new edit targets and preserves user work with Git checkpoints. GoCode
  narrows permissions at the call and project boundary without making
  unsolicited commits. [Codex execution policy](https://github.com/openai/codex/blob/bd88bcfa05eedaa3adcfa3cf2ca6805218f5e7cb/codex-rs/execpolicy/README.md) · [Codex Linux sandbox](https://github.com/openai/codex/blob/bd88bcfa05eedaa3adcfa3cf2ca6805218f5e7cb/codex-rs/linux-sandbox/README.md) · [Aider edit checks](https://github.com/Aider-AI/aider/blob/5dc9490bb35f9729ef2c95d00a19ccd30c26339c/aider/coders/base_coder.py)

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
