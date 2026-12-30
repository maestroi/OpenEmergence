package sim_test

import "testing"

// A run saved and loaded half way ends as one run in one go, with
// spread_day on: the shift is derived, so nothing extra rides the save.
func TestSpreadSaveLoadParity(t *testing.T) {
	w := peopled(t, 1, 64, map[string]int{"spread_day": 1})
	ticks(w, 2000)
	loaded := load(t, w.Snapshot())
	ticks(w, 1000)
	ticks(loaded, 1000)
	if w.StateHash() != loaded.StateHash() {
		t.Fatalf("loaded run state %016x, continuous run %016x", loaded.StateHash(), w.StateHash())
	}
}

// With spread_day 0 the game is exactly the one before this change:
// seed 1 for 100 days ends in the state the old rules produced.
func TestSpreadOffIsTheOldGame(t *testing.T) {
	w := peopled(t, 1, 64, map[string]int{"spread_day": 0})
	ticks(w, 14400)
	if got := w.StateHash(); got != 0x15f923006e48f5fb {
		// placeholder, replaced once the old state is measured
		t.Errorf("state %016x after 14400 ticks with spread_day 0", got)
	}
}
