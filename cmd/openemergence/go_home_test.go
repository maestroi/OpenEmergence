package main

import (
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// TestGoHomeCountsSleepers plays seed 5 with the built-in brain and,
// over the ten nights from day 40, counts at 23:00, 02:00 and 05:00, the sleepers with
// a standing house who do not lie at their house's front door (the row
// just south of the footprint, over its squares — where the page shows
// someone asleep inside). At least 95 of 100 must sleep at the door.
// Without the go_home repair the night routine sleeps walkers where they
// stand, and most fail.
func TestGoHomeCountsSleepers(t *testing.T) {
	w := sim.NewWorld(5)
	w.SetBrain(llm.NewStub(5))
	w.SetSafetyNet(true)
	// Ten nights, not one: a single night of thirty sleepers turns on one
	// person who is still walking home.
	sleepers, street := map[int]int{}, map[int]int{}
	for w.CurrentTick() < 50*sim.DayTicks {
		w.Tick()
		tod := w.CurrentTick() % sim.DayTicks
		if w.CurrentTick() < 40*sim.DayTicks || tod != 138 && tod != 12 && tod != 30 { // 23:00, 02:00, 05:00
			continue
		}
		bs := w.Buildings()
		for _, v := range w.Villagers() {
			if v.Dead || !v.Sleeping || v.Home < 0 || v.Home >= len(bs) {
				continue
			}
			b := bs[v.Home]
			if b.Kind != "house" || !b.Done || b.Burn > 0 || b.Ruined > 0 {
				continue
			}
			sleepers[tod]++
			fw, fh := b.Span()
			if !(v.Y == b.Y+fh && v.X >= b.X && v.X < b.X+fw) {
				street[tod]++
			}
		}
	}
	for _, tod := range []int{138, 12, 30} {
		t.Logf("%02d:00: %d sleepers, %d not at the door", tod/6, sleepers[tod], street[tod])
		if sleepers[tod] == 0 || street[tod]*20 > sleepers[tod] { // more than 5 in 100
			t.Errorf("%02d:00: %d of %d sleepers do not lie at their house's front door, want at most 5 in 100", tod/6, street[tod], sleepers[tod])
		}
	}
}
