# GoCode

A native coding agent for the desktop. It's written in Go with
[Giode](https://github.com/xmhrnx/giode) on Gio. The main interface is drawn to
the GPU. The browser panel loads the system webview when a page is opened.

## Features

- **Tabs** in a custom title bar: agent chats and settings.
  Drag tabs to reorder them, right-click one to close or move it, or move the
  current tab with Ctrl/⌘+Shift+Page Up / Page Down.
- **Agent loop**: the model streams a reply, calls tools, sees their results and
  continues until the task is done. There is no step limit by default. A run
  that repeats the same tool call 3 times in a row pauses for approval.
  Failed requests are retried with backoff. Esc stops a run, and the agent's
  plan shows above the composer.
- **Messages while it works**: send messages while the agent is running.
  They're queued and reach the model at its next step, with no need to stop
  it first.
- **Project folders**: open a folder for a chat, or just start typing: a chat
  without one gets its own folder in `~/GoCode` (Settings → General →
  Projects folder), named after its first message.
- **Tabs reopen** where you left off: chats and settings
  (Settings → General).
- **Shell**: the agent's commands run in `$SHELL`. On Windows they run in Git Bash when
  it's installed, then PowerShell 7, then Windows PowerShell. The model is
  told which shell it has.
- **Sub-agents**: the `task` tool hands a self-contained job (a broad search,
  a review, an investigation) to a sub-agent with a fresh context and the same
  tools and permissions. Only its report reaches the main conversation, which
  keeps that conversation's context small. Its steps show live in the task's
  card. It can be switched off in Settings → Permissions.
- **Context compaction**: when the conversation nears the model's context
  window, or the provider rejects it as too long, GoCode summarizes it and
  carries on. The transcript stays visible, the header shows how full the
  context is, and a button compacts on demand.
- **MCP servers**: tools from Model Context Protocol servers, run as a program
  (stdio) or reached at a URL (Streamable HTTP). Add them in Settings → MCP
  servers.
- **Skills**: Agent Skills folders, each with a `SKILL.md`. Install them from a
  folder, a `.zip`, a GitHub repository or a zip URL. GoCode discovers project
  and shared local skills, and ships a `gocode` self-help skill. The agent sees
  each skill's name and description and loads the full skill on demand.
- **Prompt templates**: save reusable prompts as `.gocode/prompts/*.md` (or in
  `~/.config/gocode/prompts`), then type `/name arguments` in the composer.
  `$ARGUMENTS` is replaced with the text after the command; an optional
  `--- description: ... ---` header describes it.
- **Memory**: the agent saves short, durable project facts (commands,
  conventions, gotchas) in `.gocode/MEMORY.md`. They are added to later
  prompts and can be reviewed or removed with the `memory` tool. Secrets are
  rejected.
- **Session search**: the `session_search` tool searches earlier chats on the
  computer for a decision, command or file, and returns the matching chat and
  an excerpt, so the agent can recall past work without loading a transcript.
- **Tools**: `read_file`, `write_file`, `edit_file` (exact replacement with a
  diff), `list_dir`, `glob`, `grep`, `find_tools` (installed CLI discovery),
  `git_inspect`, `bash` (with timeout and process-group
  kill), `web_fetch`, `web_search`, `download_file`, `memory`,
  `session_search`, `lsp` (gopls definition/references/implementation/hover)
  and `todo_write`.
- **In-app browser**. The agent can search DuckDuckGo, read the live page,
  follow links and fill fields in a panel beside the chat. Open the panel from the globe in the title bar. The toolbar
  has back, forward, and a button to open the current page in your default
  browser. Linux needs X11 or XWayland and WebKitGTK 4.1
  (`libwebkit2gtk-4.1-0` on Debian or Ubuntu). Windows uses the WebView2 Runtime.
- **Desktop control**. Click **Desktop off** in a chat header to let the model
  see the desktop and use the mouse and keyboard. This needs a model with
  image input. Screenshots are sent to the model and saved in the chat. Control starts off in each chat and only one
  chat can hold it at a time. Turn it off in the header, use the title-bar
  stop button, or stop the run to revoke it. macOS requires Screen Recording
  and Accessibility access. On Linux, control covers X11 and XWayland
  windows. Typing replaces the Linux clipboard with the text it pastes.
- **Browser extension**: the `browser` tool drives your browser through the GoCode
  extension in `browser-extension/` (Chrome, Edge and other Chromium
  browsers). Click its toolbar button to open a new tab for the agent or share
  the one you're on; the agent can only use tabs you share and tabs it opens.
  It reads pages as text with numbered elements, then clicks, types, selects,
  scrolls, navigates and runs JavaScript. The app listens on 127.0.0.1 for
  browser extensions only (Settings → Browser).
- **Web search**: the `web_search` tool uses Brave Search, Tavily, Exa or your
  own SearXNG (Settings → Web search). Anthropic, Gemini 3 and OpenRouter
  models can use their provider's own search instead, and the MCP server
  form has presets for the Brave, Tavily and Exa MCP servers.
- **Permissions**: approval cards show the actual shell command or edit diff.
  **Always allow** remembers the tool for the rest of the chat. **Full access**
  allows project edits and shell commands without per-call prompts, subject to
  protected paths and checks on writes outside the project. It is the default
  for new chats; switch to **Ask before changes** for a review on every action.
  [Tool permissions and limits](docs/tool-permissions.md)
- **Chat cost**: the upper-right header tracks model API spend for the chat.
  It uses provider-reported charges when available and estimates other calls
  from published text-token prices. GoCode checks models.dev every five
  minutes and caches prices for offline use. A `+` marks a partial total.
- **Providers**: 218 built-in, plus any custom endpoint. Settings → Providers
  groups them into labs, hosts, local servers and custom ones, and searches
  them all. Besides the ones below, 184 come from the models.dev directory
  (`internal/providers/directory.json`).
  - Native APIs: Anthropic Messages, Google Gemini.
  - OpenAI-compatible: OpenAI, xAI, DeepSeek, Mistral, Moonshot, Z.ai, Qwen,
    MiniMax, Cohere, OpenRouter, Groq, Together, Fireworks, Cerebras, DeepInfra,
    Hugging Face, Nebius, SambaNova, Novita, NVIDIA, Perplexity, Azure OpenAI,
    Bedrock and Ollama Cloud.
  - Local servers: LM Studio, Ollama, llama.cpp, vLLM, Jan, LocalAI, KoboldCpp
    and text-generation-webui.
  - Custom providers can speak any of the three API styles.
- **Model picker** on every chat (Ctrl/⌘+K): recent models and the connected
  providers. Each provider opens its own searchable model list. Models you
  don't use can be hidden in Settings → Models.
- **Attachments**: files and images through the paperclip button, by dropping
  them on the window, or pasted from the clipboard (Ctrl/⌘+V or the image
  button). PDFs go to Anthropic, Gemini, OpenAI, OpenRouter and Azure models
  as documents, and as their text to the rest. Word, Excel, PowerPoint,
  OpenDocument and EPUB files are sent as text, as are text and code files
  (UTF-8 or UTF-16). Images (PNG, JPEG, GIF, WebP, BMP, TIFF) are scaled
  down before sending. Audio (WAV, MP3, AAC, FLAC, Ogg, AIFF, M4A) and video
  (MP4, MOV, WebM, AVI, MPEG, FLV, WMV, 3GP) go to Gemini whole, WAV and MP3
  to OpenAI and OpenRouter audio models; other models get a description of
  the file and where it is, so the agent can work on it with its tools.
- **Selecting text**: drag across the conversation to select
  text, even across messages or blocks, and copy it with Ctrl/⌘+C.
- **Messages**: copy, retry, and edit-and-resend. Replies render as Markdown
  with code blocks you can copy. Reasoning is shown collapsed.
- **Settings** are grouped into categories and searchable. They include the send
  key (Enter, or Ctrl+Enter so plain Enter never sends), 9 themes plus System, text sizes,
  editable system prompts, per-tool switches and network retries.
- **History**: chats are saved as JSON and can be reopened from the history
  dialog (Ctrl/⌘+H).
- **API keys** are stored in the system keychain (macOS Keychain, Windows DPAPI,
  Linux Secret Service). When no keychain is available they go in a file
  readable only by you.

## Build

You need Go 1.26 or newer. On Linux, Gio also needs the Wayland, X11, EGL and
Vulkan headers, for example on Debian or Ubuntu:

```bash
sudo apt install libwayland-dev libxkbcommon-x11-dev libgles2-mesa-dev libegl1-mesa-dev libx11-xcb-dev libxcursor-dev libvulkan-dev libxfixes-dev
```

Install the matching Giode CLI and run the app.

```bash
go install github.com/xmhrnx/giode/v2/cli/cmd/giode@v2.0.26-alpha.1.0.20261219060544-bd423c8004c8
giode run
```

To test or build:

```bash
giode test ./...
giode build
```

The window, chat, history, model picker, settings, remote and workspace views
are authored in `.gox`. Put styling and event bindings in the opening tags.
Use `giode run`, `giode test` and `giode build` to compile the views on demand.
The Giode CLI supplies generated Go through an overlay at build time.

The [Giode CLI](https://github.com/xmhrnx/giode/tree/main/cli) builds packages
(`giode build windows-installer`, `dmg`, `deb`, `appimage`, …) from
`giode.toml`. It also builds against Giode's patched Gio, which you need for
dropping files onto the window on Linux.

## Releases and website

Direct desktop releases check for updates at startup and every six hours.
GoCode downloads the matching installer in the background and checks its
SHA-256 digest. Click **Update ready** → **Quit and install** when your tasks
are done, then finish the update in the system installer. On macOS, drag
GoCode from the disk image to Applications and replace the old copy.

Use **Settings → About** to check manually or turn automatic updates off.
Store installations receive updates through their store. If your version
predates the updater, install a current release once to enable it.

Publishing a GitHub release (tag `vX.Y.Z`) runs `.github/workflows/release.yml`.
See [Releasing GoCode](RELEASING.md) for packaging and update details.

The [GoCode website](https://gocode.giode.dev/) lives in `website/`. Its download
button picks the file for the visitor's OS and CPU from the latest release.

## Layout

| Path | What lives there |
| --- | --- |
| `main.go` | Wiring only |
| `assets/` | Embedded fonts (Geist, Geist Mono), Lucide icons, app icon |
| `internal/llm` | Provider-neutral messages, requests, streaming events |
| `internal/llm/{openai,anthropic,gemini,sse}` | API adapters |
| `internal/providers` | Provider catalog and client factory |
| `internal/agent` | Agent loop, permissions, retries, compaction, repeat guard |
| `internal/mcp` | MCP client (stdio and Streamable HTTP) and its tools |
| `internal/skills` | Skill discovery, installation and the `skill` tool |
| `internal/tools` | Tool interfaces, shared helpers and discovery |
| `internal/tools/{files,shell,web,agent}` | File, shell, web and agent tools, one domain per package |
| `internal/toolset` | Assembles the built-in tools from their packages |
| `internal/websearch` | Search services behind the `web_search` tool |
| `internal/browser` | The bridge the browser extension connects to, and the `browser` tool |
| `browser-extension/` | The browser extension, in TypeScript |
| `internal/prompts` | System prompts (defaults in `defaults/*.md`) |
| `internal/{settings,session,secrets,catalog,attach,shell}` | Preferences, chat storage, keys, model lists, attachments, the agent's shell |
| `ui/app` | Window root, title bar, shortcuts, close confirmation |
| `ui/screens/` | One package per screen: `chat/`, `settingsview/`, `history/`, `modelpicker/`, `remoteui/`, `workspace/` |
| `ui/components`, `ui/theme`, `ui/core`, `ui/platform` | Shared controls, colors and type, services and platform glue |

## Project instructions and verification

When **Follow project instructions** is on, GoCode loads root `AGENTS.md` (or
`CLAUDE.md` as a fallback) and `.gocode/rules.md`. Successful file reads and
directory listings can add instructions scoped to nested directories, subject
to the existing read permissions. Set rules for all projects in **Settings → Prompts**.
Project skills can live under `.claude/skills`, `.agents/skills`,
`.opencode/skills`, or `.gocode/skills`. Shared skills are also discovered in
`~/.claude/skills`, `~/.agents/skills`, and `$XDG_CONFIG_HOME/opencode/skills`
(default `~/.config/opencode/skills`). Project skills win same-name collisions
with installed or shared skills, and `.gocode/skills` wins within the project.
Discovery does not install plugins, run scripts, or change permissions.

For a web app, connect the current GoCode browser extension. The agent can
inspect the rendered page, run an interaction and recheck the result.
Inspection includes viewport and resource checks and can deliver a screenshot
from the active shared tab to a vision-capable model.
See [harness verification](docs/harness-verification.md) for test instructions.
