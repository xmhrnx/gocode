package providers

import (
	_ "embed"
	"encoding/json"
	"strings"
	"sync"

	"gocode/internal/llm"
)

//go:embed model_prices.json
var priceSnapshot []byte

// Only decode a provider's model prices when its first request is made.
var priceProviders = sync.OnceValue(func() map[string]json.RawMessage {
	var catalog struct {
		Providers map[string]json.RawMessage `json:"providers"`
	}
	if err := json.Unmarshal(priceSnapshot, &catalog); err != nil {
		panic(err)
	}
	return catalog.Providers
})

var providerPrices sync.Map // GoCode provider ID -> map[string]llm.TokenRates

// Pricing returns a catalog estimate for an exact provider/model pair. It
// deliberately does not apply public rates to another provider or proxy URL.
func Pricing(def Definition, model string) *llm.TokenRates {
	if def.Category != CategoryCloud && def.Category != CategoryRouter {
		return nil
	}
	var official bool
	for _, candidate := range Catalog() {
		if candidate.ID == def.ID {
			official = candidate.Style == def.Style && strings.TrimRight(candidate.BaseURL, "/") == strings.TrimRight(def.BaseURL, "/")
			break
		}
	}
	if !official {
		return nil
	}
	entry, ok := providerPrices.Load(def.ID)
	if !ok {
		raw, ok := priceProviders()[def.ID]
		if !ok {
			return nil
		}
		var models map[string]llm.TokenRates
		if json.Unmarshal(raw, &models) != nil {
			return nil
		}
		entry, _ = providerPrices.LoadOrStore(def.ID, models)
	}
	if rate, ok := entry.(map[string]llm.TokenRates)[model]; ok {
		return &rate
	}
	return nil
}
