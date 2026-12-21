package llm

import (
	"context"
	"math"
)

// TokenRates are estimated USD per million tokens. An absent cache rate
// uses the regular input rate. An explicit zero is honored.
type TokenRates struct {
	Input      float64    `json:"input"`
	Output     float64    `json:"output"`
	CacheRead  *float64   `json:"cache_read,omitempty"`
	CacheWrite *float64   `json:"cache_write,omitempty"`
	Tiers      []RateTier `json:"tiers,omitempty"`
}

type RateTier struct {
	Over  int        `json:"over"`
	Rates TokenRates `json:"rates"`
}

// Spend is the known portion of a chat's model API spend. Counts distinguish
// missing prices or usage, estimates, and actual provider-reported zeroes.
type Spend struct {
	USD       float64 `json:"usd"`
	Reported  int     `json:"reported,omitempty"`
	Estimated int     `json:"estimated,omitempty"`
	Unknown   int     `json:"unknown,omitempty"`
}

func (s *Spend) Add(call Spend) {
	s.USD += call.USD
	s.Reported += call.Reported
	s.Estimated += call.Estimated
	s.Unknown += call.Unknown
}

// Meter wraps any provider client and records the latest cumulative usage
// once per request, including titles, compaction and child agent requests.
func Meter(client Client, rates *TokenRates, record func(Spend)) Client {
	return MeterWithRates(client, func() *TokenRates { return rates }, record)
}

// MeterWithRates snapshots rates per call so a long tool loop sees new prices.
func MeterWithRates(client Client, rates func() *TokenRates, record func(Spend)) Client {
	return meteredClient{Client: client, rates: rates, record: record}
}

type meteredClient struct {
	Client
	rates  func() *TokenRates
	record func(Spend)
}

func (c meteredClient) Stream(ctx context.Context, req Request, emit func(Event)) error {
	rates := c.rates()
	var usage Usage
	var received bool
	err := c.Client.Stream(ctx, req, func(ev Event) {
		received = true
		if ev.Kind == EventUsage && ev.Usage != nil {
			charged := usage.CostUSD
			usage = *ev.Usage
			if usage.CostUSD == nil {
				usage.CostUSD = charged
			}
		}
		emit(ev)
	})
	if received || err == nil {
		// The first catalog download may have completed during this stream.
		if rates == nil && usage.CostUSD == nil {
			rates = c.rates()
		}
		c.record(priceCall(usage, rates))
	}
	return err
}

func priceCall(usage Usage, rates *TokenRates) Spend {
	if usage.CostUSD != nil && validPrice(*usage.CostUSD) {
		return Spend{USD: *usage.CostUSD, Reported: 1}
	}
	if rates == nil || (usage.InputTokens <= 0 && usage.OutputTokens <= 0 && usage.CacheReadTokens <= 0 && usage.CacheWriteTokens <= 0) {
		return Spend{Unknown: 1}
	}
	input, output := max(0, usage.InputTokens), max(0, usage.OutputTokens)
	read, write := max(0, usage.CacheReadTokens), max(0, usage.CacheWriteTokens)
	promptTokens := float64(input) + float64(read) + float64(write)
	chosen, threshold := rates, 0
	for i := range rates.Tiers {
		tier := &rates.Tiers[i]
		if tier.Over > threshold && promptTokens > float64(tier.Over) {
			chosen, threshold = &tier.Rates, tier.Over
		}
	}
	readRate, writeRate := chosen.Input, chosen.Input
	if chosen.CacheRead != nil {
		readRate = *chosen.CacheRead
	}
	if chosen.CacheWrite != nil {
		writeRate = *chosen.CacheWrite
	}
	usd := (float64(input)*chosen.Input + float64(output)*chosen.Output + float64(read)*readRate + float64(write)*writeRate) / 1_000_000
	if !validPrice(usd) {
		return Spend{Unknown: 1}
	}
	return Spend{USD: usd, Estimated: 1}
}

func validPrice(n float64) bool { return n >= 0 && !math.IsInf(n, 0) && !math.IsNaN(n) }
