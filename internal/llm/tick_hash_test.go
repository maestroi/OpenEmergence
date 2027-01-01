package llm

import (
	"testing"

	"openemergence/internal/sim"
)

// TestTickHashesUnchanged pins ten days of three worlds on the merged engine
// (main's jobs system + goal-6's default rebalance): a later speed-up must
// never change the trajectory. The old v0.5.2 pins described the pre-merge
// ask-driven economy and were retired with it (PLAN T3 item 5, 2026-12-24);
// re-recorded again at T3a (the default world lives by rules/thriving.json)
// and once more when the jobs system gained its hauler leg (GOAL "Jobs":
// hauler carried goods between storehouse, sites and workers; the M2
// yardstick's hauler clause was red without it) — seeds 1-3 end 27/26/24
// alive, 0 deaths, births and a house by day 20 in all three, our build,
// 1440 ticks (.git/openloop-evidence/hauler-seeds123.txt). Recorded again on
// 0.16.0 with its default rules but for the ones set below, and again
// for families' own houses and the fisher cap on a site only, which
// changed how every village plays.
func TestTickHashesUnchanged(t *testing.T) {
	for seed, want := range map[int64]uint64{1: 0xcaa97e1439dcf6f0, 2: 0x2139a30822e87378, 3: 0xae7468f9e3b50eb1} {
		w := sim.NewWorld(seed)
		w.Rules().Set("disasters", 0) // recorded before fires (M14)
		w.Rules().Set("life_days", 120)
		w.Rules().Set("child_days", 12)
		w.Rules().Set("spread_day", 0) // recorded before spread_day
		w.Rules().Set("day_talk", 0)   // recorded before day talk
		w.Rules().Set("own_plans", 0)  // recorded before own plans
		w.SetBrain(NewStub(seed))
		for i := 0; i < 1440; i++ {
			w.Tick()
		}
		if got := w.StateHash(); got != want {
			t.Errorf("seed %d after 1440 ticks: state %016x, want %016x", seed, got, want)
		}
	}
}
