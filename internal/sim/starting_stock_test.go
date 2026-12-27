package sim

import "testing"

// The rule starting_stock fills the store of a village that has not begun, also
// when it comes from a rules file or the panel, and the replay knows.
func TestStartingStockFromTheRules(t *testing.T) {
	set := func(w *World, n int) error { return w.SetRule("starting_stock", n) }
	admin := func(w *World, n int) error { return w.AdminSetRule("starting_stock", n) }
	for _, c := range []struct {
		what  string
		rules func(w *World) error
		food  int
	}{
		{"no rule", func(w *World) error { return nil }, 20},
		{"a rules file", func(w *World) error { return set(w, 77) }, 77},
		{"a rules file with less", func(w *World) error { return set(w, 0) }, 0},
		{"the panel", func(w *World) error { return admin(w, 300) }, 300},
		{"twice", func(w *World) error { set(w, 77); return admin(w, 50) }, 50},
		{"a reset", func(w *World) error { set(w, 77); w.AdminResetRules(); return nil }, 20},
		{"a value that is refused", func(w *World) error {
			if set(w, 5000) == nil {
				t.Error("5000 is not refused")
			}
			return nil
		}, 20},
	} {
		w := NewWorld(1)
		if err := c.rules(w); err != nil {
			t.Fatal(err)
		}
		if w.village.Food != c.food || w.village.Wood != StorehouseWood {
			t.Errorf("%s: the store begins with %+v, want %d food", c.what, w.village, c.food)
		}
		w.SetBrain(always("forager"))
		ticks(w, 50)
		if r := ReplaySave(w.Snapshot()); !r.OK {
			t.Errorf("%s: no exact replay: tick %d %v", c.what, r.DifferTick, r.Err)
		}
		food := w.village.Food
		if set(w, 500); w.village.Food != food {
			t.Errorf("%s: a village that has begun gets %d food from the rule", c.what, w.village.Food-food)
		}
	}
	// A save from before the store followed the rule began with 20 all the same.
	w := NewWorld(1)
	w.Rules().Set("starting_stock", 77)
	w.godLog = []SaveGod{{Action: "set_rule", Rule: "starting_stock", Value: 77}}
	w.SetBrain(always("forager"))
	ticks(w, 50)
	if r := ReplaySave(w.Snapshot()); !r.OK {
		t.Errorf("an old save does not replay: tick %d %v", r.DifferTick, r.Err)
	}
}
