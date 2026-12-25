package main

// M5 (GOAL outcome 6): deaths show in the event feed as "Ana died:
// starved" and stay listed in the panel — /api/state carries deaths[].
// A brainless world mostly starves: every death must land in deaths[] with
// its cause and in the feed. The check (checks/G3M5.sh) reads the same key
// over HTTP against a live serve.
//
// Re-recorded 2026-12-24 (goal-6 M3a): the old exact "all 10 die" count was
// recorded from the pre-errand output, where a brainless villager never left
// its spawn tile. GOAL L29 ("Every villager without a model follows this
// order") puts the survival errand in the routine layer — the model-less
// layer — so brainless villagers now reach food. Re-recorded again 2026-12-24
// (M3-pre): the rebalanced defaults (eat_relief 50, regrow 24, harvest 3,
// starting stock 30) plus the widened errand coverage and the walkers'
// re-decide keep the brainless village almost alive — measured: 1 death in
// 4320 ticks (was 8 of 10 in 440 at M3a). The legs that matter (a death
// happened, the feed line, deaths[] listing, the starved cause) are
// unchanged; the window spans the month and the count is a floor of 1.

import (
	"encoding/json"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

func TestDeathsListedInStateAndFeed(t *testing.T) {
	w := sim.NewWorldScaled(1, 10, 1) // the every-villager-starves golden rides the 10-villager world (stock is 20 per GOAL-4)
	w.Rules().Set("shifts", 0)        // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	firstDeathFeed := []string{}
	seenDeath := false
	for n := 0; n < 4320; n++ { // 30 game days: the rebalanced village dies rarely (M3-pre measured 1)
		w.Tick()
		if !seenDeath {
			for _, v := range w.Villagers() {
				if v.Health <= 0 {
					seenDeath = true
					// the death line must be in the feed while it is fresh
					firstDeathFeed = stateOf(w, nil).Feed
					break
				}
			}
		}
	}
	if !seenDeath {
		t.Fatal("no villager died in 4320 brainless ticks — the test premise (a death to list) is gone")
	}
	sawFeed := false
	for _, line := range firstDeathFeed {
		if strings.Contains(line, "died: starved") {
			sawFeed = true
		}
	}
	if !sawFeed {
		t.Fatalf("the feed lacks a \"died: starved\" line at the first death (GOAL outcome 6); last lines: %v", firstDeathFeed[len(firstDeathFeed)-3:])
	}
	st := stateOf(w, nil)
	b, err := json.Marshal(st)
	if err != nil {
		t.Fatalf("marshal state: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("unmarshal state: %v", err)
	}
	deaths, ok := m["deaths"].([]any)
	if !ok {
		t.Fatal("/api/state lacks the deaths[] list")
	}
	if len(deaths) < 1 {
		t.Fatalf("deaths listed: got %d, want the village's dead listed (GOAL outcome 6)", len(deaths))
	}
	found := false
	for _, d := range deaths {
		dd, ok := d.(map[string]any)
		if !ok {
			continue
		}
		if cause, _ := dd["cause"].(string); cause == "starved" {
			found = true
		}
	}
	if !found {
		t.Fatalf("no death carries the cause \"starved\": %v", deaths[0])
	}
}
