package openai

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"gocode/internal/llm"
)

type budgetTransport func(*http.Request) (*http.Response, error)

func (f budgetTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestBudgetRetriesWithLegacyKeyWhenEndpointRejectsModernKey(t *testing.T) {
	var n int
	c := New(Options{BaseURL: "https://fixture.invalid/v1", HTTPClient: &http.Client{
		Transport: budgetTransport(func(r *http.Request) (*http.Response, error) {
			n++
			var body chatRequest
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			switch n {
			case 1:
				if body.MaxCompletionTokens != 8192 || body.MaxTokens != 0 {
					t.Fatalf("wrong primary budget: %+v", body)
				}
				return &http.Response{StatusCode: 400, Body: io.NopCloser(strings.NewReader(
					`{"error":{"message":"Unrecognized request argument: max_completion_tokens"}}`))}, nil
			case 2:
				if body.MaxTokens != 8192 || body.MaxCompletionTokens != 0 {
					t.Fatalf("wrong fallback budget: %+v", body)
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(
					"data: {\"choices\":[{\"delta\":{\"content\":\"ok\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n"))}, nil
			default:
				t.Fatal("budget fallback repeated")
				return nil, nil
			}
		}),
	}})
	if err := c.Stream(t.Context(), llm.Request{Model: "fixture", MaxTokens: 8192}, func(llm.Event) {}); err != nil || n != 2 {
		t.Fatalf("attempts=%d, error=%v", n, err)
	}
}
