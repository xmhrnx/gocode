package agent

import (
	"context"
	"encoding/json"
	"testing"

	"gocode/internal/llm"
	"gocode/internal/tools"
)

type namedTool struct{ name string }

func (t namedTool) Spec() llm.ToolSpec             { return llm.ToolSpec{Name: t.name} }
func (t namedTool) Access() tools.Access           { return tools.AccessRead }
func (t namedTool) Summary(json.RawMessage) string { return t.name }
func (t namedTool) Run(context.Context, tools.Env, json.RawMessage) tools.Result {
	return tools.Result{Output: t.name}
}

func TestLookupToolRepairsNames(t *testing.T) {
	registry := tools.NewRegistry(namedTool{"read_file"}, namedTool{"bash"})
	for _, input := range []string{"read_file", "Read_File", "read", "READ"} {
		tool, ok := lookupTool(registry, input)
		if !ok || tool.Spec().Name != "read_file" {
			t.Errorf("%q did not repair to read_file: %v %v", input, ok, tool)
		}
	}
	if tool, ok := lookupTool(registry, "shell"); !ok || tool.Spec().Name != "bash" {
		t.Errorf("shell did not repair to bash")
	}
	if _, ok := lookupTool(registry, "nonsense"); ok {
		t.Error("unknown name resolved")
	}
}
