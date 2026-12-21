package providers

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

type priceTransport func(*http.Request) (*http.Response, error)

func (f priceTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

const priceFixture = `{
  "google":{"models":{
    "new-model":{"cost":{"input":1,"output":2,"cache_read":0,"cache_write":3,
      "tiers":[{"tier":{"type":"context","size":272000},"input":4}],
      "context_over_200k":{"input":4}}},
    "free":{"cost":{"input":0,"output":0}},
    "missing":{"cost":{"input":1}},
    "invalid":{"cost":{"input":-1,"output":0}}
  }},
  "new-host":{"npm":"@ai-sdk/openai-compatible","api":"https://new.example/v1/",
    "models":{"team/model":{"cost":{"input":5,"output":10}}}}
}`

func TestPriceRefreshAndRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cache", "prices.json")
	google, _ := Lookup("gemini")
	var store PriceStore
	if store.Rates(google, "new-model") != nil {
		t.Fatal("test requires a model missing from the bundled snapshot")
	}
	refresh := func(status int, body, wantTag string) {
		t.Helper()
		client := &http.Client{Transport: priceTransport(func(r *http.Request) (*http.Response, error) {
			if r.URL.String() != "https://models.dev/api.json" || r.Method != http.MethodGet ||
				r.Header.Get("If-None-Match") != wantTag || r.Header.Get("Authorization") != "" {
				t.Fatalf("unexpected price request %v %v", r.URL, r.Header)
			}
			return &http.Response{StatusCode: status, Header: http.Header{"Etag": {`"catalog"`}}, Body: io.NopCloser(strings.NewReader(body))}, nil
		})}
		store.refresh(t.Context(), client, path)
	}
	refresh(http.StatusOK, priceFixture, "")
	rate := store.Rates(google, "new-model")
	if rate == nil || rate.Input != 1 || rate.Output != 2 || len(rate.Tiers) != 1 || rate.Tiers[0].Over != 272000 {
		t.Fatalf("missing base or context prices: %+v", rate)
	}
	tier := rate.Tiers[0].Rates
	if tier.Input != 4 || tier.Output != 2 || tier.CacheRead == nil || *tier.CacheRead != 0 ||
		tier.CacheWrite == nil || *tier.CacheWrite != 3 {
		t.Fatalf("incorrect inherited prices: %+v", tier)
	}
	if free := store.Rates(google, "free"); free == nil || free.Input != 0 || free.Output != 0 {
		t.Fatal("explicit zero price was lost")
	}
	for _, name := range []string{"missing", "invalid"} {
		if store.Rates(google, name) != nil {
			t.Errorf("accepted invalid prices for %q", name)
		}
	}
	custom := Definition{Category: CategoryCustom, Style: StyleOpenAI, BaseURL: "https://new.example/v1"}
	if got := store.Rates(custom, "team/model"); got == nil || got.Input != 5 {
		t.Fatalf("custom endpoint: %+v", got)
	}
	custom.BaseURL = "https://other.example/v1"
	if store.Rates(custom, "team/model") != nil {
		t.Fatal("applied another endpoint's prices")
	}
	deepseek, _ := Lookup("deepseek")
	if store.Rates(deepseek, "deepseek-v4-flash") == nil {
		t.Fatal("missing bundled fallback")
	}

	store.current.Store(nil)
	if wait := store.restore(path); wait <= 0 || wait > priceInterval || store.Rates(google, "new-model") == nil {
		t.Fatal("fresh cache should be used without an immediate download")
	}
	old := time.Now().Add(-2 * priceInterval)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
	store.current.Store(nil)
	if store.restore(path) != 0 || store.Rates(google, "new-model") == nil {
		t.Fatal("stale cache should be available immediately and revalidated")
	}
	refresh(http.StatusNotModified, "", `"catalog"`)
	if store.restore(path) == 0 {
		t.Fatal("304 did not renew the cache")
	}
	for _, body := range []string{"{}", "null", priceFixture + " garbage", `{"google":{"models":{`, `{"google":{"models":{"bad":{"cost":{"input":2}}}}}`} {
		refresh(http.StatusOK, body, `"catalog"`)
	}
	refresh(http.StatusServiceUnavailable, "", `"catalog"`)
	if got := store.Rates(google, "new-model"); got == nil || got.Input != 1 {
		t.Fatal("failed refresh lost the last good prices")
	}
	store.current.Store(nil)
	store.restore(path)
	if got := store.Rates(google, "new-model"); got == nil || got.Input != 1 {
		t.Fatal("failed refresh overwrote the disk cache")
	}
	refresh(http.StatusOK, strings.Replace(priceFixture, `"input":1`, `"input":6`, 1), `"catalog"`)
	if got := store.Rates(google, "new-model"); got == nil || got.Input != 6 || rate.Input != 1 {
		t.Fatal("updated rates should only apply to new lookups")
	}
}

func TestPriceLoopRefreshesAndStops(t *testing.T) {
	path := filepath.Join(t.TempDir(), "prices.json")
	if err := os.WriteFile(path, []byte("corrupt"), 0600); err != nil {
		t.Fatal(err)
	}
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		var store PriceStore
		var calls atomic.Int32
		client := &http.Client{Transport: priceTransport(func(r *http.Request) (*http.Response, error) {
			switch calls.Add(1) {
			case 1:
				return nil, context.DeadlineExceeded
			case 2:
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(priceFixture))}, nil
			default:
				<-r.Context().Done()
				return nil, r.Context().Err()
			}
		})}
		done := make(chan struct{})
		go func() {
			defer close(done)
			store.Run(ctx, client, path)
		}()
		time.Sleep(5*time.Minute - time.Second)
		synctest.Wait()
		if calls.Load() != 1 {
			t.Fatalf("expected one immediate refresh with a corrupt cache, got %d", calls.Load())
		}
		time.Sleep(time.Second)
		synctest.Wait()
		if calls.Load() != 2 || store.current.Load() == nil {
			t.Fatal("failed refresh was not retried after five minutes")
		}
		time.Sleep(5 * time.Minute)
		synctest.Wait()
		if calls.Load() != 3 {
			t.Fatal("expected periodic refresh after a successful download")
		}
		cancel()
		synctest.Wait()
		select {
		case <-done:
		default:
			t.Fatal("refresh kept running after shutdown")
		}
	})
}
