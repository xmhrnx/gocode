package agenttools

import (
	"strings"
	"testing"

	"gocode/internal/tools"
)

func TestMemoryAddListRemoveClear(t *testing.T) {
	env := newTestEnv(t, nil)
	add := func(text string) tools.Result {
		return runTool(t, Memory{}, env, memoryArgs{Action: "add", Text: text})
	}
	if result := add("run go test ./... before committing"); result.IsError {
		t.Fatal(result.Output)
	}
	if result := add("run go test ./... before committing"); result.IsError || !strings.Contains(result.Output, "Already remembered") {
		t.Fatalf("duplicate: %+v", result)
	}
	list := runTool(t, Memory{}, env, memoryArgs{Action: "list"})
	if !strings.Contains(list.Output, "run go test ./...") {
		t.Fatalf("list: %q", list.Output)
	}
	remove := runTool(t, Memory{}, env, memoryArgs{Action: "remove", Text: "run go test ./... before committing"})
	if remove.IsError || !strings.Contains(remove.Output, "Forgot 1") {
		t.Fatalf("remove: %+v", remove)
	}
	clear := runTool(t, Memory{}, env, memoryArgs{Action: "clear"})
	if clear.IsError {
		t.Fatalf("clear: %+v", clear)
	}
	list = runTool(t, Memory{}, env, memoryArgs{Action: "list"})
	if !strings.Contains(list.Output, "no project memories") {
		t.Fatalf("empty list: %q", list.Output)
	}
}

func TestMemoryRejectsSecrets(t *testing.T) {
	env := newTestEnv(t, nil)
	result := runTool(t, Memory{}, env, memoryArgs{Action: "add", Text: "api key sk-abcdefghijklmnopqrstuvwxyz"})
	if !result.IsError || !strings.Contains(result.Output, "secret") {
		t.Fatalf("secret accepted: %+v", result)
	}
}

func TestMemoryIsInsideProject(t *testing.T) {
	env := newTestEnv(t, nil)
	env.WorkDir = ""
	result := runTool(t, Memory{}, env, memoryArgs{Action: "add", Text: "x"})
	if !result.IsError {
		t.Fatalf("memory without a project: %+v", result)
	}
}
