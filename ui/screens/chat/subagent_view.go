package chat

import ()

// taskProgress returns the progress of a running task's sub-agent, or nil.
func (c *ChatTab) taskProgress(callID string) *subagentProgress {
	if c.run == nil {
		return nil
	}
	return c.run.subagents[callID]
}
