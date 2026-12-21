package llm

import (
	"context"
	"errors"
	"math"
	"testing"
)

type billingClient struct {
	Client
	usage []Usage
	err   error
}

func (b billingClient) Stream(_ context.Context, _ Request, emit func(Event)) error {
	for i := range b.usage {
		emit(Event{Kind: EventUsage, Usage: &b.usage[i]})
	}
	return b.err
}

func TestMeterLatestUsageAndTier(t *testing.T) {
	rate := &TokenRates{Input: 1, Output: 2, Tiers: []RateTier{{Over: 100, Rates: TokenRates{Input: 2, Output: 4, CacheRead: new(0.25), CacheWrite: new(0.0)}}}}
	var total Spend
	client := Meter(billingClient{usage: []Usage{{InputTokens: 80}, {InputTokens: 80, CacheReadTokens: 21, CacheWriteTokens: 10, OutputTokens: 10}}}, rate, total.Add)
	if err := client.Stream(t.Context(), Request{}, func(Event) {}); err != nil {
		t.Fatal(err)
	}
	if total.Estimated != 1 || math.Abs(total.USD-0.00020525) > 1e-9 {
		t.Fatalf("unexpected estimate: %+v", total)
	}
}

func TestMeterPicksUpPricesDuringToolLoop(t *testing.T) {
	var rates *TokenRates
	var total Spend
	client := MeterWithRates(billingClient{usage: []Usage{{InputTokens: 1_000_000}}},
		func() *TokenRates { return rates }, total.Add)
	for _, price := range []float64{1, 2, 3} {
		err := client.Stream(t.Context(), Request{}, func(Event) {
			rates = &TokenRates{Input: price}
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	// The first call gains its missing rate mid-stream. Later calls keep
	// the rate known at the beginning of each request.
	if total != (Spend{Estimated: 3, USD: 1 + 1 + 2}) {
		t.Fatalf("unexpected spend after refresh: %+v", total)
	}
}

func TestMeterPrefersReportedZeroAndDistinguishesAbsentPricing(t *testing.T) {
	var total Spend
	rate := &TokenRates{Input: 100, Output: 99}
	for _, client := range []Client{
		Meter(billingClient{usage: []Usage{{CostUSD: new(0.0)}, {InputTokens: 400}}}, rate, total.Add),
		Meter(billingClient{usage: []Usage{{InputTokens: 100}}}, nil, total.Add),
		Meter(billingClient{usage: []Usage{{CostUSD: new(0.04)}}, err: errors.New("connection dropped")}, nil, total.Add),
		Meter(billingClient{err: errors.New("request rejected")}, nil, total.Add),
	} {
		_ = client.Stream(t.Context(), Request{}, func(Event) {})
	}
	if total != (Spend{USD: 0.04, Reported: 2, Unknown: 1}) {
		t.Fatalf("unexpected total: %+v", total)
	}
}
