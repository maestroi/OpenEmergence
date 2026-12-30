package sim

import "testing"

// schoolDiscoveryWorld is a prepared town (stage 2, a writer, four
// children) with an archive standing and a school begun but not finished.
func schoolDiscoveryWorld(t *testing.T) (*World, int) {
	t.Helper()
	w := schoolTownWorld(t)
	w.buildings = append(w.buildings, Building{Kind: "archive", X: 30, Y: 10, Done: true})
	for k := 1; k < 5; k++ {
		w.villagers[k].IsChild = true
		w.villagers[k].bornTick = -50 * DayTicks
	}
	w.Rules().Set("disasters", 2)
	school := Building{Kind: "school", X: 40, Y: 10}
	school.Work = w.workFor(school) - 1
	w.buildings = append(w.buildings, school)
	return w, len(w.buildings) - 1
}

func schoolDiscovery(t *testing.T, w *World) Discovery {
	t.Helper()
	for _, d := range w.Discoveries() {
		if d.Key == "school" {
			return d
		}
	}
	t.Fatal("no school discovery in the list")
	return Discovery{}
}

// TestSchoolDiscovery — finishing the school finds it, on that day, and
// the finding stays found: after the school burns down, after the rule
// goes off, and through a save and load. Before the finish there is only
// the hint.
func TestSchoolDiscovery(t *testing.T) {
	w, si := schoolDiscoveryWorld(t)
	d := schoolDiscovery(t, w)
	if d.Found || d.Hint != "Children want to learn more than their parents can show them." || d.Description != "" {
		t.Fatalf("before the finish: %+v, want unfound with only the hint", d)
	}
	if !d.Possible {
		t.Fatalf("before the finish: school not possible in a town with the rule on: %+v", d)
	}
	// The builder stands at the door row with one work to go.
	v := &w.villagers[0]
	v.X, v.Y = 40, 13
	v.workKind, v.workTile = "build", si
	w.sustainWork(0)
	if !w.buildings[si].Done {
		t.Fatalf("the school did not finish on the last work: %+v", w.buildings[si])
	}
	w.Tick() // the book of life stories records the finish
	d = schoolDiscovery(t, w)
	if !d.Found || d.Day != 1 || d.Description != "Children learn to write here, and then a job." {
		t.Fatalf("on the day it finished: %+v, want found on day 1 with its line", d)
	}
	// Burn it down: the finding stays.
	for i := range w.villagers {
		w.villagers[i].X, w.villagers[i].Y = 5, 5
		w.villagers[i].workKind, w.villagers[i].workTile = "", -1
	}
	if err := w.AdminFire(si); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3*w.Rule("fire_burn")+10 && w.buildings[si].Done; i++ {
		w.Tick()
	}
	if w.buildings[si].Done || w.buildings[si].Task != "ruin" {
		t.Fatalf("the school did not burn down: %+v", w.buildings[si])
	}
	if d := schoolDiscovery(t, w); !d.Found || d.Day != 1 {
		t.Errorf("after the school burned down: %+v, want still found on day 1", d)
	}
	// Switch the rule off: still found, but no longer possible.
	w.Rules().Set("school", 0)
	if d := schoolDiscovery(t, w); !d.Found || d.Day != 1 || d.Possible {
		t.Errorf("with school 0: %+v, want found on day 1 and not possible", d)
	}
	// Through a save and load.
	back, err := LoadSave(w.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	if d := schoolDiscovery(t, back); !d.Found || d.Day != 1 {
		t.Errorf("after save and load: %+v, want found on day 1", d)
	}
	// Possible only while the rule can work: school, writing, care, town.
	gates := []struct {
		rule string
	}{
		{"school"}, {"writing"}, {"care"}, {"town"},
	}
	for _, g := range gates {
		fresh := NewWorld(1)
		fresh.Rules().Set(g.rule, 0)
		if d := schoolDiscovery(t, fresh); d.Possible {
			t.Errorf("%s 0: school still possible: %+v", g.rule, d)
		}
		if d := schoolDiscovery(t, NewWorld(1)); !d.Possible {
			t.Errorf("default rules: school not possible: %+v", d)
		}
	}
	// Reading the list changes nothing in the world.
	before := w.StateHash()
	_ = w.Discoveries()
	if w.StateHash() != before {
		t.Error("reading the discoveries changed the state hash")
	}
}
