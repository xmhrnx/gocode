package agent

import (
	"strings"
	"testing"

	"gocode/internal/llm"
)

func TestRunContinuesTruncatedResponse(t *testing.T) {
	stop := llm.Event{Kind: llm.EventStop, StopReason: llm.StopOutputLimit}
	client := &scriptedClient{replies: [][]llm.Event{
		{{Kind: llm.EventText, Text: "partial work"}, stop},
		{{Kind: llm.EventText, Text: "completed"}},
	}}
	added, err := Run(t.Context(), Config{Client: client}, []llm.Message{
		{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart("build an app")}},
	}, func(Event) {})
	if err != nil || len(added) != 3 || !added[1].Synthetic || added[2].Text() != "completed" {
		t.Fatalf("messages=%+v, err=%v", added, err)
	}
	replay := client.requests[1].Messages
	if len(replay) != 3 || replay[1].Text() != "partial work" || !strings.Contains(replay[2].Text(), "Do not repeat") {
		t.Fatalf("continuation lost context: %+v", replay)
	}
}

func TestRunReportsPersistentTruncation(t *testing.T) {
	stop := llm.Event{Kind: llm.EventStop, StopReason: llm.StopOutputLimit}
	client := &scriptedClient{replies: [][]llm.Event{{stop}, {stop}, {stop}}}
	_, err := Run(t.Context(), Config{Client: client}, nil, func(Event) {})
	if err == nil || len(client.requests) != 3 {
		t.Fatalf("requests=%d, err=%v", len(client.requests), err)
	}
}
