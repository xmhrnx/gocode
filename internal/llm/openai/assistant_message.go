package openai

import (
	"encoding/json"
	"strings"

	"gocode/internal/llm"
)

// assistantMessage converts a stored reply. It reports false for a reply
// with neither text nor tool calls (e.g. cancelled before any output),
// which the API would reject.
func assistantMessage(msg llm.Message, echoField string, requireReasoning bool, replayScope string) (chatMessage, bool) {
	var text, reasoning strings.Builder
	var calls []chatToolCall
	var details json.RawMessage
	for _, part := range msg.Parts {
		switch {
		case part.Kind == llm.PartText:
			text.WriteString(part.Text)
		case part.Kind == llm.PartReasoning && !part.Redacted:
			reasoning.WriteString(part.Text)
		case replayScope != "" && part.Kind == llm.PartProvider && part.Provider == replayScope:
			details = part.Raw
		case part.Kind == llm.PartToolCall && part.ToolCall != nil:
			calls = append(calls, outgoingToolCall(*part.ToolCall))
		}
	}
	if text.Len() == 0 && len(calls) == 0 {
		return chatMessage{}, false
	}
	out := chatMessage{Role: "assistant", ToolCalls: calls}
	if text.Len() > 0 {
		out.Content = text.String()
	}
	if len(details) != 0 {
		out.ReasoningDetails = details
		out.RouterReasoning = reasoning.String()
	}
	if echoField != "" && (requireReasoning || reasoning.Len() > 0) {
		out.reasoningField, out.reasoning = echoField, reasoning.String()
	}
	return out, true
}

func outgoingToolCall(call llm.ToolCall) chatToolCall {
	arguments := string(call.Arguments)
	if strings.TrimSpace(arguments) == "" {
		arguments = "{}"
	}
	return chatToolCall{
		ID:       call.ID,
		Type:     "function",
		Function: chatFunctionCall{Name: call.Name, Arguments: arguments},
	}
}
