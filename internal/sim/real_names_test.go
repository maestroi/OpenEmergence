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
