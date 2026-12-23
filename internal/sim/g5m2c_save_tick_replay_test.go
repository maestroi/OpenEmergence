package sim

// goal-5 M2c QA reopen: a user who changes the world, saves and replays gets
// a differing hash. An admin action recorded at the save's own current tick
// (no tick between the action and the snapshot) was never re-applied, because
// ReplaySave only fired god[t-1] inside the tick loop — actions at
// doc.Tick fell outside it. These tests pin the QA live cases: save right
// after set_rule + add_stock at tick 4, and save on a fresh tick-0 world.

import "testing"

// TestReplayAppliesGodActionsAtSaveTick replays saves whose god actions were
// recorded at the save's current tick and asserts the replay matches.
func TestReplayAppliesGodActionsAtSaveTick(t *testing.T) {
	// Case 1 (QA's second save): 4 ticks, then admin actions at tick 4, save
	// immediately — no tick between the actions and the snapshot.
	w := NewWorldScaled(3, 5, 1)
	for i := 0; i < 4; i++ {
		w.Tick()
	}
	if err := w.AdminSetRule("eat_relief", 50); err != nil {
		t.Fatal(err)
	}
	if err := w.AdminAddStock("food", 5); err != nil {
		t.Fatal(err)
	}
	if _, err := w.AdminAddVillager(); err != nil {
		t.Fatal(err)
	}
	doc := w.Snapshot()
	res := ReplaySave(doc)
	if res.Err != nil {
		t.Fatalf("replay error: %v", res.Err)
	}
	if !res.OK {
		t.Fatalf("replay of a save taken at the actions' tick differs at tick %d", res.DifferTick)
	}

	// Case 2 (QA's first save): a fresh world at tick 0, one admin action,
	// save immediately — the tick loop never runs at all.
	w2 := NewWorld(7)
	if err := w2.AdminAddStock("food", 3); err != nil {
		t.Fatal(err)
	}
	doc2 := w2.Snapshot()
	if doc2.Tick != 0 {
		t.Fatalf("test setup: save tick = %d, want 0", doc2.Tick)
	}
	res2 := ReplaySave(doc2)
	if res2.Err != nil {
		t.Fatalf("replay error: %v", res2.Err)
	}
	if !res2.OK {
		t.Fatalf("tick-0 save replay differs at tick %d", res2.DifferTick)
	}
}
