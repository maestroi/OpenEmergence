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
		1: 0xc47b5dd18372e6e3,
		2: 0xd9862a531ee1218a,
		3: 0x9645a3a4eb121a87,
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
