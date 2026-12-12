package agent

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/websocket"

	"gocode/internal/browser"
	"gocode/internal/llm"
	"gocode/internal/llm/openai"
	"gocode/internal/prompts"
	"gocode/internal/settings"
	"gocode/internal/skills"
	"gocode/internal/tools"
	filetools "gocode/internal/tools/files"
)

// Run the real extension, bridge and workspace tools against a deterministic
// provider. Opt-in keeps the ordinary Go suite independent of Chromium/Node:
// cd browser-extension && npm ci && npm run build
// GOCODE_BROWSER_E2E=1 go test ./internal/agent -run TestBuiltAppBrowserWorkflow -v
func TestBuiltAppBrowserWorkflow(t *testing.T) {
	mode := os.Getenv("GOCODE_BROWSER_E2E")
	if mode != "1" && mode != "page" {
		t.Skip("set GOCODE_BROWSER_E2E=1 or page with Chromium, Node and the built extension")
	}
	chromium, err := exec.LookPath("chromium")
	if err != nil {
		t.Fatal(err)
	}
	dist, err := filepath.Abs("../../browser-extension/dist")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dist, "inspect.js")); err != nil {
		t.Fatalf("build the browser extension: %v", err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	root := t.TempDir()
	writeFixture(t, root, "web/AGENTS.md", "Use a button labeled Increase for the counter.")
	writeFixture(t, root, ".opencode/skills/frontend/SKILL.md", "---\nname: frontend\ndescription: Verify a rendered UI\n---\nInspect before and after clicking.\n")
	app := httptest.NewServer(http.FileServer(http.Dir(filepath.Join(root, "web"))))
	defer app.Close()
	bridge := browser.New()
	port := freeBrowserPort(t)
	bridge.Sync(true, port)
	defer bridge.Close()
	if status := bridge.Status(); !status.Listening {
		t.Fatalf("browser bridge not listening: %+v", status)
	}

	profile := t.TempDir()
	logPath := filepath.Join(t.TempDir(), "chromium.log")
	log, err := os.Create(logPath)
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	driverArgs := []string{"testdata/share_fixture_tab.mjs", chromium, profile, dist, strconv.Itoa(port)}
	if mode == "page" {
		driverArgs = []string{"testdata/browser_fixture_page.mjs", chromium, profile, dist, app.URL}
	}
	driver := exec.CommandContext(ctx, "node", driverArgs...)
	driver.Stderr = log
	in, err := driver.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := driver.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := driver.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = in.Close(); _ = driver.Wait() }()
	driverOut := bufio.NewReader(out)
	line, err := driverOut.ReadString('\n')
	if err != nil || strings.TrimSpace(line) != "READY" {
		chromeLog, _ := os.ReadFile(logPath)
		t.Fatalf("share fixture tab: %q %v\n%s", line, err, chromeLog)
	}
	if mode == "page" {
		peer := joinFixtureBridge(t, port)
		defer peer.Close()
		go relayFixtureBrowser(peer, in, driverOut)
	}
	for !bridge.Status().Inspection && ctx.Err() == nil {
		time.Sleep(20 * time.Millisecond)
	}
	if !bridge.Status().Inspection {
		t.Fatal("the browser did not advertise inspection")
	}

	appHTML := `<!doctype html><meta name="viewport" content="width=device-width"><title>Counter fixture</title><style>body{background:#eef2ff;padding:24px;font:24px system-ui}</style><h1>Counter fixture</h1><p id="state">Count: 0</p><button id="inc">Increase</button><script>let n=0; document.getElementById("inc").onclick=()=>document.getElementById("state").textContent="Count: "+ ++n;</script>`
	var step int
	client := openai.New(openai.Options{
		BaseURL: "https://fixture.invalid/v1",
		HTTPClient: &http.Client{Transport: fixtureTransport(func(req *http.Request) (*http.Response, error) {
			step++
			data, err := io.ReadAll(req.Body)
			if err != nil {
				t.Fatal(err)
			}
			var wire struct {
				MaxTokens int `json:"max_completion_tokens"`
				Messages  []struct {
					Role    string
					Content json.RawMessage
					CallID  string `json:"tool_call_id"`
				}
			}
			if err := json.Unmarshal(data, &wire); err != nil {
				t.Fatal(err)
			}
			if wire.MaxTokens != 8192 {
				t.Fatalf("provider saw output cap %d", wire.MaxTokens)
			}
			var lastTool string
			for _, msg := range wire.Messages {
				if msg.Role == "tool" {
					_ = json.Unmarshal(msg.Content, &lastTool)
				}
			}
			var name, id string
			var args any
			switch step {
			case 1:
				requireFixtureText(t, string(data), "frontend: Verify a rendered UI", "browser-verification",
					"gocode: Answer questions about GoCode itself", "exercise a representative interaction",
					"Build one complete path through that job first")
				name, id, args = "skill", "skill-1", map[string]string{"name": "frontend"}
			case 2:
				requireFixtureText(t, lastTool, "Inspect before and after clicking.")
				name, id, args = "list_dir", "scope-1", map[string]string{"path": "web"}
			case 3:
				requireFixtureText(t, lastTool, "Use a button labeled Increase")
				name, id, args = "write_file", "write-1", map[string]string{"path": "web/index.html", "content": appHTML}
			case 4:
				requireFixtureText(t, lastTool, "index.html")
				name, id, args = "browser", "open-1", map[string]string{"action": "open", "url": app.URL}
			case 5:
				requireFixtureText(t, lastTool, "Counter fixture")
				name, id, args = "browser", "inspect-1", map[string]string{"action": "inspect"}
			case 6:
				requireFixtureText(t, lastTool, "Count: 0", "horizontal overflow: 0px", "Broken images: 0")
				requireFixtureText(t, string(wire.Messages[len(wire.Messages)-1].Content), "data:image/jpeg;base64,")
				name, id, args = "browser", "click-1", map[string]string{"action": "click", "selector": "#inc"}
			case 7:
				requireFixtureText(t, lastTool, "Clicked")
				name, id, args = "browser", "inspect-2", map[string]any{"action": "inspect", "screenshot": false}
			case 8:
				requireFixtureText(t, lastTool, "Count: 1")
				return fixtureSSE(`{"choices":[{"finish_reason":"stop","delta":{"content":"Built and verified the counter in Chromium."}}]}`), nil
			default:
				t.Fatalf("unexpected provider request %d", step)
			}
			raw, _ := json.Marshal(args)
			delta, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{
				"finish_reason": "tool_calls",
				"delta": map[string]any{"tool_calls": []any{map[string]any{
					"id": id, "function": map[string]string{"name": name, "arguments": string(raw)},
				}}},
			}}})
			return fixtureSSE(string(delta)), nil
		})},
	})
	available, _ := skills.DiscoverLocal("", root)
	available = append(available, skills.BrowserVerification())
	const maxSteps = 8
	var spend llm.Spend
	cfg := Config{
		Client: llm.Meter(client, nil, spend.Add), Model: "fixture", ToolGuidance: prompts.ToolGuidance, LoadProjectRules: true,
		System: prompts.Build(prompts.DefaultAgent(), "", prompts.Vars{WorkDir: root}, true),
		Env:    tools.Env{WorkDir: root}, ContextWindow: 65_536, ModelMaxTokens: 8192, MaxSteps: maxSteps,
		Permissions: NewPermissions(ModeAsk, settings.Default().Agent),
		Ask: func(context.Context, PermissionRequest) PermissionAnswer {
			return PermissionAnswer{Decision: DecisionAllow}
		},
		Tools: tools.NewRegistry(filetools.ListDir{}, filetools.ReadFile{}, filetools.WriteFile{}, skills.NewCatalogTool(available), browser.Tool{Bridge: bridge}),
	}
	added, err := Run(ctx, cfg, []llm.Message{
		{Role: llm.RoleUser, Parts: []llm.Part{llm.TextPart("Build a counter app and check that the button increments it.")}},
	}, func(Event) {})
	if err != nil || step != maxSteps || len(added) == 0 {
		t.Fatalf("workflow stopped at step %d: %v", step, err)
	}
	requireFixtureText(t, added[len(added)-1].Text(), "Built and verified the counter")
	if spend.Reported != maxSteps || spend.USD < 0.003999 || spend.USD > 0.004001 || spend.Unknown != 0 {
		t.Fatalf("unexpected run cost: %+v", spend)
	}
}

func fixtureSSE(data string) *http.Response {
	return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"text/event-stream"}},
		Body: io.NopCloser(strings.NewReader("data: " + data + "\n\ndata: {\"choices\":[],\"usage\":{\"prompt_tokens\":300,\"completion_tokens\":50,\"cost\":0.0005}}\n\ndata: [DONE]\n\n"))}
}

func requireFixtureText(t *testing.T, actual string, checks ...string) {
	t.Helper()
	for _, check := range checks {
		if !strings.Contains(actual, check) {
			t.Fatalf("missing %q in %.1000s", check, actual)
		}
	}
}

func freeBrowserPort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func joinFixtureBridge(t *testing.T, port int) *websocket.Conn {
	t.Helper()
	target := (&url.URL{Scheme: "ws", Host: net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), Path: browser.Path}).String()
	socket, err := websocket.Dial(target, "", "chrome-extension://gocode-local-fixture")
	if err != nil {
		t.Fatal(err)
	}
	if err := websocket.JSON.Send(socket, map[string]any{"type": "hello", "browser": "Chromium page fixture", "inspection": true}); err != nil {
		_ = socket.Close()
		t.Fatal(err)
	}
	return socket
}

func relayFixtureBrowser(peer *websocket.Conn, in io.Writer, out *bufio.Reader) {
	for {
		var request string
		if err := websocket.Message.Receive(peer, &request); err != nil {
			return
		}
		if _, err := io.WriteString(in, request+"\n"); err != nil {
			return
		}
		reply, err := out.ReadString('\n')
		if err != nil {
			return
		}
		if err := websocket.Message.Send(peer, strings.TrimSuffix(reply, "\n")); err != nil {
			return
		}
	}
}
