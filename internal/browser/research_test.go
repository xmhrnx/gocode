package browser

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"gocode/internal/tools"
)

func TestResearchSearchReadsVisiblePage(t *testing.T) {
	const query = "giode & webview"
	var shown string
	tool := ResearchTool{
		Show: func(_ context.Context, address string) error {
			shown = address
			return nil
		},
		Evaluate: func(_ context.Context, script string) (string, error) {
			if shown != SearchURL(query) || !strings.Contains(script, `"action":"snapshot"`) {
				t.Fatalf("showed %q before evaluating %q", shown, script)
			}
			return `{"output":"The current DuckDuckGo page"}`, nil
		},
	}
	out := tool.Run(t.Context(), tools.Env{}, json.RawMessage(`{"action":"search","query":"giode & webview"}`))
	if out.IsError || out.Output != "The current DuckDuckGo page" {
		t.Fatalf("unexpected search result: %+v", out)
	}
}

func TestResearchPassesTypeCommandAsData(t *testing.T) {
	text := "\"); alert(1); //"
	args, err := json.Marshal(researchArgs{Action: "type", Ref: 7, Text: &text})
	if err != nil {
		t.Fatal(err)
	}
	tool := ResearchTool{Evaluate: func(_ context.Context, script string) (string, error) {
		prefix := "(" + pageScript + ")("
		data, found := strings.CutPrefix(script, prefix)
		var decoded researchArgs
		if !found || json.Unmarshal([]byte(strings.TrimSuffix(data, ")")), &decoded) != nil ||
			decoded.Text == nil || *decoded.Text != text || decoded.Ref != 7 {
			t.Fatalf("command arguments were not encoded as data: %s", data)
		}
		return `{"output":"Typed into [7]."}`, nil
	}}
	if out := tool.Run(t.Context(), tools.Env{}, args); out.IsError || out.Output != "Typed into [7]." {
		t.Fatalf("unexpected type result: %+v", out)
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
