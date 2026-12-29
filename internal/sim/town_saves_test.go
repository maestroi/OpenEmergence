package sim_test

// town_saves_test.go — goal-7 M5 (GOAL "Conventions" and outcome 7, PLAN M5):
// new worlds have the town rule, old worlds don't. A new world runs with
// `town` 1; a save made without the rule (a document from before the rule,
// with or without rules/thriving.json on top, or a pre-change document)
// loads with `town` 0 and goes on with the hash it had; the state hash
// covers the tools in store and in hand and the `Dug` of the buildings only
// while the rule is on, so a town-0 world keeps the hash from before this
// goal. A town saved halfway through digging, toolmaking and working with a
// tool goes on exactly like one that was never saved, from 5 different ticks,
// and it replays.

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// townWorld is the stock world of `seed` with the town on (the M5 default)
// and the pit wanted from the first rock shortage, driven by the stub.
func townWorld(t *testing.T, seed int64) *sim.World {
	t.Helper()
	w := sim.NewWorld(seed)
	if err := w.SetRule("town", 1); err != nil {
		t.Fatal(err)
	}
	if err := w.SetRule("pit_at", 1000); err != nil {
		t.Fatal(err)
	}
	w.SetBrain(llm.NewStub(seed))
	return w
}

// anyDug reports whether any building of the document banks quarry ticks.
func anyDug(doc sim.SaveDoc, kind string) bool {
	for _, b := range doc.Buildings {
		if b.Dug > 0 && (kind == "" || b.Kind == kind) {
			return true
		}
	}
	return false
}

func TestTownSaves(t *testing.T) {
	// --- a new world has the rule (PLAN M5: the default becomes 1) ---
	if got := sim.NewWorld(1).Rule("town"); got != 1 {
		t.Fatalf("a new world runs with town %d, want 1", got)
	}

	// --- the stock town world reaches every mid-state and is saved there ---
	w := townWorld(t, 1)
	w.SetRule("care", 0)       // with long lives a village is a town later
	w.SetRule("real_names", 0) // and old seed names
	w.SetRule("go_home", 0)    // and from before go_home
	w.SetRule("life_days", 120)
	w.SetRule("child_days", 12)
	const budget = 9500
	var hs []uint64 // the world's StateHash after every tick — the never-saved reference
	var ticks [5]int
	var docs [5]sim.SaveDoc
	var found [5]bool
	for tick := 1; tick <= budget; tick++ {
		w.Tick()
		hs = append(hs, w.StateHash())
		doc := w.Snapshot()
		if !found[0] && anyDug(doc, "quarry_pit") { // halfway through digging
			found[0], ticks[0], docs[0] = true, tick, doc
		} else if found[0] && !found[1] && tick > ticks[0]+50 && anyDug(doc, "quarry_pit") {
			found[1], ticks[1], docs[1] = true, tick, doc
		}
		if !found[2] && anyDug(doc, "workshop") { // halfway through toolmaking
			found[2], ticks[2], docs[2] = true, tick, doc
		}
		if !found[3] && doc.Village.Tools > 0 { // a tool in store
			found[3], ticks[3], docs[3] = true, tick, doc
		}
		if !found[4] {
			for _, sv := range doc.Villagers { // halfway through working with a tool
				if sv.Tool > 0 {
					found[4], ticks[4], docs[4] = true, tick, doc
					break
				}
			}
		}
		if found[0] && found[1] && found[2] && found[3] && found[4] {
			break
		}
	}
	for k := range found {
		if !found[k] {
			t.Fatalf("the stock town world never reached save point %d within %d ticks", k, budget)
		}
	}

	// --- a town saved halfway goes on exactly like one never saved, and replays ---
	for k := 0; k < 5; k++ {
		half, err := sim.LoadSave(docs[k])
		if err != nil {
			t.Fatalf("save point %d (tick %d): LoadSave: %v", k, ticks[k], err)
		}
		half.SetBrain(llm.NewStub(1))
		for tick := ticks[k] + 1; tick <= len(hs); tick++ {
			half.Tick()
			if half.StateHash() != hs[tick-1] {
				t.Fatalf("save point %d (tick %d): the loaded world differs at tick %d", k, ticks[k], tick)
			}
		}
		if r := sim.ReplaySave(docs[k]); !r.OK {
			t.Fatalf("save point %d (tick %d) does not replay: tick %d %v", k, ticks[k], r.DifferTick, r.Err)
		}
	}

	// --- the hash covers the tools in store, in hand and Dug with the buildings
	// while the rule is on: a save whose town state is erased hashes differently ---
	load := func(doc sim.SaveDoc) uint64 {
		t.Helper()
		w2, err := sim.LoadSave(doc)
		if err != nil {
			t.Fatal(err)
		}
		return w2.StateHash()
	}
	base := load(docs[4])
	d1 := docs[3] // the first tick with a tool in store
	d1.Buildings = append([]sim.SaveBuilding(nil), docs[3].Buildings...)
	d1.Villagers = append([]sim.SaveVillager(nil), docs[3].Villagers...)
	d1.Village.Tools = 0
	if load(d1) == load(docs[3]) {
		t.Error("the tools in store do not ride the state hash")
	}
	d2 := docs[4]
	d2.Buildings = append([]sim.SaveBuilding(nil), docs[4].Buildings...)
	d2.Villagers = append([]sim.SaveVillager(nil), docs[4].Villagers...)
	for i := range d2.Villagers {
		if d2.Villagers[i].Tool > 0 {
			d2.Villagers[i].Tool = 0
			break
		}
	}
	if load(d2) == base {
		t.Error("the tool in hand does not ride the state hash")
	}
	d3 := docs[0]
	d3.Buildings = append([]sim.SaveBuilding(nil), docs[0].Buildings...)
	for i := range d3.Buildings {
		if d3.Buildings[i].Dug > 0 {
			d3.Buildings[i].Dug = 0
		}
	}
	if load(d3) == load(docs[0]) {
		t.Error("the Dug of the buildings does not ride the state hash")
	}

	// --- a save made without the rule loads with 0 and goes on with the hash
	// it had, also with rules/thriving.json on top ---
	w0 := sim.NewWorld(7)
	if err := w0.SetRule("town", 0); err != nil {
		t.Fatal(err)
	}
	w0.SetBrain(llm.NewStub(7))
	for i := 0; i < 400; i++ {
		w0.Tick()
	}
	h0 := w0.StateHash()
	old := w0.Snapshot()
	old.Rules = slices.DeleteFunc(old.Rules, func(r sim.SaveRule) bool { return r.Name == "town" })
	w1, err := sim.LoadSave(old)
	if err != nil {
		t.Fatal(err)
	}
	if got := w1.Rule("town"); got != 0 {
		t.Fatalf("a save without the rule loads with town %d, want 0", got)
	}
	if h := w1.StateHash(); h != h0 {
		t.Fatalf("the old world loads with state %016x, it had %016x", h, h0)
	}
	w1.SetBrain(llm.NewStub(7))
	for i := 0; i < 100; i++ {
		w0.Tick()
		w1.Tick()
		if w0.StateHash() != w1.StateHash() {
			t.Fatalf("the old world differs a tick after load (tick %d)", w0.CurrentTick())
		}
	}
	// with rules/thriving.json: the file holds no town, so the world stays old
	raw, err := os.ReadFile("../../rules/thriving.json")
	if err != nil {
		t.Fatal(err)
	}
	var thr struct {
		Rules []sim.SaveRule `json:"rules"`
	}
	if err := json.Unmarshal(raw, &thr); err != nil {
		t.Fatal(err)
	}
	hNow := w0.StateHash()
	thrDoc := w0.Snapshot() // the full rule set, town 0 recorded like any save
	w2, err := sim.LoadSave(thrDoc)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range thr.Rules { // --rules rules/thriving.json on top, as cmd applies it
		if err := w2.Rules().Set(r.Name, r.Value); err != nil {
			t.Fatal(err)
		}
	}
	if got := w2.Rule("town"); got != 0 {
		t.Fatalf("the old world with rules/thriving.json loads with town %d, want 0", got)
	}
	if h := w2.StateHash(); h != hNow {
		t.Fatalf("with rules/thriving.json the old world loads with state %016x, it had %016x", h, hNow)
	}
	// and at town 0 the tools do not ride the hash: the same erasure is invisible
	gated := thrDoc
	gated.Villagers = append([]sim.SaveVillager(nil), thrDoc.Villagers...)
	gated.Villagers[0].Tool = 3
	w3, err := sim.LoadSave(gated)
	if err != nil {
		t.Fatal(err)
	}
	if h := w3.StateHash(); h != hNow {
		t.Fatalf("town 0: the state hash changed with a tool in hand (%016x, want %016x)", h, hNow)
	}

	// --- a pre-change document (no rule set at all) loads with town 0 too ---
	w4 := sim.NewWorld(8)
	for _, r := range []struct {
		name string
		val  int
	}{{"shifts", 0}, {"storehouse_cap", 100}, {"catch_fish", 1}, {"layout", 0}, {"evolve", 0}, {"years", 0}, {"town", 0}, {"tidy", 0}, {"writing", 0}, {"land", 0}, {"sizes", 0}, {"care", 0}, {"real_names", 0}, {"go_home", 0}, {"life_days", 120}, {"child_days", 12}} {
		if err := w4.SetRule(r.name, r.val); err != nil {
			t.Fatal(err)
		}
	}
	w4.SetBrain(llm.NewStub(8))
	for i := 0; i < 400; i++ {
		w4.Tick()
	}
	h4 := w4.StateHash()
	pre := w4.Snapshot()
	pre.RulesFormat = 0
	pre.Rules = nil
	w5, err := sim.LoadSave(pre)
	if err != nil {
		t.Fatal(err)
	}
	if got := w5.Rule("town"); got != 0 {
		t.Fatalf("a pre-change document loads with town %d, want 0", got)
	}
	if h := w5.StateHash(); h != h4 {
		t.Fatalf("the pre-change world loads with state %016x, it had %016x", h, h4)
	}
}
