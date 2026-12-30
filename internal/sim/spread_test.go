package sim

import "testing"

// The shift comes from the seed and the name alone: stable across
// worlds with the same seed, bounded by spread_max, most near the
// middle, and zero with the rule off.
func TestSpreadShiftDerivation(t *testing.T) {
	a, b := NewWorld(1), NewWorld(1)
	for i := range a.villagers {
		sa, sb := a.ShiftOf(i), b.ShiftOf(i)
		if sa != sb {
			t.Fatalf("villager %d shift %d in one world, %d in another", i, sa, sb)
		}
		if sa < -9 || sa > 9 {
			t.Fatalf("villager %d shift %d outside ±spread_max", i, sa)
		}
	}
	near := 0
	for i := range a.villagers {
		if abs(a.ShiftOf(i)) <= 4 {
			near++
		}
	}
	if near*2 < len(a.villagers) {
		t.Fatalf("only %d of %d shifts near the middle", near, len(a.villagers))
	}
	if err := a.SetRule("spread_day", 0); err != nil {
		t.Fatal(err)
	}
	for i := range a.villagers {
		if a.ShiftOf(i) != 0 || a.DayTrait(i) != "" {
			t.Fatalf("spread off: villager %d has shift %d, trait %q", i, a.ShiftOf(i), a.DayTrait(i))
		}
	}
}

// A child follows the first parent it lives with.
func TestSpreadChildFollowsParent(t *testing.T) {
	w := NewWorld(1)
	parent := &w.villagers[0]
	kid := Villager{Name: "Kidling", IsChild: true}
	kid.shift.Parents = [2]int{1, 0}
	w.villagers = append(w.villagers, kid)
	if got, want := w.ShiftOf(len(w.villagers)-1), w.spreadRaw(parent.Name); got != want {
		t.Fatalf("child shift %d, want its parent's %d", got, want)
	}
}

// Far-out people get a word in the panel; the middle gets none.
func TestSpreadTraits(t *testing.T) {
	w := NewWorld(1)
	seen := map[string]bool{}
	for i := range w.villagers {
		seen[w.DayTrait(i)] = true
	}
	if !seen["an early bird"] || !seen["a late riser"] {
		t.Fatalf("no early bird or late riser among %d founders: %v", len(w.villagers), seen)
	}
}
