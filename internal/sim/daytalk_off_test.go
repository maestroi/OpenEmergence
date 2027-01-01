package sim_test

import (
	"fmt"
	"testing"
)

// TestDayTalkOffIsTheOldGame is GOAL outcome 7: with day_talk 0, seeds 1
// to 3 for 14400 ticks end in the state the current rules produce with
// it off (families' own houses, the fisher cap on a site only,
// household beds on a finished house and the couple housing fix
// changed how every village plays).
func TestDayTalkOffIsTheOldGame(t *testing.T) {
	for seed, want := range map[int64]uint64{
		1: 0xf55f4efe6ce22491,
		2: 0xf4c7be53e6772391,
		3: 0xc16a5e7ada8e5835,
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
