package sim

import (
	"regexp"
	"testing"
)

// TestVillagerNamesReal pins the fix item: every one of the stock world's 20
// villagers carries a real name — no `V<number>` placeholder on any surface a
// person reads (the list, the map labels and the feed all print
// Villager.Name). GOAL "How a person uses it": names come from the fixed list
// (GOAL.md L31: "names and traits come from a fixed list generated from the
// seed"), so the list itself must cover the stock 20.
func TestVillagerNamesReal(t *testing.T) {
	w := NewWorld(1)
	if len(w.villagers) != 20 {
		t.Fatalf("stock world has %d villagers, want 20", len(w.villagers))
	}
	placeholder := regexp.MustCompile(`^V[0-9]+$`)
	seen := map[string]bool{}
	for i, v := range w.villagers {
		if placeholder.MatchString(v.Name) {
			t.Errorf("villager %d carries placeholder name %q", i, v.Name)
		}
		if seen[v.Name] {
			t.Errorf("duplicate villager name %q", v.Name)
		}
		seen[v.Name] = true
	}
	// the load knob stays unique beyond the list (V<number> fallback remains
	// for --villagers N past the fixed list; the stock 20 never touch it)
	got := namesFor(25)
	seen = map[string]bool{}
	for i, n := range got {
		if seen[n] {
			t.Errorf("namesFor(25) repeats %q at %d", n, i)
		}
		seen[n] = true
	}
}
