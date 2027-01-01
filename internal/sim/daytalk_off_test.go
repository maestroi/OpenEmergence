package sim_test

import (
	"fmt"
	"testing"
)

// TestDayTalkOffIsTheOldGame is GOAL outcome 7: with day_talk 0, seeds 1
// to 3 for 14400 ticks end in the state the current rules produce with
// it off (families' own houses, the fisher cap on a site only, and
// household beds on a finished house changed how every village plays).
func TestDayTalkOffIsTheOldGame(t *testing.T) {
	for seed, want := range map[int64]uint64{
		1: 0xf55f4efe6ce22491,
		2: 0x9933aa4c66f4be6e,
		3: 0x0b6f67f38c2fee09,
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
