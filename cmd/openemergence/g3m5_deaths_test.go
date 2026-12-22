package main

// M5 (GOAL outcome 6): deaths show in the event feed as "Ana died:
// starved" and stay listed in the panel — /api/state carries deaths[].
// A world with no brain never eats or gathers beyond its starting carry,
// so the village starves: every death must land in deaths[] with its
// cause and in the feed. The check (checks/G3M5.sh) reads the same key
// over HTTP against a live serve.

import (
	"encoding/json"
	"strings"
	"testing"

	"openemergence/internal/sim"
)

func TestDeathsListedInStateAndFeed(t *testing.T) {
	w := sim.NewWorldScaled(1, 10, 1) // the every-villager-starves golden rides the 10-villager world (stock is 20 per GOAL-4)
	firstDeathFeed := []string{}
	seenDeath := false
	for n := 0; n < 440; n++ { // 3 game days: the starving village dies long before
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
		t.Fatal("no villager died in 440 brainless ticks — the test premise (starvation) is gone")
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
	if len(deaths) != 10 {
		t.Fatalf("deaths listed: got %d, want 10 (every villager starved)", len(deaths))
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
