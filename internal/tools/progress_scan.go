package tools

import (
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// percentPattern finds a percentage, such as curl's "45.2", wget's
// "45%" or tqdm's " 45%|".
var percentPattern = regexp.MustCompile(`(\d{1,3}(?:\.\d+)?)\s?%`)

// progressEvery is the fastest a command's progress is reported.
const progressEvery = 150 * time.Millisecond

// progressScanner watches a command's output for the percentages that
// downloads and installers print, usually rewriting one line with \r,
// and reports the latest.
type progressScanner struct {
	env  Env
	mu   sync.Mutex
	line []byte
	last time.Time
	sent float64
}

func newProgressScanner(env Env) *progressScanner { return &progressScanner{env: env, sent: -1} }

// Write takes output; it never fails.
func (s *progressScanner) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, b := range p {
		if b == '\r' || b == '\n' {
			s.scan()
			s.line = s.line[:0]
			continue
		}
		if len(s.line) < 512 {
			s.line = append(s.line, b)
		}
	}
	s.scan() // a line still being drawn counts too
	return len(p), nil
}

// scan reports the line's last percentage, at most every progressEvery
// unless it reached 100%.
func (s *progressScanner) scan() {
	matches := percentPattern.FindAllSubmatch(s.line, -1)
	if len(matches) == 0 {
		return
	}
	value, err := strconv.ParseFloat(string(matches[len(matches)-1][1]), 64)
	if err != nil || value > 100 {
		return
	}
	fraction := value / 100
	now := time.Now()
	if fraction == s.sent || (fraction < 1 && now.Sub(s.last) < progressEvery) {
		return
	}
	s.sent, s.last = fraction, now
	s.env.Report(Progress{Fraction: fraction, Detail: shorten(strings.TrimSpace(string(s.line)), 90)})
}

// NewProgressScanner returns a writer that reports a command's progress.
func NewProgressScanner(env Env) *ProgressScanner { return newProgressScanner(env) }

// ProgressScanner is exported for tools outside this package.
type ProgressScanner = progressScanner
