package chat

import (
	"context"
	"time"

	"gocode/internal/llm"
)

// newActiveRun returns the state of a run starting now.
func newActiveRun(cancel context.CancelFunc) *activeRun {
	return &activeRun{cancel: cancel, started: time.Now(), running: map[string]bool{}, finished: map[string]llm.ToolResult{}}
}
