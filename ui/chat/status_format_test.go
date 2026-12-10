package chat

import (
	"testing"
	"time"

	"gocode/internal/llm"
)

func TestCostLabelDistinguishesEstimatesAndUnknowns(t *testing.T) {
	for spend, want := range map[llm.Spend]string{
		{Reported: 1}:                        "$0.00",
		{USD: 0.0081, Estimated: 1}:          "Est. $0.0081",
		{USD: 0.25, Reported: 1, Unknown: 1}: "$0.25+",
		{Unknown: 3}:                         "Cost unavailable",
	} {
		if got := formatSpend(spend); got != want {
			t.Errorf("formatSpend(%+v) = %q, want %q", spend, got, want)
		}
	}
}

func TestWorkingTime(t *testing.T) {
	for d, want := range map[time.Duration]string{
		9 * time.Second:                 "9s",
		65 * time.Second:                "1m 05s",
		59*time.Minute + 59*time.Second: "59m 59s",
		2*time.Hour + 3*time.Minute:     "2h 03m",
	} {
		if got := workingTime(d); got != want {
			t.Errorf("workingTime(%v) = %q, want %q", d, got, want)
		}
	}
}

func TestCleanTitle(t *testing.T) {
	for reply, want := range map[string]string{
		"\"Fix the parser\"\n":           "Fix the parser",
		"Title: Add dark mode.":          "Add dark mode",
		"  **Refactor tokenizer**  \nok": "Refactor tokenizer",
	} {
		if got := cleanTitle(reply); got != want {
			t.Errorf("cleanTitle(%q) = %q, want %q", reply, got, want)
		}
	}
}
