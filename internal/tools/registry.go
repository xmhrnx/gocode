package tools

import (
	"slices"
	"sort"
	"strings"

	"gocode/internal/llm"
)

// Registry holds the available tools by name.
type Registry struct {
	byName map[string]Tool
}

// NewRegistry returns a registry holding tools.
func NewRegistry(tools ...Tool) *Registry {
	r := &Registry{byName: make(map[string]Tool, len(tools))}
	for _, tool := range tools {
		r.byName[tool.Spec().Name] = tool
	}
	return r
}

// Lookup returns the tool with the given name.
func (r *Registry) Lookup(name string) (Tool, bool) {
	tool, ok := r.byName[name]
	return tool, ok
}

// LookupFold returns the tool whose name matches without regard to case.
// Some models copy a tool name from a prompt or another harness with
// different capitalization; that should cost a retry, not a failed run.
func (r *Registry) LookupFold(name string) (Tool, bool) {
	if tool, ok := r.byName[name]; ok {
		return tool, true
	}
	for candidate, tool := range r.byName {
		if strings.EqualFold(candidate, name) {
			return tool, true
		}
	}
	return nil, false
}

// Specs returns the specs of the tools, sorted by name, leaving out those
// for which include returns false.
func (r *Registry) Specs(include func(Tool) bool) []llm.ToolSpec {
	specs := make([]llm.ToolSpec, 0, len(r.byName))
	for _, tool := range r.byName {
		if include == nil || include(tool) {
			specs = append(specs, tool.Spec())
		}
	}
	sort.Slice(specs, func(i, j int) bool { return specs[i].Name < specs[j].Name })
	return specs
}

// With returns a registry holding these tools and extra.
func (r *Registry) With(extra ...Tool) *Registry {
	all := make([]Tool, 0, len(r.byName)+len(extra))
	for _, tool := range r.byName {
		all = append(all, tool)
	}
	return NewRegistry(append(all, extra...)...)
}

// Without returns a registry holding these tools except the named ones.
func (r *Registry) Without(names ...string) *Registry {
	kept := make([]Tool, 0, len(r.byName))
	for name, tool := range r.byName {
		if !slices.Contains(names, name) {
			kept = append(kept, tool)
		}
	}
	return NewRegistry(kept...)
}
