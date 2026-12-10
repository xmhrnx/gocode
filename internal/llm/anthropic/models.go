package anthropic

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"gocode/internal/llm"
	"gocode/internal/llm/httpapi"
)

type modelList struct {
	Data []struct {
		ID              string `json:"id"`
		DisplayName     string `json:"display_name"`
		MaxInputTokens  int    `json:"max_input_tokens"`
		MaxOutputTokens int    `json:"max_tokens"`
		Capabilities    struct {
			Effort map[string]json.RawMessage `json:"effort"`
		} `json:"capabilities"`
	} `json:"data"`
}

type supported struct {
	Supported bool `json:"supported"`
}

// efforts reads the effort levels from a model's capabilities: nil when
// the server doesn't report them.
func efforts(capability map[string]json.RawMessage) []string {
	if capability == nil {
		return nil
	}
	var all bool
	if err := json.Unmarshal(capability["supported"], &all); err != nil {
		return nil
	}
	levels := []string{}
	if !all {
		return levels
	}
	for _, level := range llm.Efforts {
		var leaf supported
		if raw, ok := capability[level]; ok && json.Unmarshal(raw, &leaf) == nil && leaf.Supported {
			levels = append(levels, level)
		}
	}
	return levels
}

// ListModels implements llm.Client.
func (c *Client) ListModels(ctx context.Context) ([]llm.ModelInfo, error) {
	var list modelList
	if err := httpapi.GetJSON(ctx, c.http, c.opts.BaseURL+"/models?limit=1000", c.header(), &list); err != nil {
		return nil, err
	}
	models := make([]llm.ModelInfo, 0, len(list.Data))
	for _, entry := range list.Data {
		models = append(models, llm.ModelInfo{ID: entry.ID, Name: entry.DisplayName, ContextWindow: entry.MaxInputTokens, MaxOutputTokens: entry.MaxOutputTokens,
			Efforts: efforts(entry.Capabilities.Effort)})
	}
	slices.SortFunc(models, func(a, b llm.ModelInfo) int { return strings.Compare(a.ID, b.ID) })
	return models, nil
}
