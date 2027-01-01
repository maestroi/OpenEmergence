package sim_test

import (
	"fmt"
	"testing"
)

// TestDayTalkOffIsTheOldGame is GOAL outcome 7: with day_talk 0, seeds 1
// to 3 for 14400 ticks end in the same state as the version before this
// goal (the hashes the binary printed before day talk existed).
func TestDayTalkOffIsTheOldGame(t *testing.T) {
	for seed, want := range map[int64]uint64{
		1: 0x3e63609c972d923e,
		2: 0x1f042b872cf78230,
		3: 0xe39bf8397df0744f,
	} {
		t.Run(fmt.Sprintf("seed%d", seed), func(t *testing.T) {
			t.Parallel()
			w := peopled(t, seed, 64, map[string]int{"day_talk": 0, "own_plans": 0})
			w.SetSafetyNet(true) // run's default (--safety-net on)
			ticks(w, 14400)
			if got := w.StateHash(); got != want {
				t.Errorf("state %016x after 14400 ticks with day_talk 0, want %016x", got, want)
			}
		})
	}
}
