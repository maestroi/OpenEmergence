package sim

// goal-9 M1: a house burns down. The village starts the fire by hand (the
// button, AdminFire); the house smokes, flames and burns down to a ruin; the
// rules can put it out and a fire begun at level 0 burns on. M5's fires come
// by themselves, M4's water puts them out — this test is what M1 owes.

import (
	"strings"
	"testing"
)

// fireWorld is a hamlet with disasters on, so a fire may burn.
func fireWorld(t *testing.T, n, stage int) *World {
	t.Helper()
	w := hamlet(t, n, stage)
	w.Rules().Set("disasters", 2)
	return w
}

// storeIndex is the hamlet's storehouse.
func storeIndex(w *World) int {
	for i, b := range w.buildings {
		if b.Kind == "storehouse" {
			return i
		}
	}
	return -1
}

func TestFireBurnsDown(t *testing.T) {
	// A wooden house with nobody near always becomes a ruin after fire_burn
	// ticks, and its residents sleep outside from then on.
	w := fireWorld(t, 20, 0)
	const house = 1 // the hamlet's first house, at (20, 24); the meadow's storehouse is 0
	if err := w.AdminFire(house); err != nil {
		t.Fatal(err)
	}
	if w.fire == nil || w.fire.Level != 2 || w.fire.Homes != 4 || w.fire.Kind != "house" {
		t.Fatalf("the fire began as %+v", w.fire)
	}
	if b := w.buildings[house]; b.Burn != 1 || b.Wet != w.Rule("fire_buckets") {
		t.Errorf("the house is alight with Burn %d, Wet %d, want 1 and %d", b.Burn, b.Wet, w.Rule("fire_buckets"))
	}
	if !said(w, "Fire: smoke over the house at (20, 24), an admin set it alight.") {
		t.Error("the feed does not tell of the smoke")
	}
	var residents []int
	for i, v := range w.villagers {
		if v.Home == house {
			residents = append(residents, i)
		}
	}
	if len(residents) == 0 {
		t.Fatal("nobody lives in the house, so the test shows nothing")
	}
	limit := w.Rule("fire_burn")
	for i := 0; i < limit-1; i++ {
		w.Tick()
		if i == limit-3 && !w.buildings[house].Done {
			t.Error("the house burned down before fire_burn ticks")
		}
	}
	b := w.buildings[house]
	if b.Done || b.Task != "ruin" || b.Ruined != w.tick {
		t.Fatalf("after %d ticks the house is %+v, want a ruin of this tick", limit, b)
	}
	if b.WoodNeed != 0 || b.StoneNeed != 0 || b.Work != 0 || b.Hens != 0 || b.Eggs != 0 {
		t.Errorf("the ruin holds %d/%d/%d and %d hens with %d eggs", b.WoodNeed, b.StoneNeed, b.Work, b.Hens, b.Eggs)
	}
	for _, i := range residents {
		if w.villagers[i].Home != -1 {
			t.Errorf("%s still lives in the ruin (Home %d)", w.villagers[i].Name, w.villagers[i].Home)
		}
	}
	if !said(w, "Fire: the house at (20, 24) has burned down.") {
		t.Error("the feed does not tell of the burn-down")
	}
	if w.fire != nil {
		t.Error("the fire went on with nothing burning")
	}
	if len(w.fires) != 1 {
		t.Fatalf("%d fire records, want 1", len(w.fires))
	}
	r := w.fires[0]
	if r.Start != 0 || r.End != limit-1 || r.Building != "house" || r.X != 20 || r.Y != 24 ||
		r.Cause != "an admin" || len(r.Lost) != 1 || r.Lost[0] != "house" || r.Fought != 0 || len(r.Died) != 0 {
		t.Errorf("the record is %+v", r)
	}
	if !said(w, "Fire: the fire at (20, 24) is out.") {
		t.Error("the feed does not tell that the fire is out")
	}
	if w.Name(house) != "ruin" {
		t.Errorf("the ruin is named %q", w.Name(house))
	}
	if why := w.Reason(house); why == "" || !strings.Contains(why, "burned down on day") {
		t.Errorf("the ruin's reason is %q", why)
	}
	if why := w.busyReason(house); why != "it is a ruin" {
		t.Errorf("a ruin is busy because %q", why)
	}

	// A stone house burns half as fast: a ruin after twice fire_burn ticks.
	w = fireWorld(t, 20, 1)
	w.buildings[house].Level = 1
	if err := w.AdminFire(house); err != nil {
		t.Fatal(err)
	}
	limit = 2 * w.Rule("fire_burn")
	for i := 0; i < limit-1; i++ {
		w.Tick()
		if i == w.Rule("fire_burn")-2 && !w.buildings[house].Done {
			t.Error("the stone house burned down as fast as a wooden one")
		}
	}
	if b := w.buildings[house]; b.Done || b.Task != "ruin" {
		t.Errorf("after %d ticks the stone house is %+v", limit, b)
	}

	// Every refusal has its reason.
	refuse := func(what string, w *World, i int) {
		t.Helper()
		if why := w.fireReason(i); why == "" {
			t.Errorf("%s: building %d can catch fire", what, i)
		}
	}
	w = fireWorld(t, 20, 0)
	w.Rules().Set("evolve", 0)
	refuse("evolve off", w, house)
	w = fireWorld(t, 20, 0)
	w.Rules().Set("fire", 0)
	refuse("fire off", w, house)
	w = fireWorld(t, 20, 0)
	if err := w.AdminFire(house); err != nil {
		t.Fatal(err)
	}
	refuse("a fire burns already", w, 1)
	w = fireWorld(t, 20, 0)
	w.Rain()
	refuse("rain", w, house)
	w = fireWorld(t, 20, 0)
	refuse("no such building", w, -1)
	refuse("no such building", w, len(w.buildings))
	w = fireWorld(t, 20, 0)
	w.buildings = append(w.buildings, Building{Kind: "house", X: 2, Y: 2})
	refuse("not finished", w, len(w.buildings)-1)
	w = fireWorld(t, 20, 0)
	w.buildings = append(w.buildings, Building{Kind: "quarry_pit", X: 2, Y: 2, Done: true})
	refuse("a quarry pit does not burn", w, len(w.buildings)-1)
	w.buildings = append(w.buildings, Building{Kind: "farm_plot", X: 4, Y: 2, Done: true})
	refuse("a farm plot does not burn", w, len(w.buildings)-1)
	w = fireWorld(t, 20, 0)
	w.move = &Move{Old: house, New: house + 1}
	refuse("being moved", w, house)
	refuse("being moved", w, house+1)
	w.move = nil
	w = meadow(t) // one storehouse only
	w.Rules().Set("disasters", 2)
	refuse("the last storehouse", w, 0)
	w = fireWorld(t, 20, 0) // two storehouses: neither is the last
	if why := w.fireReason(storeIndex(w)); why != "" {
		t.Errorf("a storehouse that is not the last one: %q", why)
	}
	w = fireWorld(t, 5, 0) // one house only
	refuse("fewer than half of the houses", w, 1)

	// The button with no building named picks one that can catch fire, by the
	// world's own dice, and records the god action with the picked index.
	wa, wb := fireWorld(t, 20, 0), fireWorld(t, 20, 0)
	if err := wa.AdminFire(-1); err != nil {
		t.Fatal(err)
	}
	if err := wb.AdminFire(-1); err != nil {
		t.Fatal(err)
	}
	if wa.fire == nil || wb.fire == nil || wa.fire.X != wb.fire.X || wa.fire.Y != wb.fire.Y {
		t.Errorf("the button's fire: %+v and %+v", wa.fire, wb.fire)
	}
	g := wa.godLog[len(wa.godLog)-1]
	burning := -1
	for i, bb := range wa.buildings {
		if bb.Burn > 0 {
			burning = i
		}
	}
	if g.Action != "fire" || g.ID != burning || burning < 0 {
		t.Errorf("the god action is %+v, the fire burns %d", g, burning)
	}

	// Saved and loaded in smoke, in flames and as a ruin, the world goes on
	// like one that was never saved.
	for _, moment := range []int{4, 30, 72} { // smoke, flames, ruin
		never, saved := fireWorld(t, 20, 0), fireWorld(t, 20, 0)
		if err := never.AdminFire(house); err != nil {
			t.Fatal(err)
		}
		if err := saved.AdminFire(house); err != nil {
			t.Fatal(err)
		}
		ticks(never, moment)
		ticks(saved, moment)
		loaded, err := LoadSave(saved.Snapshot())
		if err != nil {
			t.Fatalf("tick %d: LoadSave: %v", moment, err)
		}
		loaded.SetBrain(always("builder"))
		if never.StateHash() != loaded.StateHash() {
			t.Fatalf("tick %d: the loaded world is not the saved one", moment)
		}
		for j := 0; j < 20; j++ {
			never.Tick()
			loaded.Tick()
			if never.StateHash() != loaded.StateHash() {
				t.Fatalf("tick %d: the world saved at %d went another way", never.CurrentTick(), moment)
			}
		}
	}

	// ReplaySave is OK, windowed as an autosave is, in flames and as a ruin.
	w = fireWorld(t, 20, 0)
	if err := w.AdminFire(house); err != nil {
		t.Fatal(err)
	}
	ticks(w, 30)
	w.TrimLogs(w.CurrentTick()) // the autosave shape: the window opens here
	ticks(w, 10)
	if r := ReplaySave(w.Snapshot()); !r.OK {
		t.Errorf("a world saved in flames does not replay: tick %d %v", r.DifferTick, r.Err)
	}
	w.TrimLogs(w.CurrentTick())
	ticks(w, 40) // past the ruin: the fire is over, the house is a ruin
	if r := ReplaySave(w.Snapshot()); !r.OK {
		t.Errorf("a world saved as a ruin does not replay: tick %d %v", r.DifferTick, r.Err)
	}

	// disasters from 2 to 0 mid-fire puts the fire out at once, whole.
	w = fireWorld(t, 20, 0)
	if err := w.AdminFire(house); err != nil {
		t.Fatal(err)
	}
	ticks(w, 5)
	w.Rules().Set("disasters", 0)
	w.Tick()
	if w.fire != nil {
		t.Error("the fire went on with disasters 0")
	}
	if b := w.buildings[house]; !b.Done || b.Burn != 0 || b.Wet != 0 {
		t.Errorf("the house was not left whole: %+v", b)
	}
	if len(w.fires) != 1 || len(w.fires[0].Lost) != 0 {
		t.Errorf("the record is %+v", w.fires)
	}
	if !said(w, "Fire: the fire at (20, 24) is out.") {
		t.Error("the feed does not tell that the fire is out")
	}

	// A fire begun at level 0 burns on.
	w = fireWorld(t, 20, 0)
	w.Rules().Set("disasters", 0)
	if err := w.AdminFire(house); err != nil {
		t.Fatal(err)
	}
	if w.fire == nil || w.fire.Level != 0 {
		t.Fatalf("the button's fire began as %+v", w.fire)
	}
	ticks(w, w.Rule("fire_burn")-1)
	if b := w.buildings[house]; b.Task != "ruin" {
		t.Errorf("a fire begun at level 0 did not burn on: %+v", b)
	}
	if len(w.fires) != 1 || len(w.fires[0].Lost) != 1 {
		t.Errorf("the record is %+v", w.fires)
	}
}
