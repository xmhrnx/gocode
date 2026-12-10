# OpenCode comparison

Reviewed OpenCode at `7cfe71d1c33f861f7819e6d691dc93f15b213f9d`. These
are differences in the harness, not conclusions about any model's quality.

| Area | GoCode before | Change |
| --- | --- | --- |
| Output limit | The runner treated most finishes without a tool call as success. The OpenAI adapter could also publish incomplete calls. | Separate output exhaustion from completion. Drop incomplete calls and try up to two continuations before reporting the limit. |
| Compaction | Replaced the entire live context with a summary, including the most recent exact code and tool results. | Keep a bounded raw tail with matched tool calls and results beside the summary. Do not replace context with a truncated summary. |
| Reasoning replay | The native DeepSeek wire used the wrong explicit output limit key. Generic DeepSeek routes could drop reasoning and OpenRouter dropped structured reasoning details after displaying them. | Match the protocol for each known route. Replay OpenRouter metadata only to the same endpoint and model. |
| Agent guidance | The default prompt emphasized small patches, mandatory plans and narrating tool calls. | Differentiate a narrow fix from building a complete app. Verify the user's main workflow and acceptance criteria. |
| Tool output | A first-page read scanned an entire file, then could chop the response mid-line without a working next offset. | Stop at a bounded page and report the exact next offset. |
| Start latency | Folderless chats waited for a title-model request before the agent started. | Use a local folder name immediately and defer the optional model title until the foreground task finishes. |

Upstream references:

- [Session runner and output-limit recovery](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/core/src/session/runner/llm.ts)
- [Compaction and retained tail](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/core/src/session/compaction.ts)
- [Chat Completions lowering and finish handling](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/ai/src/protocols/openai-chat.ts)
- [Reasoning controls by provider](https://github.com/anomalyco/opencode/blob/7cfe71d1c33f861f7819e6d691dc93f15b213f9d/packages/core/src/variant.ts)

## Verification and limits

The credential-free regression test exercises an actual streamed request
through the OpenAI-compatible adapter, a discarded partial tool call, a
retried file write, and a real read-back before the runner reports success.

For a live comparison, use the same provider endpoint, model revision,
thinking setting, prompt, and starting project in both clients. Compare
whether the produced app meets the same acceptance criteria, not whether the
final messages sound similar. Record finish reasons and tool outcomes so a
partial run is not mistaken for a weak model response. No live model-quality
comparison was run here.

Compared with GoCode at `139aa0b9baab879efe33993bb076dc28a832138a` in the Linux Cloud environment, the median of three first-page benchmarks on
an 80,000-line file improved from 10.46 ms and 11.79 MB allocated to 0.150 ms
and 0.233 MB allocated per operation. Reproduce with
`go test ./internal/tools -run '^$' -bench '^BenchmarkReadFileFirstPage$' -benchmem -count 3`.
Median idle process RSS with software rendering in Xvfb was about 145 MiB
before and 140 MiB after, across three fresh launches per build. This is a
startup measurement, not a long-session memory profile.
