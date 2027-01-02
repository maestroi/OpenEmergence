package sim_test

// A village saved while somebody plants a tree, roots grow in winter and eggs
// lie ready goes on exactly like one that was never saved, from 5 different
// ticks, and replays.

import (
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

func TestNatureSaves(t *testing.T) {
	// --- a village saved while somebody plants a tree, roots grow in winter
	// and eggs lie ready goes on exactly like one that was never saved, from 5
	// different ticks, and replays ---
	{
		w := sim.NewWorld(9)
		w.SetRule("own_plans", 0) // the save points are those of this seed before plans of their own
		w.SetBrain(llm.NewStub(9))
		// 200 days: the henhouse comes late now, so eggs and a
		// winter with roots only meet in the fourth winter.
		const budget = 200 * sim.DayTicks
		var hs []uint64 // the never-saved world's hash after every tick
		var ticks [5]int
		var docs [5]sim.SaveDoc
		var found [5]bool
		for tick := 1; tick <= budget; tick++ {
			w.Tick()
			hs = append(hs, w.StateHash())
			if w.ProbeWinter() && w.ProbeRoots() > 0 && w.ProbeEggs() > 0 &&
				(w.ProbeSaplings() > 0 || w.ProbePlanting()) {
				for k := 0; k < 5; k++ {
					if !found[k] && (k == 0 || (found[k-1] && tick >= ticks[k-1]+30)) {
						found[k], ticks[k], docs[k] = true, tick, w.Snapshot()
						break
					}
				}
			}
			if found[4] {
				for k := 0; k < 600; k++ { // a tail past the last save point
					w.Tick()
					hs = append(hs, w.StateHash())
				}
				break
			}
		}
		for k := range found {
			if !found[k] {
				t.Fatalf("the world never held planting, winter roots and eggs at once within %d ticks (save point %d)", budget/sim.DayTicks, k)
			}
		}
		for k := 0; k < 5; k++ {
			half, err := sim.LoadSave(docs[k])
			if err != nil {
				t.Fatalf("save point %d (tick %d): LoadSave: %v", k, ticks[k], err)
			}
			half.SetBrain(llm.NewStub(9))
			for tick := ticks[k] + 1; tick <= len(hs); tick++ {
				half.Tick()
				if half.StateHash() != hs[tick-1] {
					t.Fatalf("save point %d (tick %d): the loaded world differs at tick %d", k, ticks[k], tick)
				}
			}
			if r := sim.ReplaySave(docs[k]); !r.OK {
				t.Fatalf("save point %d (tick %d) does not replay: tick %d %v", k, ticks[k], r.DifferTick, r.Err)
			}
		}
	}
}
