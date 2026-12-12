package openai

import (
	"encoding/json"
	"strings"
	"testing"

	"gocode/internal/llm"
	"gocode/internal/llm/sse"
)

func TestNativeDeepSeekEffortAndReplay(t *testing.T) {
	c := New(Options{BaseURL: "https://api.deepseek.com/v1"})
	msg := llm.Message{Role: llm.RoleAssistant, Parts: []llm.Part{llm.TextPart("previous reply")}}
	req := llm.Request{Model: "deepseek-v4-flash", Messages: []llm.Message{msg}, ReasoningEffort: "max", MaxTokens: 2000}
	body := mustJSON(t, c.buildRequest(req))
	for _, field := range []string{`"max_tokens":2000`, `"reasoning_content":""`, `"reasoning_effort":"max"`, `"thinking":{"type":"enabled"}`} {
		if !strings.Contains(body, field) {
			t.Errorf("missing %s in %s", field, body)
		}
	}
	req.ReasoningEffort = llm.EffortOff
	if body := c.buildRequest(req); body.Thinking.Type != "disabled" || body.ReasoningEffort != "" {
		t.Fatalf("bad thinking-off request: %+v", body)
	}
}

func TestOpenRouterReplaysStructuredReasoningForSameModelOnly(t *testing.T) {
	c := New(Options{Provider: "openrouter", BaseURL: "https://openrouter.ai/api/v1"})
	model := "deepseek/deepseek-v4.1-flash-1017"
	var parts llm.PartBuilder
	stream := newStreamState(func(ev llm.Event) {
		switch ev.Kind {
		case llm.EventReasoning:
			parts.AppendText(llm.PartReasoning, ev.Text)
		case llm.EventPart:
			parts.AddPart(*ev.Part)
		case llm.EventToolCall:
			parts.AddPart(llm.Part{Kind: llm.PartToolCall, ToolCall: ev.ToolCall})
		}
	})
	stream.replayScope = c.replayScope(model)
	for _, data := range []string{
		`{"choices":[{"delta":{"reasoning_details":[{"type":"reasoning.text","index":0,"text":"need"}]}}]}`,
		`{"choices":[{"delta":{"reasoning_details":[{"type":"reasoning.text","index":0,"signature":"sig","text":" file"}]}}]}`,
		`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"r","function":{"name":"read","arguments":"{}"}}]},"finish_reason":"tool_calls"}]}`,
	} {
		if err := stream.handle(sse.Event{Data: data}); err != nil {
			t.Fatal(err)
		}
	}
	if err := stream.finish(); err != nil {
		t.Fatal(err)
	}
	req := llm.Request{Model: model, ReasoningEffort: "high", Messages: []llm.Message{
		{Role: llm.RoleAssistant, Parts: parts.Parts()},
		{Role: llm.RoleUser, Parts: []llm.Part{llm.ToolResultPart(llm.ToolResult{CallID: "r", Content: "file"})}},
	}}
	wire := c.buildRequest(req)
	want := `[{"signature":"sig","text":"need file","type":"reasoning.text"}]`
	if string(wire.Messages[0].ReasoningDetails) != want || wire.Messages[0].RouterReasoning != "need file" ||
		wire.Messages[1].ToolCallID != "r" || wire.Reasoning.Effort != "high" {
		t.Fatalf("bad replay: %s", mustJSON(t, wire))
	}
	req.Model = "deepseek/another-model"
	if bad := c.buildRequest(req).Messages[0]; len(bad.ReasoningDetails) > 0 || bad.RouterReasoning != "" {
		t.Fatal("old model's reasoning was sent to a different model")
	}
}

func TestLengthFinishNeverPublishesTruncatedToolCall(t *testing.T) {
	var events []llm.Event
	stream := newStreamState(func(ev llm.Event) { events = append(events, ev) })
	if err := stream.handle(sse.Event{Data: `{"choices":[{"delta":{"tool_calls":[{"id":"cut","function":{"name":"write","arguments":"{\"file"}}]},"finish_reason":"length"}]}`}); err != nil {
		t.Fatal(err)
	}
	if err := stream.finish(); err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].StopReason != llm.StopOutputLimit {
		t.Fatalf("events=%+v", events)
	}
}

func TestConfiguredProxyKeepsDeepSeekToolReasoning(t *testing.T) {
	c := New(Options{BaseURL: "https://proxy.example/v1"})
	req := llm.Request{Model: "proxy/deepseek-v4.1-flash", Messages: toolLoopHistory()}
	wire := c.buildRequest(req)
	var assistant map[string]json.RawMessage
	if err := json.Unmarshal([]byte(mustJSON(t, wire.Messages[1])), &assistant); err != nil {
		t.Fatal(err)
	}
	if string(assistant["reasoning_content"]) != `"need file"` || wire.Thinking != nil {
		t.Fatalf("proxy wire incompatible: %s", mustJSON(t, wire))
	}
}

func TestCustomReasoningFamiliesReplayReasoningContent(t *testing.T) {
	c := New(Options{BaseURL: "https://proxy.example/v1"})
	for _, model := range []string{"kimi-k3.1-pro", "glm-5.3-flash", "qwen4-35b"} {
		req := llm.Request{Model: model, Messages: toolLoopHistory()}
		wire := c.buildRequest(req)
		var assistant map[string]json.RawMessage
		if err := json.Unmarshal([]byte(mustJSON(t, wire.Messages[1])), &assistant); err != nil {
			t.Fatal(err)
		}
		if string(assistant["reasoning_content"]) != `"need file"` {
			t.Errorf("%s lost reasoning: %s", model, mustJSON(t, wire))
		}
	}
}
