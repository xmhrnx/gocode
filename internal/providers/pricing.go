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

type priceCatalog struct {
	Providers map[string]json.RawMessage  `json:"providers"`
	Endpoints map[Style]map[string]string `json:"endpoints"`
}

// Only decode a provider's model prices when its first request is made.
var loadPrices = sync.OnceValue(func() priceCatalog {
	var catalog priceCatalog
	if err := json.Unmarshal(priceSnapshot, &catalog); err != nil {
		panic(err)
	}
	return catalog
})

var providerPrices sync.Map // GoCode provider ID -> map[string]llm.TokenRates

// Pricing returns a catalog estimate for an exact provider/model pair. Custom
// entries can use public prices when their API endpoint identifies the provider.
func Pricing(def Definition, model string) *llm.TokenRates {
	return bundledPrice(pricingProvider(def, nil), model)
}

func bundledPrice(provider, model string) *llm.TokenRates {
	if provider == "" {
		return nil
	}
	entry, ok := providerPrices.Load(provider)
	if !ok {
		raw, ok := loadPrices().Providers[provider]
		if !ok {
			return nil
		}
		var models map[string]llm.TokenRates
		if json.Unmarshal(raw, &models) != nil {
			return nil
		}
		entry, _ = providerPrices.LoadOrStore(provider, models)
	}
	if rate, ok := entry.(map[string]llm.TokenRates)[model]; ok {
		return &rate
	}
	return nil
}

func pricingProvider(def Definition, endpoints map[Style]map[string]string) string {
	endpoint := strings.TrimRight(def.BaseURL, "/")
	switch def.Category {
	case CategoryCloud, CategoryRouter:
		if official, ok := Lookup(def.ID); ok && official.Style == def.Style && strings.TrimRight(official.BaseURL, "/") == endpoint {
			return def.ID
		}
	case CategoryCustom:
		if provider, known := endpoints[def.Style][endpoint]; known {
			return provider
		}
		if provider, known := loadPrices().Endpoints[def.Style][endpoint]; known {
			return provider
		}
		// Some built-in providers have a protocol-specific base URL that
		// models.dev leaves to its SDK. Match those definitions directly.
		var provider string
		for _, candidate := range Catalog() {
			if (candidate.Category == CategoryCloud || candidate.Category == CategoryRouter) &&
				candidate.Style == def.Style && strings.TrimRight(candidate.BaseURL, "/") == endpoint {
				if provider != "" {
					return ""
				}
				provider = candidate.ID
			}
		}
		return provider
	}
	return ""
}
