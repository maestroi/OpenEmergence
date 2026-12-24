package sim

// T1 (TICKETS "load-test knobs"): --villagers N and --resource-scale F on
// run and serve. The scale multiplies every resource source — bush count,
// bush regrowth and field tiles — so a load test measures the model, not a
// shortage. Defaults (20 villagers, scale 1) must leave the stock world and
// its state hash exactly as goal 2 recorded them.

import "testing"

// TestLoadKnobs pins the knobs at the sim layer: population, the three
// resource sources, default-unchanged determinism and save/replay carry.
func TestLoadKnobs(t *testing.T) {
	// Defaults: the stock world is untouched.
	d := NewWorld(1)
	if len(d.Villagers()) != 20 {
		t.Fatalf("default villagers = %d, want 20 (GOAL-4 stock)", len(d.Villagers()))
	}
	if len(d.Bushes()) != 20 {
		t.Fatalf("default bushes = %d, want 20", len(d.Bushes()))
	}
	if len(d.Field()) != 16 {
		t.Fatalf("default field tiles = %d, want 16", len(d.Field()))
	}
	if got := d.BushRegrowEvery(); got != 24 { // M3-pre rebalance: berry_regrow_ticks 24
		t.Fatalf("default regrow every = %d, want 24", got)
	}
	// Refactor guard: the default path must hash exactly as before.
	if s := NewWorldScaled(1, 20, 1); s.StateHash() != d.StateHash() {
		t.Fatalf("NewWorldScaled(1,20,1) hash %016x != NewWorld(1) %016x", s.StateHash(), d.StateHash())
	}

	// Scale 2 with 25 villagers: every resource source multiplies. The bush
	// count scales with F² (measured: contention, not total supply, binds
	// under load — 40 bushes still starve 1–2 of 25 on seed 1, 80 feed all).
	w := NewWorldScaled(1, 25, 2)
	if len(w.Villagers()) != 25 {
		t.Fatalf("villagers = %d, want 25", len(w.Villagers()))
	}
	seen := map[string]bool{}
	for _, v := range w.Villagers() {
		if seen[v.Name] {
			t.Fatalf("duplicate villager name %q", v.Name)
		}
		seen[v.Name] = true
	}
	if n := len(w.Bushes()); n != 80 {
		t.Fatalf("scaled bushes = %d, want 80 (20 x 2^2)", n)
	}
	if b := w.Bushes()[0].Berries; b != 10 {
		t.Fatalf("scaled bush berries = %d, want 10 (5 x 2)", b)
	}
	if n := len(w.Field()); n < 32 {
		t.Fatalf("scaled field tiles = %d, want at least 32 (16 x 2)", n)
	}
	if got := w.BushRegrowEvery(); got != 12 {
		t.Fatalf("scaled regrow every = %d, want 12 (24 / 2)", got)
	}
	// Same seed and knobs give the same world.
	if NewWorldScaled(1, 25, 2).StateHash() != w.StateHash() {
		t.Fatal("same seed+knobs must hash the same")
	}
	// Knobs travel through the save document (replay parity for scaled runs).
	doc := w.Snapshot()
	if doc.VillagerCount != 25 || doc.ResourceScale != 2 {
		t.Fatalf("save doc knobs = (%d, %v), want (25, 2)", doc.VillagerCount, doc.ResourceScale)
	}
	l, err := LoadSave(doc)
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Field()) != len(w.Field()) || len(l.Bushes()) != len(w.Bushes()) {
		t.Fatal("loaded world lost scaled resources")
	}
	if got := l.BushRegrowEvery(); got != 12 {
		t.Fatalf("loaded regrow every = %d, want 12", got)
	}
	if l.StateHash() != w.StateHash() {
		t.Fatal("loaded world must hash the same as the saved one")
	}
}
