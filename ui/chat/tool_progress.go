package chat

import (
	"fmt"
	"strings"

	"github.com/xmhrnx/giode/v2"

	"gocode/internal/tools"
	"gocode/ui/theme"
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

// progressView is a running call's progress bar and what it counts.
func progressView(p *callProgress) giode.Element {
	detail := p.Detail
	if p.Fraction >= 0 && !strings.Contains(detail, "%") {
		detail = fmt.Sprintf("%.0f%%  %s", p.Fraction*100, detail)
	}
	children := []giode.Element{}
	if p.Fraction >= 0 {
		children = append(children, giode.Progress(float32(p.Fraction), giode.Styles{Height: 6, BorderRadius: 3,
			Color: theme.Primary, Background: theme.SoftBorder}))
	}
	children = append(children, giode.Text(detail, giode.Styles{Color: theme.Muted, FontSize: theme.Sizes.Small,
		FontFamily: theme.CodeFont, MaxLines: 1, TextOverflow: giode.TextOverflowEllipsis}))
	return giode.Stack(giode.Styles{Width: -1, Gap: 6, Padding: giode.Inset{Left: 12, Right: 12, Bottom: 10}}, children...)
}
