package agent

import (
	"context"
	"strings"
	"testing"

	"gocode/internal/llm"
	"gocode/internal/settings"
	"gocode/internal/tools"
)

// overflowingClient rejects the first request as too long, then answers.
type overflowingClient struct {
	calls    int
	requests []llm.Request
}

func (c *overflowingClient) Stream(_ context.Context, req llm.Request, emit func(llm.Event)) error {
	c.calls++
	c.requests = append(c.requests, req)
	switch c.calls {
	case 1:
		return &llm.APIError{StatusCode: 400, Message: "This model's maximum context length is 262144 tokens"}
	case 2:
		emit(llm.Event{Kind: llm.EventText, Text: "summary of the work"})
	default:
		emit(llm.Event{Kind: llm.EventText, Text: "continuing"})
	}
	return nil
}

func (c *overflowingClient) ListModels(context.Context) ([]llm.ModelInfo, error) { return nil, nil }

func TestRunCompactsAndRetriesWhenTheContextOverflows(t *testing.T) {
	client := &overflowingClient{}
	cfg := Config{Client: client, ContextWindow: 1000, CompactAtPercent: 80, CompactPrompt: "summarize"}
	history := []llm.Message{{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart("big task")}}}
	var compacted string
	added, err := Run(context.Background(), cfg, history, func(ev Event) {
		if ev.Kind == EventCompacted {
			compacted = ev.Text
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if compacted != "summary of the work" || added[0].Text() != "continuing" {
		t.Fatalf("compacted=%q added=%v", compacted, added)
	}
	retried := client.requests[2].Messages
	if len(retried) != 1 || !strings.Contains(retried[0].Text(), "summary of the work") {
		t.Fatalf("retry was not sent with the summary: %+v", retried)
	}
}

func TestNeedsCompaction(t *testing.T) {
	cfg := Config{ContextWindow: 1000, CompactAtPercent: 80}
	if cfg.needsCompaction(700) || !cfg.needsCompaction(800) {
		t.Fatal("threshold misplaced")
	}
	if (Config{ContextWindow: 1000}).needsCompaction(999) {
		t.Fatal("compaction should be off at 0 percent")
	}
}

func TestRepeatedCallsAskEvenWhenAllowed(t *testing.T) {
	for _, mode := range []Mode{ModeAsk, ModeFullAccess} {
		t.Run(string(mode), func(t *testing.T) { checkRepeatedCalls(t, mode) })
	}
}

func checkRepeatedCalls(t *testing.T, mode Mode) {
	t.Helper()
	var replies [][]llm.Event
	for i := 0; i < repeatLimit; i++ {
		replies = append(replies, []llm.Event{toolCallEvent("c", "same")})
	}
	replies = append(replies, []llm.Event{{Kind: llm.EventText, Text: "done"}})
	asked := 0
	ask := func(context.Context, PermissionRequest) PermissionAnswer {
		asked++
		return PermissionAnswer{Decision: DecisionAllow}
	}
	cfg := newTestConfig(&scriptedClient{replies: replies}, tools.AccessRead, ask)
	cfg.Permissions = NewPermissions(mode, settings.Default().Agent)
	added, err := Run(context.Background(), cfg, nil, func(Event) {})
	if err != nil {
		t.Fatal(err)
	}
	if mode == ModeFullAccess {
		result := added[len(added)-2].Parts[0].ToolResult
		if asked != 0 || result == nil || !result.IsError || !strings.Contains(result.Content, "repeated") {
			t.Fatalf("Project mode should stop the repeat without another approval: asked %d, result %+v", asked, result)
		}
		return
	}
	if asked != 1 {
		t.Fatalf("asked %d times, want once on the third repeat", asked)
	}
}

func TestCompactionRetainsRecentToolPairVerbatim(t *testing.T) {
	long := strings.Repeat("earlier work ", 3000)
	call := llm.ToolCall{ID: "check", Name: "test"}
	older := llm.Message{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart(long)}}
	res := llm.Message{Role: llm.RoleUser, Parts: []llm.Part{
		llm.ToolResultPart(llm.ToolResult{CallID: call.ID, Name: call.Name, Content: "actual output"}),
	}}
	history := []llm.Message{
		older,
		{Role: llm.RoleAssistant, Parts: []llm.Part{{Kind: llm.PartToolCall, ToolCall: &call}}},
		res,
	}
	client := &scriptedClient{replies: [][]llm.Event{{{Kind: llm.EventText, Text: "earlier summary"}}}}
	out, checkpoint, err := compact(t.Context(), Config{Client: client, ContextWindow: 16000}, history)
	if err != nil || checkpoint.Keep != 2 || len(out) != 3 {
		t.Fatalf("out=%+v checkpoint=%+v err=%v", out, checkpoint, err)
	}
	if out[1].Parts[0].ToolCall != &call || out[2].Parts[0].ToolResult != res.Parts[0].ToolResult {
		t.Fatal("recent call or result was copied or dropped")
	}
	if strings.Contains(client.requests[0].Messages[0].Text(), "actual output") {
		t.Fatal("recent output was unnecessarily sent to the summary call")
	}
}
