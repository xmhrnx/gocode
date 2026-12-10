package session

import (
	"slices"

	"gocode/internal/llm"
)

// ModelHistory returns the conversation as the model should see it: after
// a compaction, summary stands in for the messages before ContextStart.
func (s *Session) ModelHistory(summary func(string) llm.Message) []llm.Message {
	if s.ContextSummary == "" || s.ContextStart < 0 || s.ContextStart > len(s.Messages) {
		return slices.Clone(s.Messages)
	}
	return append([]llm.Message{summary(s.ContextSummary)}, s.Messages[s.ContextStart:]...)
}

// Compacted replaces older context with a summary, keeping the recent tail.
func (s *Session) Compacted(summary string, keep int) {
	s.ContextSummary, s.ContextStart = summary, len(s.Messages)-min(max(keep, 0), len(s.Messages))
}

// repair makes a session read from disk safe to show and send: parts
// missing what their kind needs are dropped, and a compaction point
// outside the messages is forgotten.
func (s *Session) repair() {
	for i := range s.Messages {
		s.Messages[i].Parts = slices.DeleteFunc(s.Messages[i].Parts, incomplete)
	}
	if s.ContextStart < 0 || s.ContextStart > len(s.Messages) {
		s.ContextStart, s.ContextSummary = 0, ""
	}
}

// incomplete reports whether a part lacks what its kind needs.
func incomplete(part llm.Part) bool {
	switch part.Kind {
	case llm.PartImage:
		return part.Image == nil
	case llm.PartDocument:
		return part.Document == nil
	case llm.PartMedia:
		return part.Media == nil
	case llm.PartToolCall:
		return part.ToolCall == nil
	case llm.PartToolResult:
		return part.ToolResult == nil
	}
	return false
}
