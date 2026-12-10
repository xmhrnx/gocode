package openai

import (
	"encoding/json"
	"math"
	"strconv"

	"gocode/internal/llm"
)

func tokenRates(raw json.RawMessage) *llm.TokenRates {
	var pricing struct {
		Input      json.RawMessage `json:"prompt"`
		Output     json.RawMessage `json:"completion"`
		CacheRead  json.RawMessage `json:"input_cache_read"`
		CacheWrite json.RawMessage `json:"input_cache_write"`
	}
	if len(raw) == 0 || json.Unmarshal(raw, &pricing) != nil {
		return nil
	}
	input, output := priceNumber(pricing.Input, 1e6), priceNumber(pricing.Output, 1e6)
	if input == nil || output == nil {
		return nil
	}
	return &llm.TokenRates{Input: *input, Output: *output,
		CacheRead: priceNumber(pricing.CacheRead, 1e6), CacheWrite: priceNumber(pricing.CacheWrite, 1e6)}
}

// Compatible providers use both numbers and decimal strings for prices.
func priceNumber(raw json.RawMessage, scale float64) *float64 {
	if len(raw) == 0 {
		return nil
	}
	var decimal string
	if raw[0] != '"' || json.Unmarshal(raw, &decimal) != nil {
		decimal = string(raw)
	}
	n, err := strconv.ParseFloat(decimal, 64)
	n *= scale
	if err != nil || n < 0 || math.IsNaN(n) || math.IsInf(n, 0) {
		return nil
	}
	return &n
}
