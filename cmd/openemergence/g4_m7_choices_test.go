package main

// Goal-4 M7 (GOAL outcome 5, PLAN "Choices and cost visible"): two pins.
// TestVillageAskBudget is the literal-named unit gate (PLAN Contracts): on
// the outcome-1 run (seed 1, 4320 ticks, stock 20) the villagers ask at most
// 10 times per villager per game day on average. TestG4M7SelPanelJobHomeFamily
// drives the real web/app.js through tools/oe-mapshot against
// checks/fixtures/g4-m7.json (checks/fixtures/g4-m5.json — a real seed-1
// /api/state capture — with the PLAN contract fields injected the way the
// yardstick injects them: test data per PLAN's fixtures ruling, not a golden
// of this build's output): the selected villager's panel (#sel) must show the
// job, the home (`sleeps outside` while home is null) and the family.

import (
	"strings"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

func TestVillageAskBudget(t *testing.T) {
	w := sim.NewWorldScaled(1, 20, 1)
	w.SetBrain(llm.NewStub(1))
	for i := 0; i < 4320; i++ {
		w.Tick()
	}
	stats := w.DayStats()
	if len(stats) == 0 {
		t.Fatal("no day stats after 4320 ticks")
	}
	ac := w.AskCounts()
	perDay := float64(ac["decision"]+ac["plan"]) / float64(len(stats))
	maxPop := 0
	for _, s := range stats {
		if s.Population > maxPop {
			maxPop = s.Population
		}
	}
	if maxPop == 0 {
		t.Fatal("no population in the day stats")
	}
	if perDay > float64(10*maxPop) {
		t.Fatalf("asks %.1f per villager per game day exceeds the 10 budget: %.1f > 10 x %d",
			perDay, perDay, maxPop)
	}
	t.Logf("ask budget: %.1f per game day <= 10 x %d", perDay, maxPop)
}

func TestG4M7SelPanelJobHomeFamily(t *testing.T) {
	texts := mapshotRunArgs(t, "g4-m7.json", "--click", "vrow-0")
	sel := texts["sel"]
	for _, want := range []string{"fisher", "sleeps outside", "Ana"} {
		if !strings.Contains(sel, want) {
			t.Errorf("selected panel must show %q: got %q", want, sel)
		}
	}
}
