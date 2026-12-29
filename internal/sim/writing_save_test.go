package sim_test

import (
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

func archiveStands(w *sim.World) bool {
	for _, b := range w.Buildings() {
		if b.Kind == "archive" && b.Done {
			return true
		}
	}
	return false
}

// TestWritingSaveMidBook is GOAL outcome 7 for book work in flight: a save
// taken while somebody is mid-write or mid-read, loaded, keeps the work
// banked and the world goes on exactly as the never-saved one.
func TestWritingSaveMidBook(t *testing.T) {
	w := sim.NewWorld(1)
	w.SetRule("care", 0)       // with long lives writing comes later
	w.SetRule("real_names", 0) // and old seed names
	w.SetRule("go_home", 0)    // and from before go_home
	w.SetRule("life_days", 120)
	w.SetRule("child_days", 12)
	w.SetBrain(llm.NewStub(1))
	caught := false
	for tick := 0; tick < 250*sim.DayTicks && !caught; tick++ {
		w.Tick()
		if !archiveStands(w) { // no book work before it, and a snapshot every tick took a minute
			continue
		}
		for _, v := range w.Snapshot().Villagers {
			if v.WorkKind == "write" || v.WorkKind == "read" {
				caught = true
				break
			}
		}
	}
	if !caught {
		t.Fatal("no book work in flight in the first 250 days of seed 1")
	}
	doc := w.Snapshot()
	if r := sim.ReplaySave(doc); !r.OK {
		t.Fatalf("replay of the mid-book save: %+v", r)
	}
	loaded, err := sim.LoadSave(doc)
	if err != nil {
		t.Fatalf("load the save: %v", err)
	}
	loaded.SetBrain(llm.NewStub(1)) // a save carries no brain
	if got := loaded.StateHash(); got != w.StateHash() {
		t.Fatalf("loaded state %016x, want %016x", got, w.StateHash())
	}
	for range 200 * sim.DayTicks {
		w.Tick()
		loaded.Tick()
	}
	if got := loaded.StateHash(); got != w.StateHash() {
		t.Errorf("after 200 more days loaded state %016x, want %016x", got, w.StateHash())
	}
}
