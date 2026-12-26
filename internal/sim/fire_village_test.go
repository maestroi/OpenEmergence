package sim_test

import (
	"fmt"
	"testing"

	"openemergence/internal/sim"
)

// TestFireOffIsTheOldGame pins the game as it was before fire: seeds 1-3 play
// 60 days with the built-in brain to these states. With disasters 0 (the
// default until M14) and no fire ever started, the state hash stays the one
// from before this goal in every later item (GOAL "Conventions").
func TestFireOffIsTheOldGame(t *testing.T) {
	// Recorded on the untouched tree (HEAD before any fire code), 60 days.
	for i, want := range [3]uint64{0x4d0f00b421e6d2c7, 0x3948a4b39374a97a, 0xe833aae57290c444} {
		t.Run(fmt.Sprintf("seed%d", i+1), func(t *testing.T) {
			t.Parallel()
			w := peopled(t, int64(i+1), 64, nil)
			if ticks(w, 60*sim.DayTicks); w.StateHash() != want {
				t.Errorf("state %016x, was %016x", w.StateHash(), want)
			}
		})
	}
}
