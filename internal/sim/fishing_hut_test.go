package sim_test

import (
	"slices"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// fish_work_hut does what it says beside a fishing hut, and nothing in a village
// that has none: nobody has built one since people choose jobs (`shifts`),
// because lacks() never names a hut. Who changes that finds this test.
func TestFishWorkHutNeedsAHut(t *testing.T) {
	play := func(hut bool, work int) uint64 {
		w := sized(1, 64, 1)
		if hut {
			doc := w.Snapshot()
			doc.Buildings = append(doc.Buildings, hutAtTheShore(t, w))
			var err error
			if w, err = sim.LoadSave(doc); err != nil {
				t.Fatal(err)
			}
			w.SetBrain(llm.NewStub(1))
		}
		w.SetRule("fish_work_hut", work)
		ticks(w, 40*sim.DayTicks)
		if !hut && slices.ContainsFunc(w.Buildings(), func(b sim.Building) bool { return b.Kind == "fishing_hut" }) {
			t.Error("the village built a fishing hut: fish_work_hut counts now")
		}
		return w.StateHash()
	}
	if play(false, 1) != play(false, 20) {
		t.Error("without a hut the rule changes the village")
	}
	if play(true, 1) == play(true, 20) {
		t.Error("beside a hut the rule does nothing")
	}
}

// hutAtTheShore is a finished hut beside the water nearest to the store.
func hutAtTheShore(t *testing.T, w *sim.World) sim.SaveBuilding {
	t.Helper()
	store, size, tiles := w.Buildings()[0], w.Size(), w.Tiles()
	for r := 1; r < size; r++ {
		for i, tile := range tiles {
			x, y := i%size, i/size
			if tile == sim.Water && max(x-store.X, store.X-x)+max(y-store.Y, store.Y-y) == r {
				return sim.SaveBuilding{Kind: "fishing_hut", X: x, Y: y, Done: true}
			}
		}
	}
	t.Fatal("no water")
	return sim.SaveBuilding{}
}
