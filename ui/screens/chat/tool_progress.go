package chat

import (
	"gocode/internal/tools"
)

// callProgress is the latest progress a running tool call reported, and
// how many times it did, so its row redraws.
type callProgress struct {
	tools.Progress
	revision int
}

// setProgress records a running call's progress.
func (r *activeRun) setProgress(callID string, p tools.Progress) {
	if r.progress == nil {
		r.progress = map[string]*callProgress{}
	}
	cp, ok := r.progress[callID]
	if !ok {
		cp = &callProgress{}
		r.progress[callID] = cp
	}
	cp.Progress = p
	cp.revision++
}

// toolProgress returns the progress of a call still running, or nil.
func (c *ChatTab) toolProgress(callID string) *callProgress {
	if c.run == nil || !c.run.running[callID] {
		return nil
	}
	return c.run.progress[callID]
}
