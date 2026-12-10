# GoCode tool permissions

The model receives a permission-aware catalog of the tools currently available
to the chat. GoCode checks the arguments independently before execution. An
explicit Deny setting wins over chat modes, remembered approvals and tool hints.

| Mode | What GoCode allows without an extra prompt |
| --- | --- |
| Ask | In-scope actions permitted by the capability settings |
| Auto-accept edits | The above, plus routine project file creation and targeted edits when Write is not denied |
| Project (default) | Native project writes, including full replacements, unprotected reads and lookups, and shell commands when a project write sandbox is available |
| Read-only | Read tools and permitted network lookups, no writes, commands or external host actions |
| Chat only | No tools |

- Routine reads and `git_inspect` don't need a shell. The Git tool provides
  status, diff, staged diff and recent commits without optional index writes,
  pagers, external diff or text-conversion commands. When the checkout
  configures executable Git filters, use staged diff or log, or review a shell
  call to inspect the worktree.
- `find_tools` checks PATH and common toolchain locations in one read-only
  call. For older prompts that still use `bash`, GoCode also recognizes common
  discovery forms such as `command -v go`, `where.exe go`, `Get-Command go`,
  `go version`, and simple directory listings. It performs those reads itself
  without starting a shell or running the discovered programs. Version probes
  report when only availability could be confirmed. A batch that includes an
  actual command such as a build still follows the normal shell policy.
- Native file mutations use the selected project root. They reject outside
  targets and `.git` metadata. Writes replace the destination entry rather than
  writing through hard links. In other modes, outside reads need review unless
  covered by the read allowlist or tool directories. Protected files are denied.
- Project mode downloads through the built-in downloader to keep writes scoped.
  Downloads require both Network and Write. Ask and Auto-accept edits still
  review full replacements, replace-all, and changes that empty files.
- Opening an app, external MCP calls and browser actions that can change state
  need one-off approval. Built-in browser tab listing, snapshot, inspect and
  wait follow the network policy. They don't grant access to unshared tabs.
- Shell commands show their exact command, shell and starting directory.
  GoCode blocks common destructive or elevated commands. A reusable approval
  covers only the same effective call, project and shell in the chat. Changing
  the command's display label does not invalidate it. Unavailable approval
  interfaces fail closed. In Project mode, repeated identical calls get an
  error so the model can change course without interrupting the user.

On Linux, Project mode probes system-installed Bubblewrap. If it starts and
the project can be audited, GoCode mounts the host filesystem read-only, makes
the project and disposable tool scratch writable, masks protected paths, and
mounts the root `.git` entry read-only. A workspace with pre-existing hard links,
special files or nested mounts is not eligible. Scratch and package caches are
reused during a run. Commands should stay in the foreground because detached
processes do not survive the sandbox command. When Network is set to Never
allow, the confined shell has a private network namespace.

Windows, macOS, and Linux hosts that cannot start the sandbox still need
approval for host shell commands. GoCode never falls back to a host shell
after attempting a sandboxed command. Approved host commands and external
programs run with the account's OS privileges. The Linux backend constrains
filesystem access, not the effects of requests sent to external services.

## What informed these choices

- OpenCode keeps its base prompt short and injects guidance for available tools.
  Its browser plugin gives the model a concrete wait, snapshot, interact and
  resnapshot recipe. GoCode adapts that to its own shared-tab browser bridge.
  The `opencode` skill ships with OpenCode for questions about OpenCode itself.
  Local `.claude` and `.agents` compatibility folders are a separate source of
  skills. [Prompt renderer](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/core/src/session/system-prompt.ts) · [Browser skill](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/plugin-browser/src/skill.ts) · [Built-in skill plugin](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/core/src/plugin/skill.ts) · [Compatibility discovery](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/core/src/config/plugin/skill.ts)
- OpenCode's base agent allows tools by default, with exceptions such as asks
  for `.env` reads. GoCode makes bounded project work similarly quiet without
  treating a default Allow rule as filesystem isolation. [OpenCode agent defaults](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/schema/src/agent.ts)
- Codex separates command decisions from enforcement by an OS sandbox. GoCode
  uses that distinction and its own Linux mount backend. Aider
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
