package agent

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gocode/internal/llm"
	"gocode/internal/llm/openai"
	"gocode/internal/settings"
	"gocode/internal/tools"
	filetools "gocode/internal/tools/files"
)

type fixtureTransport func(*http.Request) (*http.Response, error)

func (f fixtureTransport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

// Exercise the actual HTTP wire, streamed finish handling and permissioned
// file tools together. The provider is scripted so no credentials are needed.
func TestWorkflowRecoversTruncatedWriteAndChecksResult(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "index.html")
	step := 0
	const page = "<h1>Project dashboard</h1>"
	client := openai.New(openai.Options{
		BaseURL: "https://fixture.invalid/v1",
		HTTPClient: &http.Client{Transport: fixtureTransport(func(req *http.Request) (*http.Response, error) {
			step++
			var wire struct {
				Messages []struct {
					Role       string
					Content    string
					ToolCallID string `json:"tool_call_id"`
				}
			}
			if err := json.NewDecoder(req.Body).Decode(&wire); err != nil {
				t.Fatal(err)
			}
			last := wire.Messages[len(wire.Messages)-1]
			var data string
			switch step {
			case 1:
				data = `{"choices":[{"finish_reason":"length","delta":{"tool_calls":[{"id":"cut","function":{"name":"write_file","arguments":"{\"path\":\"index.html\""}}]}}]}`
			case 2:
				if _, err := os.Stat(path); !os.IsNotExist(err) || !strings.Contains(last.Content, "output limit") {
					t.Fatalf("incomplete write affected project or was not recovered: %v, %q", err, last.Content)
				}
				data = `{"choices":[{"finish_reason":"tool_calls","delta":{"tool_calls":[{"id":"write","function":{"name":"write_file","arguments":"{\"path\":\"index.html\",\"content\":\"<h1>Project dashboard</h1>\"}"}}]}}]}`
			case 3:
				if last.Role != "tool" || last.ToolCallID != "write" {
					t.Fatalf("missing write result: %+v", last)
				}
				data = `{"choices":[{"finish_reason":"tool_calls","delta":{"tool_calls":[{"id":"replace","function":{"name":"write_file","arguments":"{\"path\":\"index.html\",\"content\":\"<h1>Project dashboard</h1><p>Overview</p>\"}"}}]}}]}`
			case 4:
				if last.ToolCallID != "replace" || !strings.Contains(last.Content, "Overwrote") {
					t.Fatalf("in-project replacement did not complete automatically: %+v", last)
				}
				data = `{"choices":[{"finish_reason":"tool_calls","delta":{"tool_calls":[{"id":"check","function":{"name":"read_file","arguments":"{\"path\":\"index.html\"}"}}]}}]}`
			case 5:
				if last.ToolCallID != "check" || !strings.Contains(last.Content, page+"<p>Overview</p>") {
					t.Fatalf("wrong verification output: %+v", last)
				}
				data = `{"choices":[{"finish_reason":"stop","delta":{"content":"Built and checked the dashboard."}}]}`
			default:
				t.Fatalf("unexpected extra API call %d", step)
			}
			return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"text/event-stream"}},
				Body: io.NopCloser(strings.NewReader("data: " + data + "\n\ndata: [DONE]\n\n"))}, nil
		})},
	})
	cfg := Config{Client: client, Model: "fixture", Env: tools.Env{WorkDir: dir},
		Tools:       tools.NewRegistry(filetools.WriteFile{}, filetools.ReadFile{}),
		Permissions: NewPermissions(ModeFullAccess, settings.Default().Agent), MaxSteps: 5}
	msgs, err := Run(t.Context(), cfg, []llm.Message{
		{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart("Build a dashboard with a heading.")}},
	}, func(Event) {})
	if err != nil || step != 5 || len(msgs) == 0 || msgs[len(msgs)-1].Text() != "Built and checked the dashboard." {
		t.Fatalf("step=%d err=%v msgs=%+v", step, err, msgs)
	}
	if actual, err := os.ReadFile(path); err != nil || string(actual) != page+"<p>Overview</p>" {
		t.Fatalf("page=%q err=%v", actual, err)
	}
}
