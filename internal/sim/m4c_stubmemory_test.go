package sim

// M4c (GOAL.md "Memory" + outcome 4): `--no-memory` turns memory off, and
// the stub's memory rule — it doesn't walk to (or gather from) a bush it
// found empty in the last 36 ticks. The view carries that rule to the
// brains: EmptyBushes lists the remembered-empty tiles inside the window
// and AdjacentEmptyBush reports an adjacent empty bush the stub may try.

import "testing"

// TestStubMemoryOffRecordsNothing: with memory off (the run --no-memory
// flag) nothing is remembered — not meals, not rain, not empty bushes —
// and the view carries no memories and no skip set (GOAL.md "Memory":
// "--no-memory turns memory off").
func TestStubMemoryOffRecordsNothing(t *testing.T) {
	w := NewWorld(1)
	w.SetMemory(false)
	w.SetBrain(&memScript{ds: []Decision{{Action: "eat", Reason: "hungry"}}})
	w.Tick()
	w.Rain()
	if ms := w.Memories(0); len(ms) != 0 {
		t.Fatalf("memory off must record nothing: %+v", ms)
	}
	v := w.view(0)
	if len(v.Memories) != 0 {
		t.Errorf("memory off must give the model no memories: %+v", v.Memories)
	}
	if len(v.EmptyBushes) != 0 {
		t.Errorf("memory off must give no empty-bush skip set: %+v", v.EmptyBushes)
	}
}

// TestStubMemoryEmptyBushSkipWindow: a bush found empty is remembered with
// its tile (M4a); the view lists it in EmptyBushes while the finding is at
// most EmptyBushSkipTicks (36) ticks old and hides it afterwards — the
// window GOAL.md gives the stub ("in the last 36 ticks").
func TestStubMemoryEmptyBushSkipWindow(t *testing.T) {
	w := NewWorld(1)
	bi, x, y := loneBushTile(w)
	if bi < 0 {
		t.Fatal("no lone bush tile on the map")
	}
	w.bushes[bi].Berries = 0
	w.villagers[0].X, w.villagers[0].Y = x, y
	bush := w.bushes[bi]
	w.remember(0, Memory{Tick: 0, Kind: MemEmptyBush, Text: "the bush is empty", BushX: bush.X, BushY: bush.Y})

	// Age 0 and age 36 are inside "the last 36 ticks"; age 37 is outside.
	for _, tick := range []int{0, EmptyBushSkipTicks} {
		w.tick = tick
		v := w.view(0)
		found := false
		for _, p := range v.EmptyBushes {
			if p[0] == bush.X && p[1] == bush.Y {
				found = true
			}
		}
		if !found {
			t.Errorf("tick %d: the bush found empty at tick 0 must be in the skip set: %+v", tick, v.EmptyBushes)
		}
		if v.AdjacentEmptyBush {
			t.Errorf("tick %d: the remembered-empty adjacent bush must not be offered for a gather: %+v", tick, v)
		}
	}
	w.tick = EmptyBushSkipTicks + 1
	v := w.view(0)
	if len(v.EmptyBushes) != 0 {
		t.Errorf("tick %d: a finding older than %d ticks must leave the skip set: %+v", w.tick, EmptyBushSkipTicks, v.EmptyBushes)
	}
	if !v.AdjacentEmptyBush {
		t.Errorf("tick %d: with the finding stale the empty bush is offered again: %+v", w.tick, v)
	}
}

// TestStubMemoryOffLeadsEmptyBushesVisible: with memory off the same
// adjacent empty bush stays visible (AdjacentEmptyBush true), so the stub
// tries it and the engine refuses — the failure --no-memory runs compare
// (GOAL.md outcome 4).
func TestStubMemoryOffLeadsEmptyBushesVisible(t *testing.T) {
	w := NewWorld(1)
	bi, x, y := loneBushTile(w)
	if bi < 0 {
		t.Fatal("no lone bush tile on the map")
	}
	w.bushes[bi].Berries = 0
	w.villagers[0].X, w.villagers[0].Y = x, y
	w.SetMemory(false)
	if v := w.view(0); !v.AdjacentEmptyBush {
		t.Errorf("memory off: the adjacent empty bush must stay visible for the stub: %+v", v)
	}
}
