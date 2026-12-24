package sim

import (
	"encoding/json"
	"os"
	"testing"
)

// TestG6T3DefaultWorldLivesByThriving pins T3a (PLAN, GOAL's T3 outcome
// semantics): a new world started without a rules file lives by the values
// in rules/thriving.json — the reference file this test reads. The five
// documented values are shifts 1, storehouse_cap 300, eat_relief 50,
// harvest_food 3, catch_fish 2; the defaults in rules.go/sim.go are the
// file's values, so a rules-less world and a world explicitly given the
// file's rules follow the same trajectory.
func TestG6T3DefaultWorldLivesByThriving(t *testing.T) {
	raw, err := os.ReadFile("../../rules/thriving.json")
	if err != nil {
		t.Fatalf("read rules/thriving.json: %v", err)
	}
	var doc struct {
		Rules []struct {
			Name  string `json:"name"`
			Value int    `json:"value"`
		} `json:"rules"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse rules/thriving.json: %v", err)
	}
	want := map[string]int{}
	for _, r := range doc.Rules {
		want[r.Name] = r.Value
	}
	for _, name := range []string{"shifts", "storehouse_cap", "eat_relief", "harvest_food", "catch_fish"} {
		if _, ok := want[name]; !ok {
			t.Errorf("rules/thriving.json does not pin %s", name)
		}
	}

	// The default world declares the file's values.
	w := NewWorld(1)
	for name, v := range want {
		if got, ok := w.Rules().Get(name); !ok || got != v {
			t.Errorf("default world rule %s = %d (known %v), want %d from rules/thriving.json", name, got, ok, v)
		}
	}

	// …and lives by them: no rules set, versus the same rules applied
	// explicitly — identical trajectories.
	a, b := NewWorld(7), NewWorld(7)
	for name, v := range want {
		if err := b.SetRule(name, v); err != nil {
			t.Fatalf("set %s: %v", name, err)
		}
	}
	for i := 0; i < 144; i++ {
		a.Tick()
		b.Tick()
	}
	if a.StateHash() != b.StateHash() {
		t.Errorf("rules-less world diverges from the thriving world after 144 ticks: %016x vs %016x", a.StateHash(), b.StateHash())
	}
}
