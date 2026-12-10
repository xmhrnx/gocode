package openai

import (
	"encoding/json"

	"gocode/internal/llm"
)

// chunkUsage is the token count sent in the last chunk when
// stream_options.include_usage is set.
type chunkUsage struct {
	PromptTokens        int `json:"prompt_tokens"`
	CompletionTokens    int `json:"completion_tokens"`
	PromptTokensDetails *struct {
		CachedTokens     int `json:"cached_tokens"`
		CacheWriteTokens int `json:"cache_write_tokens"`
	} `json:"prompt_tokens_details"`
	// PromptCacheHitTokens is DeepSeek's name for cached input.
	PromptCacheHitTokens    int `json:"prompt_cache_hit_tokens"`
	CacheCreatedInputTokens int `json:"cache_created_input_tokens"`
	// OpenRouter and compatible servers may report actual charges in USD.
	Cost json.RawMessage `json:"cost"`
}

// finish flushes buffered output once the stream has ended.
func (s *streamState) finish() error {
	if !s.sawDone && s.finishReason == "" {
		return errIncomplete
	}
	s.think.flush(s.emitSplit)
	if raw := s.details.complete(); len(raw) > 0 {
		s.emit(llm.Event{Kind: llm.EventPart, Part: &llm.Part{
			Kind: llm.PartProvider, Provider: s.replayScope, Raw: raw,
		}})
	}
	var calls []llm.ToolCall
	// A length or content filter finish can leave partial arguments. Do
	// not publish them as executable calls or put them into the history.
	if s.finishReason != "length" && s.finishReason != "content_filter" {
		calls = s.calls.complete()
	}
	for i := range calls {
		s.emit(llm.Event{Kind: llm.EventToolCall, ToolCall: &calls[i]})
	}
	s.emit(llm.Event{Kind: llm.EventStop, StopReason: stopReason(s.finishReason, len(calls) > 0)})
	return nil
}

// toLLM reports uncached input separately from cache reads, matching how
// Anthropic counts them.
func (u chunkUsage) toLLM() *llm.Usage {
	cached := u.PromptCacheHitTokens
	write := u.CacheCreatedInputTokens
	if u.PromptTokensDetails != nil {
		cached = max(cached, u.PromptTokensDetails.CachedTokens)
		write = max(write, u.PromptTokensDetails.CacheWriteTokens)
	}
	return &llm.Usage{
		InputTokens:      max(0, u.PromptTokens-cached-write),
		OutputTokens:     u.CompletionTokens,
		CacheReadTokens:  cached,
		CacheWriteTokens: write,
		CostUSD:          priceNumber(u.Cost, 1),
	}
}

// stopReason maps finish reasons to the Anthropic-style names used across
// adapters. Some servers say "stop" even when calling tools.
func stopReason(finish string, calledTools bool) string {
	switch {
	case finish == "length":
		return llm.StopOutputLimit
	case calledTools || finish == "tool_calls" || finish == "function_call":
		return "tool_use"
	case finish == "stop" || finish == "":
		return "end_turn"
	}
	return finish
}
