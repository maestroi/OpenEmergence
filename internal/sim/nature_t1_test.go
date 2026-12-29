package sim_test

// nature_t1_test.go — goal-8 M5 regression: the loop's T1 load-test check
// (run --seed 1 --ticks 1440 --villagers 25 --resource-scale 2, a fixed
// rules file) pins the load world's survivor count; this test is its old-
// world twin (town/people/tidy 0). With
// `nature` 1 the new-world default the forest regrows slower, which pulled
// two births out of the load world by day 10. GOAL.md: every number is a
// free first guess, and M6 re-tunes tree_days against the outcomes; tree_days
// 4 keeps the regrow close enough to the old forest that the load world's
// births land where the check was recorded. This test is the sim-level twin
// of that check: the same world, the same tick count, the same pin.

import (
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

func TestNatureT1LoadWorld(t *testing.T) {
	w := sim.NewWorldScaled(1, 25, 2) // the T1 knobs, the stock map size
	if err := w.SetRule("town", 0); err != nil {
		t.Fatal(err)
	}
	if err := w.SetRule("people", 0); err != nil { // the number is from before the rule people
		t.Fatal(err)
	}
	if err := w.SetRule("tidy", 0); err != nil { // and from before the rule tidy
		t.Fatal(err)
	}
	if err := w.SetRule("go_home", 0); err != nil { // and from before the rule go_home
		t.Fatal(err)
	}
	w.SetBrain(llm.NewStub(1)) // run --llm stub's brain
	for k := 0; k < 1440; k++ {
		w.Tick()
	}
	if got := w.Survivors(); got != 34 {
		t.Fatalf("the T1 load world ended with %d survivors, want 34", got)
	}
}
