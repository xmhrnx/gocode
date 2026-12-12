package agent

import (
	"strings"
	"testing"

	"gocode/internal/llm"
)

func TestPruneToolResultsKeepsRecentOutputAndCallIdentity(t *testing.T) {
	var history []llm.Message
	for i := 0; i < 40; i++ {
		id := string(rune('a' + i%26))
		history = append(history,
			llm.Message{Role: llm.RoleAssistant, Parts: []llm.Part{{Kind: llm.PartToolCall, ToolCall: &llm.ToolCall{ID: id, Name: "read_file"}}}},
			llm.Message{Role: llm.RoleUser, Parts: []llm.Part{llm.ToolResultPart(llm.ToolResult{CallID: id, Name: "read_file", Content: strings.Repeat("x", 10_000)})}},
		)
	}
	out := pruneToolResults(history, 50_000)
	if len(out) != len(history) {
		t.Fatalf("length changed: %d -> %d", len(history), len(out))
	}
	if out[1].Parts[0].ToolResult.Content != prunedToolOutput {
		t.Fatal("the oldest result was not pruned")
	}
	last := out[len(out)-1].Parts[0].ToolResult
	if last.Content == prunedToolOutput || last.CallID == "" || last.Name != "read_file" {
		t.Fatalf("recent result was damaged: %+v", last)
	}
	if history[1].Parts[0].ToolResult.Content == prunedToolOutput {
		t.Fatal("the live history was mutated")
	}
}

func TestPruneToolResultsLeavesShortHistoriesAlone(t *testing.T) {
	history := []llm.Message{{Role: llm.RoleUser, Parts: []llm.Part{llm.ToolResultPart(llm.ToolResult{Content: "short"})}}}
	out := pruneToolResults(history, 50_000)
	if out[0].Parts[0].ToolResult.Content != "short" {
		t.Fatal("short history was pruned")
	}
}
