package chat

import "testing"

func TestReadOutputBudgetScalesWithContext(t *testing.T) {
	if got := readOutputBudget(0); got != 200_000 {
		t.Errorf("unknown context = %d", got)
	}
	if got := readOutputBudget(1_000_000); got != 200_000 {
		t.Errorf("large context = %d", got)
	}
	if got := readOutputBudget(32_000); got != 64_000 {
		t.Errorf("32k context = %d", got)
	}
	if got := readOutputBudget(8_000); got != 16_000 {
		t.Errorf("8k context = %d", got)
	}
}
