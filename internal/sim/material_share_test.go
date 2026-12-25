package sim_test

import (
	"slices"
	"testing"

	"openemergence/internal/llm"
	"openemergence/internal/sim"
)

// savedBefore is a world as version 0.9.0 saved it: material_share was 40 from
// the start, and because that was the default no log says so. The admin may have
// reset the rules on day 10.
func savedBefore(t *testing.T, days int, reset bool) (*sim.World, sim.SaveDoc) {
	t.Helper()
	w := sim.NewWorld(1)
	if err := w.SetRule("material_share", 40); err != nil {
		t.Fatal(err)
	}
	w.SetBrain(llm.NewStub(1))
	resetAt := 0
	for w.TickCount() < days*sim.DayTicks {
		w.Tick()
		if reset && w.TickCount() == 10*sim.DayTicks {
			resetAt = w.TickCount()
			w.AdminResetRules()
			if err := w.SetRule("material_share", 40); err != nil { // what the reset did in 0.9.0
				t.Fatal(err)
			}
		}
	}
	doc := w.Snapshot()
	doc.RulesFormat = 1
	doc.God = slices.DeleteFunc(slices.Clone(doc.God), func(g sim.SaveGod) bool {
		return g.Rule == "material_share" && (g.Tick == 0 || g.Tick == resetAt)
	})
	return w, doc
}

func TestMaterialShareKeepsOldWorlds(t *testing.T) {
	if got := sim.NewWorld(1).Rule("material_share"); got != 72 {
		t.Errorf("a new world has material_share %d, want 72", got)
	}
	for _, reset := range []bool{false, true} {
		w, doc := savedBefore(t, 20, reset)
		if r := sim.ReplaySave(doc); !r.OK {
			t.Errorf("reset %v: the replay of an old world differs at tick %d, %v", reset, r.DifferTick, r.Err)
		}
		old, err := sim.LoadSave(doc)
		if err != nil {
			t.Fatal(err)
		}
		if got := old.Rule("material_share"); got != 40 {
			t.Errorf("reset %v: an old world loads with material_share %d, want 40", reset, got)
		}
		if old.AdminTouched() != reset {
			t.Errorf("reset %v: an old world counts as changed by an admin: %v", reset, old.AdminTouched())
		}
		old.SetBrain(llm.NewStub(1))
		for range 5 * sim.DayTicks {
			w.Tick()
			old.Tick()
		}
		if w.StateHash() != old.StateHash() {
			t.Errorf("reset %v: an old world goes on in another way", reset)
		}
		if r := sim.ReplaySave(old.Snapshot()); !r.OK { // saved again, by this version
			t.Errorf("reset %v: saved again its replay differs at tick %d, %v", reset, r.DifferTick, r.Err)
		}
	}

	// a document from before the rules were saved in full
	_, doc := savedBefore(t, 1, false)
	doc.RulesFormat, doc.Rules = 0, nil
	if old, err := sim.LoadSave(doc); err != nil || old.Rule("material_share") != 40 {
		t.Errorf("a document without rules loads with another material_share, %v", err)
	}
}

// A new world saves and replays with the new number.
func TestMaterialShareOfANewWorld(t *testing.T) {
	w := sim.NewWorld(1)
	w.SetBrain(llm.NewStub(1))
	for range 20 * sim.DayTicks {
		w.Tick()
	}
	doc := w.Snapshot()
	if r := sim.ReplaySave(doc); !r.OK {
		t.Errorf("the replay differs at tick %d, %v", r.DifferTick, r.Err)
	}
	if got, err := sim.LoadSave(doc); err != nil || got.Rule("material_share") != 72 || got.AdminTouched() {
		t.Errorf("loads with %d, touched %v, %v", got.Rule("material_share"), got.AdminTouched(), err)
	}
}
