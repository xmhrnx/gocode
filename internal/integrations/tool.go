package integrations

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"gocode/internal/llm"
	"gocode/internal/tools"
)

// OpenTool lets the agent open one of the user's apps, so that app's MCP
// tools join the agent's.
type OpenTool struct {
	Runner *Runner
	// Apps are the apps installed and allowed.
	Apps []App
	// Tools waits until the app's MCP server is connected and returns its
	// tools' names.
	Tools func(ctx context.Context, id string) []string
}

// toolsWait bounds waiting for an opened app's tools.
const toolsWait = 15 * time.Second

// Spec describes open_app, listing the apps and what they're for.
func (t OpenTool) Spec() llm.ToolSpec {
	var ids, lines []string
	for _, app := range t.Apps {
		ids = append(ids, app.ID)
		lines = append(lines, fmt.Sprintf("- %s (%s): %s", app.ID, app.Name, app.UseFor))
	}
	enum, _ := json.Marshal(ids)
	return llm.ToolSpec{
		Name: "open_app",
		Description: "Open one of the user's desktop apps so you can use it: its tools (mcp__<app>__…) join yours right after, " +
			"including ui_snapshot, ui_click, ui_type and screenshot, which drive its window as the user would, and any of its own. " +
			"Installed apps:\n" + strings.Join(lines, "\n"),
		Parameters: json.RawMessage(`{
  "type": "object",
  "properties": {"app": {"type": "string", "enum": ` + string(enum) + `, "description": "The app to open."}},
  "required": ["app"],
  "additionalProperties": false
}`),
	}
}

// Access reports that opening an app runs a program.
func (OpenTool) Access() tools.Access { return tools.AccessExecute }

// Summary names the app.
func (t OpenTool) Summary(raw json.RawMessage) string {
	var args struct{ App string }
	_ = json.Unmarshal(raw, &args)
	if app, ok := Lookup(args.App); ok {
		return "Open " + app.Name
	}
	return "Open an app"
}

// Run opens the app and reports its tools.
func (t OpenTool) Run(ctx context.Context, _ tools.Env, raw json.RawMessage) tools.Result {
	var args struct{ App string }
	if err := json.Unmarshal(raw, &args); err != nil {
		return tools.Errorf("%v", err)
	}
	app, ok := t.allowed(args.App)
	if !ok {
		return tools.Errorf("%q isn't one of the installed apps you may open", args.App)
	}
	if err := t.Runner.Start(ctx, app); err != nil {
		return tools.Errorf("%v", err)
	}
	wait, cancel := context.WithTimeout(ctx, toolsWait)
	defer cancel()
	names := t.Tools(wait, app.ID)
	if len(names) == 0 {
		return tools.Errorf("%s opened, but its tools didn't connect", app.Name)
	}
	return tools.Result{Output: fmt.Sprintf("%s is open. Its tools are yours now: %s.", app.Name, strings.Join(names, ", "))}
}

func (t OpenTool) allowed(id string) (App, bool) {
	for _, app := range t.Apps {
		if app.ID == id {
			return app, true
		}
	}
	return App{}, false
}

func (OpenTool) HostAction() {}
