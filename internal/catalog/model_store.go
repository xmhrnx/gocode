package catalog

import (
	"context"
	"net/http"
	"sort"
	"sync"
	"time"

	"gocode/internal/llm"
	"gocode/internal/providers"
	"gocode/internal/secrets"
)

// ModelStatus is what is known about one provider's models.
type ModelStatus struct {
	Models  []llm.ModelInfo
	Loading bool
	Err     error

	// fetch counts the refreshes started, so an older one finishing late
	// doesn't overwrite the list a newer one brought.
	fetch   int
	baseURL string // endpoint that supplied Models
	style   providers.Style
}

// ModelStore fetches and caches the model lists of providers. It is safe
// for concurrent use; onChange is called (from any goroutine) whenever a
// list changes, so the UI can redraw.
type ModelStore struct {
	keys       secrets.Store
	httpClient *http.Client
	onChange   func()
	prices     providers.PriceStore

	mu         sync.Mutex
	byProvider map[string]ModelStatus
	generation int
}

// Generation changes whenever a model list does, so callers can cache
// what they read from the store.
func (s *ModelStore) Generation() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.generation
}

// NewModelStore returns an empty store.
func NewModelStore(keys secrets.Store, httpClient *http.Client, onChange func()) *ModelStore {
	return &ModelStore{keys: keys, httpClient: httpClient, onChange: onChange, byProvider: map[string]ModelStatus{}}
}

// Status returns the provider's model list as last fetched.
func (s *ModelStore) Status(providerID string) ModelStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.byProvider[providerID]
}

// Models returns the provider's models: the fetched ones, plus suggested
// and hand-added IDs the server didn't list, sorted by ID.
func (s *ModelStore) Models(def providers.Definition) []llm.ModelInfo {
	status := s.Status(def.ID)
	seen := map[string]bool{}
	models := make([]llm.ModelInfo, 0, len(status.Models)+len(def.SuggestedModels))
	for _, m := range status.Models {
		seen[m.ID] = true
		models = append(models, m)
	}
	for _, id := range def.SuggestedModels {
		if !seen[id] {
			seen[id] = true
			models = append(models, llm.ModelInfo{ID: id})
		}
	}
	sort.Slice(models, func(i, j int) bool { return models[i].ID < models[j].ID })
	return models
}

// Rates returns live pricing only when it came from the same endpoint.
// Use an exact catalog match when the model list has no prices.
func (s *ModelStore) Rates(def providers.Definition, model string) *llm.TokenRates {
	status := s.Status(def.ID)
	if status.baseURL == def.BaseURL && status.style == def.Style {
		for _, m := range status.Models {
			if m.ID == model && m.Rates != nil {
				return m.Rates
			}
		}
	}
	return s.prices.Rates(def, model)
}

// RunPriceUpdates refreshes public prices independently of provider discovery.
func (s *ModelStore) RunPriceUpdates(ctx context.Context, cachePath string) {
	s.prices.Run(ctx, s.httpClient, cachePath)
}

// Refresh fetches the provider's model list in the background.
func (s *ModelStore) Refresh(def providers.Definition) {
	var fetch int
	s.update(def.ID, func(st *ModelStatus) { st.fetch++; fetch = st.fetch; st.Loading = true; st.Err = nil })
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		models, err := s.fetch(ctx, def)
		s.update(def.ID, func(st *ModelStatus) {
			if st.fetch != fetch {
				return
			}
			st.Loading, st.Err = false, err
			if err == nil {
				st.Models = models
				st.baseURL, st.style = def.BaseURL, def.Style
			}
		})
	}()
}

func (s *ModelStore) fetch(ctx context.Context, def providers.Definition) ([]llm.ModelInfo, error) {
	client, err := NewClient(def, s.keys, s.httpClient)
	if err != nil {
		return nil, err
	}
	return client.ListModels(ctx)
}

func (s *ModelStore) update(providerID string, change func(*ModelStatus)) {
	s.mu.Lock()
	status := s.byProvider[providerID]
	change(&status)
	s.byProvider[providerID] = status
	s.generation++
	s.mu.Unlock()
	if s.onChange != nil {
		s.onChange()
	}
}
