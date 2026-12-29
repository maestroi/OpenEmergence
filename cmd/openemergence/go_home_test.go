package main

import (
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// TestGoHomeCountsSleepers plays seed 5 to the night of day 40 with the
// built-in brain and counts, at 23:00, 02:00 and 05:00, the sleepers with
// a standing house who lie more than one step from their house's corner.
// At least 95 of 100 must sleep at home. Without the go_home repair the
// night routine sleeps walkers where they stand, and most fail.
func intAbs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func TestGoHomeCountsSleepers(t *testing.T) {
	w := sim.NewWorld(5)
	w.SetBrain(llm.NewStub(5))
	w.SetSafetyNet(true)
	bs := w.Buildings()
	count := func(label string) {
		bs = w.Buildings()
		sleepers, street := 0, 0
		for _, v := range w.Villagers() {
			if v.Dead || !v.Sleeping || v.Home < 0 || v.Home >= len(bs) {
				continue
			}
			b := bs[v.Home]
			if b.Kind != "house" || !b.Done || b.Burn > 0 || b.Ruined > 0 {
				continue
			}
			sleepers++
			if intAbs(v.X-b.X)+intAbs(v.Y-b.Y) > 1 {
				street++
			}
		}
		t.Logf("%s: %d sleepers, %d in the street", label, sleepers, street)
		if sleepers > 0 && street*20 > sleepers { // more than 5 in 100
			t.Errorf("%s: %d of %d sleepers lie more than one step from their house, want at most 5 in 100", label, street, sleepers)
		}
	}
	// Step to 23:00 of day 40, then on to 02:00 and 05:00.
	for w.CurrentTick() < 40*sim.DayTicks+138 {
		w.Tick()
	}
	count("23:00")
	for w.CurrentTick() < 41*sim.DayTicks+12 {
		w.Tick()
	}
	count("02:00")
	for w.CurrentTick() < 41*sim.DayTicks+30 {
		w.Tick()
	}
	count("05:00")
}
