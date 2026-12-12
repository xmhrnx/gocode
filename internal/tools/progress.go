package tools

// Progress is how far a long tool call is, for a progress bar in the
// chat: a download, or a command printing percentages.
type Progress struct {
	// Fraction is from 0 to 1, or negative when the total is unknown.
	Fraction float64 `json:"fraction"`
	// Detail says what the numbers are, e.g. "12.4 MB of 40 MB".
	Detail string `json:"detail,omitempty"`
}

// Report sends p to the UI when it follows the call.
func (e Env) Report(p Progress) {
	if e.Progress != nil {
		e.Progress(p)
	}
}

// ProgressEvery is how often a running call reports its progress.
const ProgressEvery = progressEvery
