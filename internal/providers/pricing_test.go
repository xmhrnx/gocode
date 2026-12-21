package providers

import (
	"encoding/json"
	"testing"

	"gocode/internal/llm"
)

func TestPricingUsesExactProviderAndModel(t *testing.T) {
	def, ok := Lookup("deepseek")
	if !ok || Pricing(def, "deepseek-v4-flash") == nil {
		t.Fatal("shipped pricing missing for the DeepSeek provider")
	}
	if got := Pricing(def, "unknown-model"); got != nil {
		t.Fatal("guessed an unknown model's price")
	}
	def.BaseURL = "https://other-provider.example/v1"
	if got := Pricing(def, "deepseek-v4-flash"); got != nil {
		t.Fatal("applied the public price to an overridden endpoint")
	}
}

func TestPriceSnapshotDecodesEveryProvider(t *testing.T) {
	for provider, raw := range loadPrices().Providers {
		var models map[string]llm.TokenRates
		if err := json.Unmarshal(raw, &models); err != nil {
			t.Errorf("%s: %v", provider, err)
		}
	}
}

func TestPricingFromDirectoryAndCustomEndpoints(t *testing.T) {
	silicon, _ := Lookup("siliconflow-cn")
	together, _ := Lookup("together")
	anthropic, _ := Lookup("anthropic")
	tokenHarbor := Definition{ID: "my-provider", Category: CategoryCustom, Style: StyleOpenAI, BaseURL: "https://tokenharbor.ai/v1/"}
	proxy := tokenHarbor
	proxy.BaseURL = "https://example.com/v1"
	otherProtocol := tokenHarbor
	otherProtocol.Style = StyleAnthropic

	for _, test := range []struct {
		name  string
		def   Definition
		model string
		input *float64
	}{
		{"directory", silicon, "deepseek-ai/DeepSeek-V4-Flash", new(0.44834243)},
		{"catalog alias", together, "deepseek-ai/DeepSeek-V4.1-Flash", new(0.3)},
		{"cache TTL data", anthropic, "claude-sonnet-5-5", new(2.0)},
		{"custom endpoint", tokenHarbor, "deepseek-v4.1-flash", new(0.3)},
		{"free custom model", tokenHarbor, "deepseek-v4.1-flash:free", new(0.0)},
		{"unlisted model", tokenHarbor, "unknown", nil},
		{"unknown endpoint", proxy, "deepseek-v4.1-flash", nil},
		{"different API protocol", otherProtocol, "deepseek-v4.1-flash", nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := Pricing(test.def, test.model)
			if test.input == nil {
				if got != nil {
					t.Fatalf("unexpected pricing: %+v", got)
				}
			} else if got == nil || got.Input != *test.input {
				t.Fatalf("expected input price %v, got %+v", *test.input, got)
			}
		})
	}
}
