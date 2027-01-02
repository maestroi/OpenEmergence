package sim_test

// The state hash covers the tools in store and in hand and the `Dug` of the
// buildings. A town saved halfway through digging, toolmaking and working with a
// tool goes on exactly like one that was never saved, from 5 different ticks,
// and it replays.

import (
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// townWorld is the stock world of `seed` with the pit wanted from the first rock shortage, driven by the stub.
func townWorld(t *testing.T, seed int64) *sim.World {
	t.Helper()
	w := sim.NewWorld(seed)
	w.SetRule("day_talk", 0)                            // the save points are those of these seeds before day talk
	w.SetRule("own_plans", 0)                           // and before plans of their own
	if err := w.SetRule("people_max", 60); err != nil { // and not about growth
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
	// --- the stock town world reaches every mid-state and is saved there ---
	w := townWorld(t, 1)
	// 200 days: families' own houses put seed 1's road to the
	// town stage a few days past the old 160.
	const budget = 200 * sim.DayTicks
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
}
