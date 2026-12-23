package script

import (
	"testing"
	"time"
)

// budgets written through the old import path count, until the ones here are changed
func TestLegacyBudgets(t *testing.T) {
	defer func(f func() (time.Duration, time.Duration, time.Duration)) { LegacyBudgets = f }(LegacyBudgets)
	LegacyBudgets = func() (start, call, render time.Duration) { return time.Second, 2 * time.Millisecond, 3 * time.Second }
	if startBudget() != time.Second || callBudget() != 2*time.Millisecond || renderBudget() != 3*time.Second {
		t.Fatalf("the legacy budgets should count: %v %v %v", startBudget(), callBudget(), renderBudget())
	}
	old := CallBudget
	CallBudget = 9 * time.Millisecond
	defer func() { CallBudget = old }()
	if callBudget() != 9*time.Millisecond {
		t.Fatal("a budget set here wins")
	}
	if got := budget(false, time.Millisecond); got != 3*time.Second {
		t.Fatalf("a render takes the render budget: %v", got)
	}
}
