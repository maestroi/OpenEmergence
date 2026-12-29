package main

// T3b (PLAN, GOAL's T3 outcome semantics): a world saved before the
// jobs-system default change still loads and goes on under the rules it was
// saved with. A pre-change save carries no rules document for the rules it
// ran with — the old build recorded only the rules it had changed, and the
// pre-change defaults (shifts 0, storehouse_cap 100, catch_fish 1) were its
// defaults — so the save/load plumbing in internal/sim/save.go keeps those
// rules and the world continues under them.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"openemergence/internal/sim"
)

func TestG6T3OldSaveGoesOnUnderItsSavedRules(t *testing.T) {
	// The pre-change world, pinned to the pre-T3a registry defaults.
	w := sim.NewWorld(7)
	for _, r := range []struct {
		name string
		val  int
	}{{"shifts", 0}, {"storehouse_cap", 100}, {"catch_fish", 1}, {"layout", 0}, {"evolve", 0}, {"tidy", 0}, {"writing", 0}, {"land", 0}, {"sizes", 0}, {"care", 0}, {"real_names", 0}, {"go_home", 0}, {"life_days", 120}, {"child_days", 12}} {
		if err := w.SetRule(r.name, r.val); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 300; i++ {
		w.Tick()
	}
	savedHash := w.StateHash()

	// The pre-change save document: the old build wrote a rule only when it
	// differed from its own defaults, and this world's rules were its
	// defaults — so the document carries no rules at all. Strip the document
	// to that shape (no rules, no rules-format marker).
	raw, err := json.Marshal(w.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	delete(doc, "rules")
	delete(doc, "rulesFormat")
	stripped, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "old-save.json")
	if err := os.WriteFile(p, stripped, 0o644); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	var sd sim.SaveDoc
	if err := json.Unmarshal(b, &sd); err != nil {
		t.Fatal(err)
	}
	lw, err := sim.LoadSave(sd)
	if err != nil {
		t.Fatalf("load the pre-change save: %v", err)
	}
	if lw.StateHash() != savedHash {
		t.Errorf("loaded world's state hash %016x, want the saved world's %016x", lw.StateHash(), savedHash)
	}

	// The world loads and goes on under the rules it was saved with: the
	// pre-change defaults are the world's rules, not the post-change ones.
	for name, want := range map[string]int{"shifts": 0, "storehouse_cap": 100, "catch_fish": 1} {
		if got, ok := lw.Rules().Get(name); !ok || got != want {
			t.Errorf("loaded old save rule %s = %d (known %v), want %d — a pre-change world must go on under the rules it was saved with", name, got, ok, want)
		}
	}

	// …and it goes on under them: ticking the loaded world follows the same
	// trajectory the saved world kept under those rules.
	for i := 0; i < 144; i++ {
		lw.Tick()
		w.Tick()
	}
	if lw.StateHash() != w.StateHash() {
		t.Errorf("loaded old save diverges after 144 ticks: %016x vs the saved world's %016x", lw.StateHash(), w.StateHash())
	}
}
