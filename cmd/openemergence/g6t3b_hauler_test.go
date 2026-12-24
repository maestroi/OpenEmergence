package main

// The M2 jobs-shift yardstick (checks/G4M2.sh, GOAL outcome 2 kept as a
// regression floor): every job is held by someone on some day, hauler included
// — goal-4 GOAL "Jobs" names the hauler (carries goods between storehouse,
// sites and workers) and README's job list ships it. Under the jobs-system
// defaults (rules/thriving.json, `shifts` 1) the shift jobs were the six in
// ShiftJobs and hauler was named by nobody on any day, so this pins the run
// level fact the yardstick measures: the default world names a hauler on some
// day of the same 30-day run (seed 1, 4320 ticks).

import (
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

func TestG6T3HaulerHeldInDefaultWorld(t *testing.T) {
	w := sim.NewWorld(1)
	w.SetBrain(llm.NewStub(1))
	for i := 0; i < 30*sim.DayTicks; i++ {
		w.Tick()
	}
	held, worked := 0, false
	for _, d := range w.DayStats() {
		if d.Jobs["hauler"] > 0 {
			held++
			if d.Actions["take"] > 0 || d.Actions["deliver"] > 0 {
				worked = true
			}
		}
	}
	if held == 0 {
		t.Errorf("the default world names nobody hauler on any of 30 days (GOAL outcome 2 / M2 yardstick)")
	}
	if !worked {
		t.Errorf("the hauler only carries its title: no haul day ever shows a take/deliver")
	}
}
