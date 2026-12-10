# GoCode harness verification

Each agent step prepares a permission-aware tool catalog. The default prompt's
tool guidance and the skill loader use the same catalog sent to the provider.
A call is still checked at execution time. [Tool permissions](tool-permissions.md)
describes hard denials, scoped approvals and auto-accepted calls.
Read-only and Chat only do not advertise tools their modes deny.

Root project rules are bounded and resolved within the checkout. Successful
file reads or directory listings can include nearby `AGENTS.md`, with
`CLAUDE.md` as a fallback, under a labeled directory scope. GoCode does not
automatically read a nested file that requires a separate approval. Skill
discovery includes categorized folders under `.agents/skills`,
`.claude/skills`, `.opencode/skills`, and `.gocode/skills`, plus shared local
directories. GoCode's project skills win name collisions. Bodies load on demand.
GoCode ships a `gocode` skill for questions about the harness itself.

A connected extension v0.2 advertises `browser inspect` and the
`browser-verification` skill. The workflow is to open the running app, inspect
it, exercise a meaningful interaction, and inspect the changed state.
An eligible screenshot is limited to 1280 pixels per side and 512 KiB.
The viewport must remain on an active, shared HTTP(S) tab throughout capture.
Only the latest two tool images are carried into a model request, and
text-only models still get the checks and DOM snapshot.

The reply budget is selected from the provider's reported output limit,
an optional user ceiling, and the room left after accounting for the current
prompt, tool schemas, and recent results. If there is no known output limit
and no override, the fallback is 32,000. An OpenAI-compatible endpoint that
explicitly rejects one output-limit field can be retried once using the other
field, without changing the budget.

## Checks

Build and test GoCode as usual. The separate browser integration test uses
a scripted model response and a real local Chromium page. It checks the
advertised skills and token budget, loads a project OpenCode-format skill,
reads nested rules, writes
a counter app, opens it, passes an actual JPEG through the GoCode bridge to
the provider request, clicks Increase, and verifies the counter reads 1.
It also checks that the provider-reported charges add up across all eight requests.

```sh
(cd browser-extension && npm ci && npm run typecheck && npm run build)
go vet ./...
go test ./...
GOCODE_BROWSER_E2E=1 go test ./internal/agent -run '^TestBuiltAppBrowserWorkflow$' -v
```

The last command needs Chromium and Node and a browser that allows unpacked
extensions. Where enterprise policy denies unpacked extensions,
`GOCODE_BROWSER_E2E=page` runs the same Go and extension command-handler
workflow with a Chrome API test double backed by a real Chromium page. It
does not install the extension or test Chrome's extension-level permissions.
Neither mode requires a live model account.
