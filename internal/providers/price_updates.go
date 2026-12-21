package providers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"gocode/internal/llm"
	"gocode/internal/llm/httpapi"
	"gocode/internal/settings"
)

const (
	priceURL      = "https://models.dev/api.json"
	priceInterval = 5 * time.Minute
	maxPriceBytes = 32 << 20
)

// PriceStore publishes immutable snapshots. A lookup never waits on the network
// or disk, and an in-flight call can keep using its original rates.
type PriceStore struct {
	current atomic.Pointer[priceUpdate]
}

type priceUpdate struct {
	ETag      string                               `json:"etag,omitempty"`
	Providers map[string]map[string]llm.TokenRates `json:"providers"`
	Endpoints map[Style]map[string]string          `json:"endpoints"`
}

func (s *PriceStore) Rates(def Definition, model string) *llm.TokenRates {
	update := s.current.Load()
	if update == nil {
		return Pricing(def, model)
	}
	provider := pricingProvider(def, update.Endpoints)
	if rate, ok := update.Providers[provider][model]; ok {
		return &rate
	}
	return bundledPrice(provider, model)
}

// Run restores the last good snapshot and revalidates it until shutdown.
// A single loop keeps slow requests from overlapping.
func (s *PriceStore) Run(ctx context.Context, client *http.Client, path string) {
	delay := s.restore(path)
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
			s.refresh(ctx, client, path)
			delay = priceInterval
		}
	}
}

func (s *PriceStore) restore(path string) time.Duration {
	file, err := os.Open(path)
	if err != nil {
		return 0
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || info.Size() > maxPriceBytes {
		return 0
	}
	var update priceUpdate
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&update); err != nil || len(update.Providers) == 0 {
		return 0
	}
	if _, err := decoder.Token(); err != io.EOF {
		return 0
	}
	s.current.Store(&update)
	age := time.Since(info.ModTime())
	if age < 0 || age >= priceInterval {
		return 0
	}
	return priceInterval - age
}

func (s *PriceStore) refresh(ctx context.Context, client *http.Client, path string) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, priceURL, nil)
	if err != nil {
		return
	}
	previous := s.current.Load()
	if previous != nil && previous.ETag != "" {
		req.Header.Set("If-None-Match", previous.ETag)
	}
	resp, err := httpapi.Client(client).Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotModified && previous != nil {
		now := time.Now()
		_ = os.Chtimes(path, now, now)
		return
	}
	if resp.StatusCode != http.StatusOK || resp.ContentLength > maxPriceBytes {
		return
	}
	update, err := decodePrices(resp.Body)
	if err != nil || ctx.Err() != nil {
		return
	}
	update.ETag = resp.Header.Get("ETag")
	s.current.Store(update)
	// The cache is optional. Keep fresh rates even on a read-only disk.
	_ = settings.WriteFileAtomicFunc(path, func(w io.Writer) error {
		return json.NewEncoder(w).Encode(update)
	})
}

// models.dev's public v1 API reports USD per million text tokens. Pointers
// distinguish a free model from one with incomplete pricing.
type tokenPrices struct {
	Input      *float64 `json:"input"`
	Output     *float64 `json:"output"`
	CacheRead  *float64 `json:"cache_read"`
	CacheWrite *float64 `json:"cache_write"`
}

type modelCost struct {
	tokenPrices
	Tiers []struct {
		tokenPrices
		Tier struct {
			Type string `json:"type"`
			Size int    `json:"size"`
		} `json:"tier"`
	} `json:"tiers"`
	Over200K *tokenPrices `json:"context_over_200k"`
}

func (p tokenPrices) apply(base llm.TokenRates) (llm.TokenRates, bool) {
	for _, price := range []*float64{p.Input, p.Output, p.CacheRead, p.CacheWrite} {
		if price != nil && *price < 0 {
			return llm.TokenRates{}, false
		}
	}
	if p.Input != nil {
		base.Input = *p.Input
	}
	if p.Output != nil {
		base.Output = *p.Output
	}
	if p.CacheRead != nil {
		base.CacheRead = p.CacheRead
	}
	if p.CacheWrite != nil {
		base.CacheWrite = p.CacheWrite
	}
	return base, true
}

func (c *modelCost) rates() (llm.TokenRates, bool) {
	if c == nil || c.Input == nil || c.Output == nil {
		return llm.TokenRates{}, false
	}
	base, ok := c.apply(llm.TokenRates{})
	if !ok {
		return llm.TokenRates{}, false
	}
	var tiers []llm.RateTier
	for _, t := range c.Tiers {
		if t.Tier.Size <= 0 || (t.Tier.Type != "" && t.Tier.Type != "context") {
			continue
		}
		if rates, ok := t.apply(base); ok {
			tiers = append(tiers, llm.RateTier{Over: t.Tier.Size, Rates: rates})
		}
	}
	// The legacy field can duplicate a tier whose actual threshold is higher.
	if len(c.Tiers) == 0 && c.Over200K != nil {
		if rates, ok := c.Over200K.apply(base); ok {
			tiers = append(tiers, llm.RateTier{Over: 200_000, Rates: rates})
		}
	}
	base.Tiers = tiers
	return base, true
}

type apiProvider struct {
	API    string `json:"api"`
	NPM    string `json:"npm"`
	Models map[string]struct {
		Cost *modelCost `json:"cost"`
	} `json:"models"`
}

// Decode one provider at a time to avoid retaining the whole model directory.
func decodePrices(r io.Reader) (*priceUpdate, error) {
	limited := &io.LimitedReader{R: r, N: maxPriceBytes + 1}
	dec := json.NewDecoder(limited)
	if start, err := dec.Token(); err != nil || start != json.Delim('{') {
		return nil, errors.New("expected a models.dev catalog")
	}
	update := &priceUpdate{
		Providers: make(map[string]map[string]llm.TokenRates),
		Endpoints: map[Style]map[string]string{StyleOpenAI: {}, StyleAnthropic: {}},
	}
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return nil, err
		}
		var provider apiProvider
		if err := dec.Decode(&provider); err != nil {
			return nil, err
		}
		id, _ := key.(string)
		if id == "" {
			continue
		}
		// Keep the identifiers used by the bundled price snapshot.
		switch id {
		case "google":
			id = "gemini"
		case "fireworks-ai":
			id = "fireworks"
		case "togetherai":
			id = "together"
		case "alibaba":
			id = "dashscope"
		case "moonshotai":
			id = "moonshot"
		case "novita-ai":
			id = "novita"
		case "bedrock", "azure-openai", "huggingface", "ollama-cloud":
			continue
		}
		update.addEndpoint(id, provider)
		models := make(map[string]llm.TokenRates)
		for name, model := range provider.Models {
			if rates, ok := model.Cost.rates(); ok && name != "" {
				models[name] = rates
			}
		}
		if len(models) > 0 {
			update.Providers[id] = models
		}
	}
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF || limited.N == 0 || len(update.Providers) == 0 {
		return nil, errors.New("invalid or empty models.dev catalog")
	}
	return update, nil
}

func (u *priceUpdate) addEndpoint(id string, p apiProvider) {
	var style Style
	switch p.NPM {
	case "@ai-sdk/openai-compatible":
		style = StyleOpenAI
	case "@ai-sdk/anthropic":
		style = StyleAnthropic
	default:
		return
	}
	endpoint := strings.TrimRight(p.API, "/")
	api, err := url.Parse(endpoint)
	if err != nil || api.Scheme != "https" || api.Hostname() == "" || api.User != nil || api.RawQuery != "" || api.Fragment != "" {
		return
	}
	// Multiple providers sharing a URL cannot be identified by URL alone.
	if _, exists := u.Endpoints[style][endpoint]; exists {
		id = ""
	}
	u.Endpoints[style][endpoint] = id
}
