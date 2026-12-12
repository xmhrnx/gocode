# OpenCode and GoCode at the model boundary

This records the pre-change audit. See [the implementation and verification notes](harness-verification.md) for what has since changed.

OpenCode source was reviewed at `7cfe71d1c33f861f7819e6d691dc93f15b213f9d`
(December 9, 2026). GoCode refers to the working tree after the earlier harness
fixes, based on `139aa0b9baab879efe33993bb076dc28a832138a`. This is a source audit,
with a captured local GoCode request. It is not a live comparison of model quality
or a claim that every OpenCode release and client has the same tools enabled.

## What a model actually receives

OpenCode first selects the session's agent, model, and effective permissions.
It refreshes MCP tools and prepares a sorted, request-specific catalog. Tools
that are denied for every resource are omitted. A scoped denial does not hide an
otherwise useful tool. For example, a planning agent can still edit an allowed
plan file. The catalog also considers the model. In this revision, newer GPT
models get a patch tool in place of edit and write, while DeepSeek gets edit and
write. That is a real policy difference, not just different wording.

The API request carries ordinary tool definitions (name, description and JSON
input schema), separately from instructions and history. There is no hidden
instruction dump containing every skill or plugin. The default system prompt is
short. It describes the harness's message types and interpolates shell or edit
guidance only for tools actually present. Some model families have a prompt
plugin override or supplement. The inspected transforms cover GPT, Claude,
Trinity and Muse. There is no DeepSeek-specific prompt in that set. The source
does not support the theory that a secret DeepSeek system prompt accounts for
the difference.

OpenCode also has two ways to expose a capability. A tool can be a direct
function definition, or, for tools selected for Code Mode, an entry in a
namespaced catalog behind the `execute` tool. The prompt says which path to
use and how to look up missing definitions when the catalog is partial. The
full Code Mode expansion and persistent REPL are feature-gated. Do not assume
they were enabled in the user's build. The design lesson is to give the model
a small, accurate index even when many plugins are installed.

GoCode also sends named, sorted tool schemas and refreshes live MCP tools at
each step. The gap is that availability and instructions are computed
separately. The advertised catalog filters disabled tool names but does not
filter its whole-tool denials. In Read only, it advertises tools such as
`write_file`, `edit_file` and `bash`, provides a system prompt that mentions
editing, then refuses those calls. Its shell tool description also still says
never to create or change files through the shell, although the updated system
prompt permits normal scaffolders, generators and formatters. The model reads
both instructions. This can waste tool turns or discourage normal scaffolding.

References: [OpenCode catalog selection](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/core/src/session/context.ts), [model tool policy](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/core/src/tool/model-policy.ts), [system prompt renderer](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/core/src/session/system-prompt.ts), [prompt plugins](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/core/src/plugin/optimize.ts), [Code Mode catalog instructions](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/core/src/codemode/instructions.ts). GoCode: `internal/agent/config.go`, `internal/agent/permissions.go`, `ui/screens/chat/agent_config.go`, `internal/tools/shell/bash.go`.

## How it learns the project and uses skills

- **Project instructions.** OpenCode has a baseline for project and configured
  instructions, date, environment, workspace root and current directory. After a
  successful file read, it can add nearby `AGENTS.md` (with `CLAUDE.md` as a
  fallback) as durable, scoped harness instructions. A changed directory or
  instruction source can produce a delta rather than silently changing the
  entire prompt. GoCode reads the workdir's `AGENTS.md`, `CLAUDE.md` and
  `.gocode/rules.md` once per run. Reading a file deeper in the repo does not
  surface its local instructions.
- **Skills.** Both advertise compact summaries and load the body on demand.
  OpenCode advertises permitted, auto-invocable skills as IDs, names and
  descriptions. A direct user invocation can inject the same `<skill_content>`
  block that the tool returns, and the model is told not to load it twice.
  Catalog updates can replace, add or remove entries during a session.
  OpenCode supports `.agents/skills` and `.claude/skills` compatibility.
  GoCode looks in the user and plugin directories, then project
  `.claude/skills` and `.gocode/skills`. It does not look in
  `.agents/skills`. The prompt inventory is built for the run, while a call to
  `skill` discovers the current files again, so those inventories can disagree.
- **Plugins.** OpenCode plugins can register tools, agents and skills. Typed
  hooks can reshape the context, schemas, generation settings, tool inputs or
  results, retry policy, and some provider transport options. The model only
  sees the resulting request or tool output, not the plugin code. GoCode
  plugins provide skills, MCP servers, managed services and an optional API
  proxy, and can replace compaction. That is a narrower contract. It does not
  provide comparable hooks around the in-process chat turn.

References: [nested instruction discovery](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/core/src/session/instructions.ts), [skill catalog](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/core/src/skill/instructions.ts), [skill config sources](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/core/src/config/plugin/skill.ts), [plugin API](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/plugin/src/README.md). GoCode: `internal/prompts/build.go`, `internal/skills/discover.go`, `ui/screens/chat/tool_registry.go`, `internal/settings/plugins.go`.

## How the loop operates

1. **Before the model call**, OpenCode estimates the request, including
   instructions, schemas and recent messages and results. It chooses an output
   budget from the model catalog and remaining context. The fallback for a
   missing output limit is 32,000 and the request cap is 256,000 in this
   revision, with headroom applied when context size is known. It can compact
   before dispatch and precompute a summary in the background. GoCode defaults
   to an unset explicit output limit on Chat Completions and has no output limit
   in its `ModelInfo`. Its proactive compaction threshold uses the last
   provider-reported **input**, excluding the newest output and tool results
   until they are sent. Both clients can recover some context overflows, but
   they do not start the same turn with the same token budget.
2. **During the reply**, OpenCode can start a local tool after the adapter
   emits a complete tool-call event, in a separate execution fiber. It keeps
   consuming the model stream and settles the calls before the next request.
   It repairs certain unambiguous schema mismatches before validation, such as
   a numeric string for an integer, and may explain a repaired tool alias.
   GoCode's OpenAI adapter accumulates calls through stream finish. Its agent
   then executes the entire batch serially. The built-ins decode arguments
   individually. A malformed number or a stale name normally costs a model
   correction. Both runtimes enforce permissions when executing. OpenCode's
   project file writer can invoke a configured formatter after a write and
   return the resulting diff. The inspected revision has LSP diagnostics
   marked TODO in this path, so I am not attributing an advantage to automatic
   LSP feedback.
3. **At the boundary**, OpenCode records tool outcomes and finish reasons,
   admits queued input and can wake for background shell or subagent results.
   A step limit produces a final, text-only handoff with tools off. GoCode has
   queue steering and keeps tool call/results paired. It now also recovers
   output truncation. Its current shell kills timed-out commands, a
   `task` call blocks until the child reports, and its step limit emits a UI
   notice without asking the model for a handoff. Seeing ordinary text with no
   tool calls can end either runner. OpenCode does not universally verify
   that the user's acceptance criteria were met.
4. **Permissions change the practical workflow.** OpenCode's base Build policy
   is broadly allow unless scoped rules, configuration, or the host narrow it.
   GoCode starts fresh tabs in Ask mode, where reads are allowed and edits,
   command execution and network use ask by default. A new app can incur
   separate prompts for scaffolding, individual writes, a build, and a dev
   server. This is a plausible contributor to the perceived gap. It is not a
   reason to make GoCode's default Full access or to change a denial into
   approval.

References: [request and output budget](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/core/src/session/model-request.ts), [step execution](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/core/src/session/runner/step.ts), [runner boundaries](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/core/src/session/runner/llm.ts), [input repair](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/core/src/plugin/tool-input-repair.ts), [default agent policy](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/schema/src/agent.ts). GoCode: `internal/agent/run.go`, `internal/agent/tool_calls.go`, `internal/agent/task_run.go`, `internal/llm/openai/finish.go`, `internal/settings/defaults.go`.

## The gap most relevant to building an app

The OpenCode browser plugin, when present and attached to the session, exposes
both browser tools and a browser skill. The skill teaches a concrete verification
sequence: open the page, wait, check console errors, inspect the accessibility
tree, exercise an interaction, take a fresh snapshot, and capture a screenshot
when the result is visual. It also offers network diagnostics. Tool result
attachments can reach compatible models as media. Large textual tool results
can include a reference to the saved full output.

GoCode has an extension with text snapshots, input and JavaScript evaluation.
It does not expose a screenshot action in that tool. Its MCP adapter lowers
image and audio content to text placeholders, even though the model layer
understands user-supplied images. An MCP screenshot tool can therefore run
successfully while the model sees only a description such as
`[image: image/png, 54 KB]`. That is a materially different feedback loop for
layout, typography, visual hierarchy and responsive behavior. Whether it
explains the user's past runs depends on which browser tools and model
modalities were available in those runs.

References: [browser attachment gating](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/plugin-browser/src/connection.ts), [browser skill](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/plugin-browser/src/skill.ts), [MCP media and resources](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/core/src/tool/mcp.ts), [saved tool output](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/core/src/tool-output.ts). GoCode: `internal/browser/tool.go`, `internal/mcp/content.go`.

## What I would implement next

1. **Build a single request snapshot for instructions, permissions and
   tools.** Advertise what is reachable in the active mode, keep approval-time
   enforcement, render conditional tool guidance, and remove the scaffolding
   contradiction. Discover nested project instructions and recognize
   `.agents/skills`. Include a local, opt-in inspector for the tool list,
   rules, token budget and finish reason, without logging keys or private
   content by default.
2. **Close the build-and-inspect loop.** Offer a short browser verification
   skill when its tools are connected. Carry bounded screenshots and selected
   structured results through to capable models. For text-only models, make
   the snapshot, console and interaction results useful on their own.
3. **Give the runner usable limits and feedback.** Add catalog-backed reply
   budgets with provider-compatible overrides, estimate new results before
   dispatch, and measure permission waits separately from inference. Start
   bounded parallel reads and searches where they are independent and already
   authorized. Keep dependent calls, mutations and approval dialogs ordered.
   Add narrowly scoped argument repair and recoverable large outputs before
   considering a general plugin host or optional Code Mode parity.

For a fair harness comparison, hold the endpoint, exact model ID, reasoning
and output budget, starting project, prompt, approval policy and browser
capabilities fixed. Score the artifact against a small set of observable UI and
behavior checks. Record permission waits, rounds to first edit, tool mistakes,
context before the first response, and whether the main workflow was exercised.
That separates model behavior from a harness that simply gave it less to work
with or less opportunity to check the result.

## Local confirmation

An isolated Go test fixture captured the real GoCode Chat Completions request
using an in-memory HTTP transport. It confirmed that Read only still advertised
`bash`, `edit_file` and `write_file`, even though the write permission check
denied the same action. It also confirmed the absence of both output-limit
fields with the default configuration, the presence of root instructions but
not nested instructions, and that the same skill was found after moving it
from `.agents/skills` to `.gocode/skills`. No provider account or real tool
execution was needed. This audit added documentation only.
