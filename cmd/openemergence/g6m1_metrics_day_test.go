package main

// G6M1 leg 2 (ACCEPTANCE M1 / GOAL outcome 1): every sweep row equals a
// single `run` with that seed and those rules — so the run's own metrics
// report must end with the world the run ends with. A run of exactly 30 game
// days (4320 ticks) closes day 29 and then runs day 30's midnight turn
// (engine.go endTick: the day's row freezes first, the turn second), so the
// report's last row must be that day — its births ride the world's total
// (w.Births()) and its population is the world's final Survivors(). Before
// this test existed, `run --seed 1 --ticks 4320` printed `survivors: 47`
// while its metrics' last day row said 45 (the 2 midnight births fell into
// no row) and G6M1 leg 2 failed "sweep alive=47, a single run ends 45".

import (
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

func TestG6M1MetricsLastDayRowIsTheFinalState(t *testing.T) {
	w := sim.NewWorld(1)
	w.SetBrain(llm.NewStub(1))
	for i := 0; i < 4320; i++ {
		w.Tick()
	}
	stats := w.DayStats()
	if len(stats) != 31 { // 30 completed days + day 30, whose midnight turn ran
		t.Fatalf("DayStats has %d rows after 4320 ticks, want 31 (30 completed + the day under way)", len(stats))
	}
	last := stats[len(stats)-1]
	if last.Day != 30 {
		t.Errorf("last row is day %d, want 30 — the day whose midnight turn ran is missing", last.Day)
	}
	if last.Population != w.Survivors() {
		t.Errorf("last row population %d, the world ends with %d survivors — the report lags the run", last.Population, w.Survivors())
	}
	births := 0
	for _, d := range stats {
		births += d.Births
	}
	if births != w.Births() {
		t.Errorf("day rows sum %d births, the world records %d — the report lags the run", births, w.Births())
	}
}
