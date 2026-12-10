package openai

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"gocode/internal/llm"
)

func serveJSON(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/models" && r.URL.Path != "/chat/completions" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return server
}

func TestListModelsShapes(t *testing.T) {
	cases := map[string]string{
		"openai":     `{"object":"list","data":[{"id":"b"},{"id":"a","context_length":8192}]}`,
		"ollama":     `{"models":[{"name":"b","model":"b"},{"name":"a","model":"a"}]}`,
		"bare array": `[{"id":"b"},{"id":"a"},{"id":"a"}]`,
	}
	for name, body := range cases {
		models, err := New(Options{BaseURL: serveJSON(t, 200, body).URL}).ListModels(context.Background())
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(models) != 2 || models[0].ID != "a" || models[1].ID != "b" || models[0].Name != "" {
			t.Errorf("%s: models = %+v", name, models)
		}
	}
}

func TestCompatiblePricingAndCacheUsage(t *testing.T) {
	body := `{"data":[{"id":"m","pricing":{"prompt":"0.000002","completion":0.000005,"input_cache_read":"0","input_cache_write":"unavailable"}}]}`
	models, err := New(Options{BaseURL: serveJSON(t, 200, body).URL}).ListModels(t.Context())
	if err != nil || len(models) != 1 || models[0].Rates == nil {
		t.Fatalf("no rates returned: %+v, %v", models, err)
	}
	got := models[0].Rates
	if got.Input != 2 || got.Output != 5 || got.CacheRead == nil || *got.CacheRead != 0 || got.CacheWrite != nil {
		t.Fatalf("bad rate normalization: %+v", got)
	}
	usage := chunkUsage{PromptTokens: 100, PromptCacheHitTokens: 30, CacheCreatedInputTokens: 10, Cost: []byte(`"0.001"`)}.toLLM()
	if usage.InputTokens != 60 || usage.CacheWriteTokens != 10 || usage.CostUSD == nil || *usage.CostUSD != .001 {
		t.Fatalf("bad usage normalization: %+v", usage)
	}
}

func TestHTTPErrorsBecomeAPIErrors(t *testing.T) {
	server := serveJSON(t, 401, `{"error":{"message":"Incorrect API key provided","type":"invalid_request_error"}}`)
	client := New(Options{BaseURL: server.URL})
	_, err := streamAll(t, client, llm.Request{Model: "m"})
	var apiErr *llm.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 401 || apiErr.Message != "Incorrect API key provided" {
		t.Errorf("stream error = %v", err)
	}
	if _, err := client.ListModels(context.Background()); !errors.As(err, &apiErr) {
		t.Errorf("models error = %v", err)
	}
}
