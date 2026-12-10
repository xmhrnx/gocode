package providers

import "testing"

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
