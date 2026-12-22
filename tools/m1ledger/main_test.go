// TDD for the m1ledger probe: the per-game-day in/out accumulation is the
// tool's whole job, so it is pinned here against synthetic stock snapshots —
// the day bucketing (ticksPerDay boundary) and the four flow counters
// (food/fish in and out) must match a hand-computed ledger.
package main

import (
	"testing"

	"openemergence/internal/sim"
)

func TestFlowsBucketsByDayAndCounts(t *testing.T) {
	// 3 days of 4 ticks each (synthetic ticksPerDay). Delta index i (the
	// change during tick i-1) lands in day (i-1)/4: i 1-4 → day 0, i 5-8 →
	// day 1, i 9-11 → day 2.
	snaps := []sim.Village{
		{Food: 20, Fish: 0}, // t0 day0: baseline
		{Food: 19, Fish: 0}, // t1 day0: -1 food (a storehouse meal)
		{Food: 18, Fish: 0}, // t2 day0: -1 food
		{Food: 18, Fish: 2}, // t3 day0: +2 fish (a deposit)
		{Food: 23, Fish: 2}, // t4 day1: +5 food (crops/bank)
		{Food: 23, Fish: 2}, // t5 day1: no change
		{Food: 22, Fish: 1}, // t6 day1: -1 food, -1 fish (eat own carry)
		{Food: 22, Fish: 1}, // t7 day1: no change
		{Food: 22, Fish: 1}, // t8 day2: no change
		{Food: 24, Fish: 4}, // t9 day2: +2 food, +3 fish
		{Food: 24, Fish: 4}, // t10 day2: no change
		{Food: 24, Fish: 4}, // t11 day2: no change
	}
	got := flows(snaps, 4)
	want := []dayFlow{
		{fd: 5, fo: 2, fi: 2}, // day0: food +5 -2, fish +2
		{fo: 1, fio: 1},       // day1: food -1, fish -1
		{fd: 2, fi: 3},        // day2: food +2, fish +3
	}
	if len(got) != len(want) {
		t.Fatalf("got %d day rows, want %d", len(got), len(want))
	}
	for d := range want {
		if got[d] != want[d] {
			t.Errorf("day %d: got %+v, want %+v", d, got[d], want[d])
		}
	}
}

func TestFlowsEmptyIsNoRows(t *testing.T) {
	if got := flows(nil, sim.DayTicks); len(got) != 0 {
		t.Fatalf("nil snapshots gave %d rows, want 0", len(got))
	}
}
