package llm

import "testing"

func TestFitEffort(t *testing.T) {
	tests := []struct {
		effort    string
		supported []string
		want      string
	}{
		{"", []string{"low"}, ""},
		{"high", []string{"low", "medium", "high"}, "high"},
		{"max", []string{"low", "medium", "high"}, "high"},
		{"minimal", []string{"low", "medium", "high", "xhigh", "max"}, "low"},
		{"medium", []string{"low", "high"}, "low"},
		{"high", nil, ""},
		{EffortOff, []string{"low", "high"}, EffortOff},
		{EffortOff, []string{}, ""},
	}
	for _, tt := range tests {
		if got := FitEffort(tt.effort, tt.supported); got != tt.want {
			t.Errorf("FitEffort(%q, %v) = %q, want %q", tt.effort, tt.supported, got, tt.want)
		}
	}
}
