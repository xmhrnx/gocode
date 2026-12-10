package session

import (
	"testing"

	"gocode/internal/llm"
)

func TestModelHistoryUsesTheSummaryAfterCompaction(t *testing.T) {
	sess := New("/", "p/m")
	text := func(s string) llm.Message { return llm.Message{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart(s)}} }
	sess.Messages = append(sess.Messages, text("old"))
	sess.Compacted("sum", 0)
	sess.Messages = append(sess.Messages, text("new"))
	history := sess.ModelHistory(func(s string) llm.Message { return text("S:" + s) })
	if len(history) != 2 || history[0].Text() != "S:sum" || history[1].Text() != "new" {
		t.Fatalf("history = %+v", history)
	}
}

func TestRepairDropsBrokenPartsAndCompaction(t *testing.T) {
	sess := New("/", "p/m")
	sess.Messages = []llm.Message{{Role: llm.RoleAssistant, Parts: []llm.Part{
		llm.TextPart("hi"), {Kind: llm.PartToolCall}, {Kind: llm.PartImage},
	}}}
	sess.ContextStart, sess.ContextSummary = -3, "sum"
	sess.repair()
	if parts := sess.Messages[0].Parts; len(parts) != 1 || parts[0].Kind != llm.PartText {
		t.Fatalf("parts = %+v", parts)
	}
	if sess.ContextStart != 0 || sess.ContextSummary != "" {
		t.Fatalf("compaction kept: %d %q", sess.ContextStart, sess.ContextSummary)
	}
}
