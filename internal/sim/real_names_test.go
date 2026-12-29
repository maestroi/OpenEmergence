package sim

import (
	"slices"
	"testing"
)

func TestRealNamesFiveHundredBirths(t *testing.T) {
	living := map[string]bool{}
	var order []string
	for n := 0; n < 500; n++ {
		name, ok := pickRealName(42, n, living)
		if !ok {
			t.Fatalf("birth %d: no name left", n)
		}
		if living[name] {
			t.Fatalf("birth %d: %s already living", n, name)
		}
		if !slices.Contains(realNames, name) {
			t.Fatalf("birth %d: %s not a real name", n, name)
		}
		living[name] = true
		order = append(order, name)
		if len(order) > 60 { // population cap: oldest leaves
			delete(living, order[0])
			order = order[1:]
		}
	}
	// Same seed, same names again.
	living2 := map[string]bool{}
	for n := 0; n < 20; n++ {
		name, _ := pickRealName(42, n, living2)
		living2[name] = true
	}
}

func TestRealNamesListHasNoDuplicatesAndIsDeterministic(t *testing.T) {
	seen := map[string]bool{}
	for _, n := range realNames {
		if seen[n] {
			t.Fatalf("duplicate name %q in realNames", n)
		}
		seen[n] = true
	}
	run := func() []string {
		living := map[string]bool{}
		var order []string
		for n := 0; n < 500; n++ {
			name, ok := pickRealName(42, n, living)
			if !ok {
				t.Fatalf("birth %d: no name left", n)
			}
			living[name] = true
			order = append(order, name)
			if len(order) > 60 {
				delete(living, order[0])
				order = order[1:]
			}
		}
		return order
	}
	// Re-run from scratch: same seed, same names again (compare, not just run).
	first, second := run(), run()
	if len(first) != len(second) {
		t.Fatalf("lengths differ: %d vs %d", len(first), len(second))
	}
	for i := range first {
		if first[i] != second[i] {
			t.Fatalf("birth %d: %s vs %s", i, first[i], second[i])
		}
	}
}

// A name still on a grave must not be handed to a new child, and a dead
// villager's Focus must name its own death, not an earlier death of a
// previous holder of the same name.
func TestRealNamesNotReusedWhileGraveStandsAndFocusOwnDeath(t *testing.T) {
	w := NewWorld(1)
	w.villagers[0].Name = "Axel"
	w.villagers[0].Dead = true
	w.villagers[0].bornTick = 1000
	w.deaths = []Death{
		{Name: "Axel", Tick: 100, Cause: "old age"},
		{Name: "Axel", Tick: 2000, Cause: "old age"},
	}
	if got := w.Focus(0).Full; got != "gone: died on day 13" {
		t.Fatalf("Focus = %q, want the death at tick 2000 (day 13)", got)
	}
	for n := 0; n < 200; n++ {
		w.births = n
		if name := w.childName(); name == "Axel" {
			t.Fatalf("birth %d: reused Axel while its grave stands", n)
		} else if !slices.Contains(realNames, name) {
			t.Fatalf("birth %d: %s is not a real name", n, name)
		}
	}
}

func TestRealNamesRuleDefaults(t *testing.T) {
	if got := NewWorld(1).Rule("real_names"); got != 1 {
		t.Fatalf("new world real_names=%d, want 1", got)
	}
	doc := NewWorld(1).Snapshot()
	doc.Rules = slices.DeleteFunc(doc.Rules, func(r SaveRule) bool { return r.Name == "real_names" })
	w, err := LoadSave(doc)
	if err != nil {
		t.Fatal(err)
	}
	if got := w.Rule("real_names"); got != 0 {
		t.Fatalf("old save real_names=%d, want 0", got)
	}
}
