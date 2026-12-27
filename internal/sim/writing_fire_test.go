package sim

import "testing"

// TestWritingArchiveBurnsAndRebuilds is GOAL outcome 4: when the archive
// burns down its books are gone and the feed says so; a village where
// somebody can still write builds a new one and writes again.
func TestWritingArchiveBurnsAndRebuilds(t *testing.T) {
	w := hamlet(t, 20, 2) // a town
	w.Rules().Set("writing", 1)
	w.Rules().Set("disasters", 2)
	w.Rules().Set("fire_burn", 10)
	w.Rules().Set("fire_chance", 0)
	w.tick = 1
	bi := len(w.buildings)
	w.buildings = append(w.buildings, Building{Kind: "archive", X: 20, Y: 20, Done: true, Work: 30,
		Books: []Book{{Subject: "farmer", Author: "Mira", Day: 50}, {Subject: "fisher", Author: "Tom", Day: 52}}})
	writer := &w.villagers[0]
	writer.CanWrite = true
	writer.person.Work[0] = 600 // a skilled farmer (level_work 150 x 4)
	if err := w.AdminFire(bi); err != nil {
		t.Fatal(err)
	}
	w.buildings[bi].Wet = 0 // nobody pours: the fire burns its course
	for n := 0; n < 30 && w.buildings[bi].Ruined == 0; n++ {
		w.Tick()
	}
	if w.buildings[bi].Ruined == 0 {
		t.Fatalf("the archive never burned down (Burn %d)", w.buildings[bi].Burn)
	}
	if len(w.buildings[bi].Books) != 0 {
		t.Errorf("the burned archive still keeps %d books, want none", len(w.buildings[bi].Books))
	}
	if !said(w, "Fire: the archive's 2 books burned.") {
		t.Error("the feed does not say the archive's books burned")
	}
	if !w.wantsArchive() {
		t.Fatal("nobody wants a new archive though a writer still lives")
	}
	// A new archive is proposed and raised by the builders.
	if !w.do(1, "propose", "archive,38,38") {
		t.Fatal("the new archive could not be proposed")
	}
	ni := len(w.buildings) - 1
	for n := 0; n < 2000 && !w.buildings[ni].Done; n++ {
		w.Tick()
	}
	if !w.buildings[ni].Done {
		t.Fatalf("the new archive never stood (work %d)", w.buildings[ni].Work)
	}
	// And somebody writes in it again.
	v := &w.villagers[0]
	v.X, v.Y = 38, 40 // the door of the new archive
	v.Hunger, v.Energy = 0, 100
	w.village.Wood = 10 // the builders spent the storehouse wood
	for n := 0; n < 80 && len(w.buildings[ni].Books) == 0; n++ {
		w.execute(0, Decision{Action: "write", Target: "farmer", Source: "stub"})
	}
	if len(w.buildings[ni].Books) != 1 || w.buildings[ni].Books[0].Subject != "farmer" {
		t.Errorf("nobody wrote again in the new archive: %v", w.buildings[ni].Books)
	}
}

// TestWritingSaveBurningArchive is GOAL outcome 7 for a burning archive: a
// save taken with the archive alight and books in it loads exactly, and
// both worlds go on alike.
func TestWritingSaveBurningArchive(t *testing.T) {
	w := hamlet(t, 20, 2)
	w.Rules().Set("writing", 1)
	w.Rules().Set("disasters", 2)
	w.Rules().Set("fire_burn", 10)
	w.Rules().Set("fire_chance", 0)
	w.tick = 1
	bi := len(w.buildings)
	w.buildings = append(w.buildings, Building{Kind: "archive", X: 20, Y: 20, Done: true, Work: 30,
		Books: []Book{{Subject: "farmer", Author: "Mira", Day: 50}}})
	w.villagers[0].CanWrite = true
	if err := w.AdminFire(bi); err != nil {
		t.Fatal(err)
	}
	w.buildings[bi].Wet = 0
	// A windowed save (the autosave shape) replays with the archive alight.
	w.TrimLogs(w.CurrentTick())
	for range 5 {
		w.Tick()
	}
	if r := ReplaySave(w.Snapshot()); !r.OK {
		t.Errorf("a save with the archive burning does not replay: %+v", r)
	}
	loaded, err := LoadSave(w.Snapshot())
	if err != nil {
		t.Fatalf("load the save: %v", err)
	}
	loaded.SetBrain(always("builder")) // a save carries no brain
	if got := loaded.StateHash(); got != w.StateHash() {
		t.Fatalf("loaded state %016x, want %016x", got, w.StateHash())
	}
	for range 200 * DayTicks {
		w.Tick()
		loaded.Tick()
	}
	if got := loaded.StateHash(); got != w.StateHash() {
		t.Errorf("after 200 days loaded state %016x, want %016x", got, w.StateHash())
	}
}
