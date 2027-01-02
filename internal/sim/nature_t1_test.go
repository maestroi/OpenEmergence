package sim_test

// nature_t1_test.go — goal-8 M5 regression: the loop's T1 load-test check
// (run --seed 1 --ticks 1440 --villagers 25 --resource-scale 2, a fixed
// rules file) pins the load world's survivor count; this test is its old-
// world twin: the same world, the same tick count, the same pin.

import (
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

func TestNatureT1LoadWorld(t *testing.T) {
	w := sim.NewWorldScaled(1, 25, 2) // the T1 knobs, the stock map size
	w.SetBrain(llm.NewStub(1))        // run --llm stub's brain
	for k := 0; k < 1440; k++ {
		w.Tick()
	}
	if got := w.Survivors(); got != 33 {
		t.Fatalf("the T1 load world ended with %d survivors, want 33", got)
	}
}
