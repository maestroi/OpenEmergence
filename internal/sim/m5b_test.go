package sim

// M5b (GOAL.md L10/L32 + the PLAN save contract): the save document holds
// seed, tick, rng, tiles, bushes, field, villagers, decisions[{tick,
// villager, ...}] and god[{tick, action}] — every decision and every god
// action with its tick — and LoadSave restores the world exactly, so a
// loaded world continues where it stopped. GOAL.md is the reference data.

import "testing"

// m5bBrain is a scripted brain: it answers the queued decisions in order and
// idle afterwards, so the test world produces a known decision log.
type m5bBrain struct {
	acts []Decision
	i    int
}

func (b *m5bBrain) Decide(v VillagerView) (Decision, error) {
	d := Decision{Action: "idle", Reason: "tired"}
	if b.i < len(b.acts) {
		d = b.acts[b.i]
	}
	b.i++
	return d, nil
}

// TestSaveRoundTripRestoresWorld: Snapshot → LoadSave reproduces the world
// bit-for-bit (state hash, needs, positions, bushes, field) and the loaded
// world continues one tick further.
func TestSaveRoundTripRestoresWorld(t *testing.T) {
	w := NewWorld(5)
	w.SetBrain(&m5bBrain{acts: []Decision{{Action: "sleep", Reason: "night"}}})
	for i := 0; i < 30; i++ {
		w.Tick()
	}
	w.Rain() // a god action with its tick (GOAL.md L9/L32)
	doc := w.Snapshot()
	w2, err := LoadSave(doc)
	if err != nil {
		t.Fatalf("LoadSave: %v", err)
	}
	if w2.Seed() != 5 || w2.CurrentTick() != w.CurrentTick() {
		t.Fatalf("loaded world seed/tick: %d/%d, want 5/%d", w2.Seed(), w2.CurrentTick(), w.CurrentTick())
	}
	if w2.StateHash() != w.StateHash() {
		t.Fatalf("loaded StateHash %016x != saved %016x", w2.StateHash(), w.StateHash())
	}
	vs, vs2 := w.Villagers(), w2.Villagers()
	if len(vs) != len(vs2) {
		t.Fatalf("villagers: %d vs %d", len(vs), len(vs2))
	}
	for i := range vs {
		if vs[i].X != vs2[i].X || vs[i].Y != vs2[i].Y || vs[i].Hunger != vs2[i].Hunger ||
			vs[i].Energy != vs2[i].Energy || vs[i].Health != vs2[i].Health || vs[i].Carry != vs2[i].Carry ||
			vs[i].Dead != vs2[i].Dead || vs[i].Sleeping != vs2[i].Sleeping || vs[i].Action != vs2[i].Action {
			t.Fatalf("villager %d differs after load: %+v vs %+v", i, vs[i], vs2[i])
		}
	}
	bs, bs2 := w.Bushes(), w2.Bushes()
	if len(bs) != len(bs2) {
		t.Fatalf("bushes: %d vs %d", len(bs), len(bs2))
	}
	for i := range bs {
		if bs[i] != bs2[i] {
			t.Fatalf("bush %d differs after load: %+v vs %+v", i, bs[i], bs2[i])
		}
	}
	fs, fs2 := w.Field(), w2.Field()
	if len(fs) != len(fs2) {
		t.Fatalf("field: %d vs %d", len(fs), len(fs2))
	}
	for i := range fs {
		if fs[i] != fs2[i] {
			t.Fatalf("field tile %d differs after load: %+v vs %+v", i, fs[i], fs2[i])
		}
	}
	if w2.IsRaining() != w.IsRaining() {
		t.Fatal("the rain state must survive the save")
	}
	w2.Tick() // continues where it stopped
	if w2.CurrentTick() != w.CurrentTick()+1 {
		t.Fatalf("loaded world must continue: tick %d, want %d", w2.CurrentTick(), w.CurrentTick()+1)
	}
}

// TestSaveDecisionsCarryTickAndVillager: every recorded decision carries
// its tick, the villager and the action (GOAL.md L32: a save holds every
// decision with its tick, so a replay never needs the model).
func TestSaveDecisionsCarryTickAndVillager(t *testing.T) {
	w := NewWorld(5)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	w.SetBrain(&m5bBrain{acts: []Decision{
		{Action: "sleep", Reason: "night"},
		{Action: "eat", Reason: "hungry"},
	}})
	for i := 0; i < 20; i++ {
		w.Tick()
	}
	ds := w.Decisions()
	if len(ds) == 0 {
		t.Fatal("no decisions recorded")
	}
	for _, d := range ds {
		if d.Tick < 1 || d.Villager == "" || d.Action == "" {
			t.Fatalf("decision must carry tick, villager and action: %+v", d)
		}
	}
}

// TestSaveGodRecordedWithTick: the Rain god action is recorded with its
// tick (GOAL.md L32: every god action with its tick).
func TestSaveGodRecordedWithTick(t *testing.T) {
	w := NewWorld(5)
	for i := 0; i < 10; i++ {
		w.Tick()
	}
	w.Rain()
	g := w.GodActions()
	if len(g) != 1 || g[0].Tick != 10 || g[0].Action != "rain" {
		t.Fatalf("god actions: %+v, want [{10 rain}]", g)
	}
}

// TestSaveRejectsBadDoc: a save that cannot describe a world is rejected,
// not half-loaded.
func TestSaveRejectsBadDoc(t *testing.T) {
	if _, err := LoadSave(SaveDoc{Seed: 1, Tick: 5, Tiles: make([]int, 10)}); err == nil {
		t.Fatal("a save with 10 tiles must be rejected (the map is 64x64)")
	}
	if _, err := LoadSave(SaveDoc{Seed: 1, Tick: 5, Tiles: make([]int, MapSize*MapSize)}); err == nil {
		t.Fatal("a save with no villagers must be rejected")
	}
}
