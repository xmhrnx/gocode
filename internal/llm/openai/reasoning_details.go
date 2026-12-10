package openai

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"

	"gocode/internal/llm/jsonstr"
)

// reasoningDetails joins successive deltas of one reasoning block while
// keeping identity and signatures intact. Stream-only indices are removed
// on replay. Encrypted entries must remain opaque, even to the UI.
type reasoningDetails struct {
	blocks []*reasoningBlock
}

type reasoningBlock struct {
	fields map[string]json.RawMessage
	value  string
	text   strings.Builder
}

func (a *reasoningDetails) add(delta []json.RawMessage) {
	for _, raw := range delta {
		var fields map[string]json.RawMessage
		if json.Unmarshal(raw, &fields) != nil {
			continue
		}
		kind, _ := jsonstr.Decode(fields["type"])
		var value string
		switch kind {
		case "reasoning.text":
			value = "text"
		case "reasoning.summary", "summary":
			value = "summary"
		case "reasoning.encrypted":
		default:
			continue
		}
		var block *reasoningBlock
		if n := len(a.blocks); value != "" && n > 0 {
			prev := a.blocks[n-1]
			if string(prev.fields["type"]) == string(fields["type"]) && !reasoningConflict(prev.fields, fields) {
				block = prev
			}
		}
		if block == nil {
			block = &reasoningBlock{fields: make(map[string]json.RawMessage), value: value}
			a.blocks = append(a.blocks, block)
		}
		for key, field := range fields {
			if key == value {
				text, _ := jsonstr.Decode(field)
				block.text.WriteString(text)
			} else if present(field) {
				block.fields[key] = field
			}
		}
	}
}

func reasoningConflict(a, b map[string]json.RawMessage) bool {
	for _, field := range []string{"id", "index", "format", "signature"} {
		if present(a[field]) && present(b[field]) && string(a[field]) != string(b[field]) {
			return true
		}
	}
	return false
}

func present(raw json.RawMessage) bool {
	return len(raw) > 0 && string(raw) != "null" && string(raw) != `""`
}

func (a *reasoningDetails) complete() json.RawMessage {
	if len(a.blocks) == 0 {
		return nil
	}
	fields := make([]map[string]json.RawMessage, 0, len(a.blocks))
	for _, block := range a.blocks {
		delete(block.fields, "index")
		if block.value != "" {
			block.fields[block.value], _ = json.Marshal(block.text.String())
		}
		fields = append(fields, block.fields)
	}
	raw, _ := json.Marshal(fields)
	return raw
}

func (c *Client) replayScope(model string) string {
	if c.opts.Provider != "openrouter" {
		return ""
	}
	// Do not echo proprietary state to a different endpoint or model.
	scope := sha256.Sum256([]byte(c.opts.BaseURL + "\x00" + model))
	return "openrouter:reasoning:" + hex.EncodeToString(scope[:])
}
