package browser

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"gocode/internal/tools"
)

type searchTransport func(*http.Request) (*http.Response, error)

func (f searchTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestResearchShowsTheSearchItReads(t *testing.T) {
	const query = "giode & webview"
	const html = `
		<a class="result__a" href="//duckduckgo.com/l/?uddg=https%3A%2F%2Fexample.com%2Fdocs">Giode <b>WebView</b></a>
		<a class="result__a" href="https://example.org/">Other result</a>
		<a class="result__a" href="javascript:alert(1)">Invalid destination</a>`
	var shown string
	tool := ResearchTool{
		Show: func(_ context.Context, address string) error {
			shown = address
			return nil
		},
		Client: &http.Client{Transport: searchTransport(func(req *http.Request) (*http.Response, error) {
			if req.URL.String() != shown || req.URL.Query().Get("q") != query {
				t.Fatalf("fetched %q after showing %q", req.URL, shown)
			}
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(html))}, nil
		})},
	}
	out := tool.Run(t.Context(), tools.Env{}, json.RawMessage(`{"action":"search","query":"giode & webview"}`))
	if out.IsError || !strings.Contains(out.Output, "Giode WebView\n   https://example.com/docs") ||
		!strings.Contains(out.Output, "Other result\n   https://example.org/") || strings.Contains(out.Output, "Invalid destination") {
		t.Fatalf("unexpected search result: %s", out.Output)
	}
}

func TestResearchOpensWebPagesOnly(t *testing.T) {
	var shown []string
	tool := ResearchTool{Show: func(_ context.Context, address string) error {
		shown = append(shown, address)
		return nil
	}}
	for _, address := range []string{"file:///etc/hosts", "https://name:secret@example.com", "//example.com"} {
		req, _ := json.Marshal(researchArgs{Action: "open", URL: address})
		if out := tool.Run(t.Context(), tools.Env{}, req); !out.IsError {
			t.Errorf("opened invalid address %q", address)
		}
	}
	const valid = "https://example.com/documentation"
	req, _ := json.Marshal(researchArgs{Action: "open", URL: valid})
	if out := tool.Run(t.Context(), tools.Env{}, req); out.IsError || len(shown) != 1 || shown[0] != valid {
		t.Fatalf("opening %q returned %+v, shown %v", valid, out, shown)
	}
}
