package agent

import "gocode/internal/llm"

const (
	// pruneProtectBytes keeps roughly the most recent 40k tokens of tool
	// output verbatim; older results are replaced by a short marker.
	pruneProtectBytes = 160_000
	// pruneMinimumBytes avoids rewriting the history for a few bytes.
	pruneMinimumBytes = 40_000
	prunedToolOutput  = "[older tool output pruned to save context]"
)

func (c Config) toolProtectBytes() int {
	protect := pruneProtectBytes
	if c.ContextWindow > 0 {
		protect = min(protect, max(8_000, c.ContextWindow/2))
	}
	return protect
}

// pruneToolResults returns a copy of history with the contents of old tool
// results dropped. Tool call IDs and names stay, so the provider still sees
// a valid call/result pair. The live history is never changed; the UI can
// still show the full output.
func pruneToolResults(history []llm.Message, protect int) []llm.Message {
	if protect <= 0 || len(history) == 0 {
		return history
	}
	total, pruned := 0, 0
	type target struct {
		message, part int
	}
	var targets []target
	for mi := len(history) - 1; mi >= 0; mi-- {
		for pi := len(history[mi].Parts) - 1; pi >= 0; pi-- {
			part := history[mi].Parts[pi]
			if part.Kind != llm.PartToolResult || part.ToolResult == nil {
				continue
			}
			size := len(part.ToolResult.Content)
			if part.ToolResult.Image != nil {
				size += 4800
			}
			if total >= protect {
				if size > 0 {
					targets = append(targets, target{mi, pi})
					pruned += size
				}
				continue
			}
			total += size
		}
	}
	if pruned < pruneMinimumBytes {
		return history
	}
	out := make([]llm.Message, len(history))
	copy(out, history)
	for _, target := range targets {
		if out[target.message].Parts == nil {
			continue
		}
		parts := make([]llm.Part, len(history[target.message].Parts))
		copy(parts, history[target.message].Parts)
		part := parts[target.part]
		result := *part.ToolResult
		result.Content = prunedToolOutput
		result.Image = nil
		part.ToolResult = &result
		parts[target.part] = part
		out[target.message].Parts = parts
	}
	return out
}
