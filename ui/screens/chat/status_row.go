package chat

import (
	"fmt"
	"time"
)

// statusRow shows that the agent is working, for how long, and any retry
// in progress.
type statusRow struct {
	rowBase
}

func newStatusRow(tab *ChatTab) *statusRow { return &statusRow{rowBase{tab: tab}} }

func (r *statusRow) version() int { return int(r.elapsed() / time.Second) }

func (r *statusRow) elapsed() time.Duration {
	if r.tab.run == nil {
		return 0
	}
	return time.Since(r.tab.run.started)
}

// progress is how long the run has worked and, once the model has
// written something, how fast: "1m 05s · 63 tok/s".
func (r *statusRow) progress(run *activeRun) string {
	text := workingTime(r.elapsed())
	if perSecond := run.shownTokensPerSecond(); perSecond > 0 {
		text += fmt.Sprintf(" · %.0f tok/s", perSecond)
	}
	return text
}

// workingTime shows seconds, then minutes and seconds from a minute on,
// then hours and minutes from an hour on.
func workingTime(d time.Duration) string {
	s := int(d / time.Second)
	switch {
	case s < 60:
		return fmt.Sprintf("%ds", s)
	case s < 3600:
		return fmt.Sprintf("%dm %02ds", s/60, s%60)
	}
	return fmt.Sprintf("%dh %02dm", s/3600, s%3600/60)
}
