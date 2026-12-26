package sim

// goal-9 M10: somebody thinks of it. A fire that people fought may bring the
// idea for the well; the third fought fire that nobody knows after brings it
// for certain. Knowledge rides the person and the save, and a dead carrier or
// a child never learns. This test is what M10 owes.

import (
	"fmt"
	"testing"
)

// fightEnd starts a fire on the hamlet's house and ends it as if the given
// villagers had poured, without playing the fight.
func fightEnd(t *testing.T, w *World, carriers ...int) {
	t.Helper()
	if err := w.AdminFire(1); err != nil {
		t.Fatalf("AdminFire: %v", err)
	}
	w.fire.Fought = len(carriers)
	for _, i := range carriers {
		w.villagers[i].poured = 1
	}
	w.endFire(true)
}

// unfoughtEnd starts a fire and ends it with nobody pouring.
func unfoughtEnd(t *testing.T, w *World) {
	t.Helper()
	if err := w.AdminFire(1); err != nil {
		t.Fatalf("AdminFire: %v", err)
	}
	w.fire.Fought = 0
	w.endFire(false)
}

// knowers lists the living villagers that know how to build a well.
func knowers(w *World) []int {
	var out []int
	for i := range w.villagers {
		if w.knowsWell(i) {
			out = append(out, i)
		}
	}
	return out
}

// clever sets every villager's intelligence (the people rule must be on).
func clever(w *World, intel ...[2]int) {
	for i := range w.villagers {
		w.villagers[i].person.Stats = [4]int{5, 5, 5, 5}
	}
	for _, c := range intel {
		w.villagers[c[0]].person.Stats[Intelligence] = c[1]
	}
}

// ideasWith plays n fought fires over every carrier in turn (one carrier per
// fire, the tick moving with each) and returns the knowers.
func ideasWith(t *testing.T, intel, n int) []int {
	w := fireWorld(t, 20, 0)
	w.Rules().Set("people", 1)
	w.Rules().Set("shifts", 1)
	for i := range w.villagers {
		w.villagers[i].person.Stats = [4]int{5, 5, intel, 5}
	}
	for k := 0; k < n; k++ {
		w.tick++ // the dice roll moves with the tick, as in a played world
		fightEnd(t, w, k%len(w.villagers))
	}
	return knowers(w)
}

func TestWellIdea(t *testing.T) {
	// Without a fire nobody ever knows.
	fresh := fireWorld(t, 20, 0)
	if len(knowers(fresh)) != 0 {
		t.Error("a village without a fire has somebody who knows")
	}

	// With idea_chance 0 the third fought fire gives exactly one who knows,
	// the cleverest carrier, and not the second.
	{
		w := fireWorld(t, 20, 0)
		w.Rules().Set("idea_chance", 0)
		w.Rules().Set("people", 1)
		w.Rules().Set("shifts", 1)
		clever(w, [2]int{3, 3}, [2]int{7, 8})
		fightEnd(t, w, 3, 7)
		fightEnd(t, w, 3, 7)
		if got := knowers(w); len(got) != 0 {
			t.Errorf("the second fought fire brought the idea: %v", got)
		}
		fightEnd(t, w, 3, 7)
		if got := knowers(w); len(got) != 1 || got[0] != 7 {
			t.Fatalf("the third fought fire gave %v, want exactly the cleverest carrier 7", got)
		}
		if !said(w, fmt.Sprintf("%s fought the fire and thought of a well.", w.villagers[7].Name)) {
			t.Error("the feed does not tell of the idea")
		}
	}

	// Unfought fires do not count: two unfought and one fought leave nobody
	// knowing; two more fought fires make the third fought one.
	{
		w := fireWorld(t, 20, 0)
		w.Rules().Set("idea_chance", 0)
		unfoughtEnd(t, w)
		unfoughtEnd(t, w)
		fightEnd(t, w, 5)
		if got := knowers(w); len(got) != 0 {
			t.Errorf("an unfought fire counted: %v", got)
		}
		fightEnd(t, w, 3)
		fightEnd(t, w, 3, 5, 7) // poured is reset with every fire: the third counts its own carriers
		if got := knowers(w); len(got) != 1 || got[0] != 3 {
			t.Fatalf("the third fought fire gave %v, want the lowest-index carrier 3 (all equal without people)", got)
		}
	}

	// Over 400 fires with intelligence 10 the idea comes more often than
	// with 1; with people 0 all carriers have the same chance (idea_chance
	// 200 gives every carrier the idea at once).
	{
		hi, lo := ideasWith(t, 10, 400), ideasWith(t, 1, 400)
		if len(hi) <= len(lo) {
			t.Errorf("intelligence 10 gave %d knowers over 400 fires, intelligence 1 gave %d", len(hi), len(lo))
		}
		w := fireWorld(t, 20, 0)
		w.Rules().Set("idea_chance", 200)
		w.Rules().Set("people", 0)
		fightEnd(t, w, 2, 9)
		if got := knowers(w); len(got) != 2 {
			t.Errorf("with people 0 the carriers do not share one chance: %v", got)
		}
	}

	// A dead carrier and a child never learn, also for the certain idea.
	{
		w := fireWorld(t, 20, 0)
		w.Rules().Set("idea_chance", 1000)
		w.Rules().Set("people", 1)
		w.Rules().Set("shifts", 1)
		clever(w, [2]int{0, 10}, [2]int{1, 10}, [2]int{4, 1})
		w.villagers[0].Dead = true
		w.villagers[1].IsChild = true
		fightEnd(t, w, 0, 1, 4)
		if got := knowers(w); len(got) != 1 || got[0] != 4 {
			t.Errorf("the dead or the child learned: %v", got)
		}
		w2 := fireWorld(t, 20, 0)
		w2.Rules().Set("idea_chance", 0)
		w2.Rules().Set("people", 1)
		w2.Rules().Set("shifts", 1)
		clever(w2, [2]int{0, 10}, [2]int{4, 1})
		w2.villagers[0].Dead = true
		fightEnd(t, w2, 0, 4)
		fightEnd(t, w2, 0, 4)
		fightEnd(t, w2, 0, 4)
		if got := knowers(w2); len(got) != 1 || got[0] != 4 {
			t.Errorf("the certain idea went to the dead carrier: %v", got)
		}
	}

	// Saved and loaded keeps the list and the count.
	{
		w := fireWorld(t, 20, 0)
		w.Rules().Set("idea_chance", 0)
		w.Rules().Set("people", 1)
		w.Rules().Set("shifts", 1)
		clever(w, [2]int{3, 3}, [2]int{7, 8})
		fightEnd(t, w, 3, 7)
		fightEnd(t, w, 3, 7)
		fightEnd(t, w, 3, 7)
		loaded, err := LoadSave(w.Snapshot())
		if err != nil {
			t.Fatalf("LoadSave: %v", err)
		}
		if !loaded.knowsWell(7) {
			t.Error("the loaded world lost the knowledge")
		}
		if len(loaded.fires) != len(w.fires) {
			t.Errorf("the loaded world holds %d fire records, want %d", len(loaded.fires), len(w.fires))
		}
		if loaded.StateHash() != w.StateHash() {
			t.Error("the knowledge does not ride the state hash")
		}
	}
}

// TestWellBuilt — goal-9 M11 (GOAL "The well"): the village builds wells. A
// prepared village with somebody who knows builds one well, 40 people two, and
// without a knower none — also when proposed by hand; every level of
// disasters works. Two equal unspread fires, one with a well within 5 steps
// and one 20 steps to the shore: the first is out in at most two thirds of
// the ticks of the second. A field beside a well ripens in at most 0.82 of
// the time, in winter the same as others. Saved with the well half built it
// goes on the same.
func TestWellBuilt(t *testing.T) {
	// wellsOf counts the finished wells.
	wellsOf := func(w *World) int {
		n := 0
		for _, b := range w.buildings {
			if b.Kind == "well" && b.Done {
				n++
			}
		}
		return n
	}

	// wellVillage prepares the hamlet so the only thing it lacks is a well:
	// enough field that food is no reason and enough stores that storage is
	// not either (lacks() puts both before the well).
	wellVillage := func(t *testing.T, n, stage int, knowers ...int) *World {
		t.Helper()
		var w *World
		if n > 20 {
			w = townHamlet(t, n, stage)
		} else {
			w = hamlet(t, n, stage)
		}
		w.Rules().Set("disasters", 2)
		w.Rules().Set("fire_chance", 0) // no fire disturbs the building leg
		for x := 18; x < 30; x++ {
			w.field = append(w.field, FieldTile{X: x, Y: 50}, FieldTile{X: x, Y: 51})
		}
		for s := 0; s < 1+n/12; s++ {
			w.buildings = append(w.buildings, Building{Kind: "storehouse", X: 40 + 4*s, Y: 30, Done: true, Work: 20})
		}
		for _, i := range knowers {
			w.learn(i)
		}
		return w
	}

	// One who knows: one well. Forty people: two.
	{
		w := wellVillage(t, 20, 1, 3)
		for n := 0; n < 6000 && wellsOf(w) < 1; n++ {
			w.Tick()
		}
		if wellsOf(w) != 1 {
			t.Errorf("the village with one knower built %d wells, want 1", wellsOf(w))
		}
		if got := w.daySnapshot(w.tick / DayTicks).Wells; got != 1 {
			t.Errorf("the metrics row holds %d wells, want 1", got)
		}
	}
	{
		w := wellVillage(t, 40, 1, 5)
		for n := 0; n < 6000 && wellsOf(w) < 2; n++ {
			w.Tick()
		}
		if wellsOf(w) != 2 {
			t.Errorf("the village of 40 built %d wells, want 2", wellsOf(w))
		}
	}

	// Every level of disasters builds the well.
	for _, d := range []int{0, 1, 2, 3} {
		w := wellVillage(t, 20, 1, 3)
		w.Rules().Set("disasters", d)
		for n := 0; n < 6000 && wellsOf(w) < 1; n++ {
			w.Tick()
		}
		if wellsOf(w) != 1 {
			t.Errorf("disasters %d: the village built %d wells, want 1", d, wellsOf(w))
		}
	}

	// Without anybody who knows: none, also when proposed by hand.
	{
		w := wellVillage(t, 20, 1)
		for n := 0; n < 3000; n++ {
			w.Tick()
		}
		if wellsOf(w) != 0 {
			t.Errorf("without a knower the village built %d wells", wellsOf(w))
		}
		x, y := w.firstBuildTile("well")
		if x < 0 {
			t.Fatal("no legal well tile to propose on")
		}
		if w.execute(0, Decision{Action: "propose", Target: fmt.Sprintf("well,%d,%d", x, y)}) {
			t.Error("a hand proposal opened a well site without a knower")
		}
		if w.proposeRefusal != "nobody knows how to build a well" {
			t.Errorf("the refusal is %q, want %q", w.proposeRefusal, "nobody knows how to build a well")
		}
	}

	// Water decides: two equal unspread wooden houses with 8 helpers and the
	// shore 20 steps away, one with a well within 5 steps.
	fireRace := func(t *testing.T, withWell bool) int {
		t.Helper()
		w := fireWorld(t, 10, 0)
		w.Rules().Set("fire_spread", 0)
		w.Rules().Set("fire_burn", 300) // both fires are put out by water
		w.villagers[8].X, w.villagers[8].Y = 60, 60
		w.villagers[9].X, w.villagers[9].Y = 60, 61
		if withWell {
			w.buildings = append(w.buildings, Building{Kind: "well", X: 21, Y: 22, Done: true, Work: 24})
		} else {
			for x := 2; x <= 4; x++ {
				for y := 22; y <= 26; y++ {
					w.tiles[y*MapSize+x] = Water
				}
			}
		}
		if err := w.AdminFire(1); err != nil {
			t.Fatal(err)
		}
		ticks := 0
		for w.fire != nil && ticks < 5000 {
			w.Tick()
			ticks++
		}
		if w.fire != nil {
			t.Fatal("the fire never went out")
		}
		return ticks
	}
	near, far := fireRace(t, true), fireRace(t, false)
	if near*3 > far*2 {
		t.Errorf("the fire with the well took %d ticks, the shore fire %d: not two thirds", near, far)
	}

	// A field beside a well ripens in at most 0.82 of the time; in winter the
	// same as others.
	{
		w := meadow(t)
		w.Rules().Set("years", 0)
		w.buildings = append(w.buildings, Building{Kind: "well", X: 16, Y: 24, Done: true, Work: 24})
		w.field = append(w.field, FieldTile{X: 18, Y: 24, Planted: true}, FieldTile{X: 40, Y: 40, Planted: true})
		nearRipe, farRipe := -1, -1
		for n := 0; n < 400 && (nearRipe < 0 || farRipe < 0); n++ {
			w.Tick()
			if nearRipe < 0 && w.field[0].Ripe() {
				nearRipe = n + 1
			}
			if farRipe < 0 && w.field[1].Ripe() {
				farRipe = n + 1
			}
		}
		if nearRipe < 0 || farRipe < 0 {
			t.Fatalf("the fields never ripened: %v", w.field)
		}
		if float64(nearRipe) > 0.82*float64(farRipe) {
			t.Errorf("the field beside the well ripened in %d ticks, the other in %d", nearRipe, farRipe)
		}
	}
	{
		w := meadow(t)
		w.Rules().Set("years", 1)
		w.calendar = calendar{Year: 1, Start: -30} // every day reads winter, the year stays 1
		w.buildings = append(w.buildings, Building{Kind: "well", X: 16, Y: 24, Done: true, Work: 24})
		w.field = append(w.field, FieldTile{X: 18, Y: 24, Planted: true}, FieldTile{X: 40, Y: 40, Planted: true})
		for n := 0; n < 60; n++ {
			w.Tick()
		}
		if w.field[0].Growth != w.field[1].Growth {
			t.Errorf("in winter the well helped the field: %d against %d", w.field[0].Growth, w.field[1].Growth)
		}
	}

	// Saved with the well half built it goes on the same.
	{
		w := wellVillage(t, 20, 1, 3)
		saw := false
		for n := 0; n < 6000 && !saw; n++ {
			w.Tick()
			for _, b := range w.buildings {
				if b.Kind == "well" && !b.Done && b.Work > 0 {
					saw = true
				}
			}
		}
		if !saw {
			t.Fatal("the well site never took work")
		}
		loaded, err := LoadSave(w.Snapshot())
		if err != nil {
			t.Fatalf("LoadSave: %v", err)
		}
		loaded.SetBrain(always("builder")) // the brain is not part of the save
		for n := 0; n < 1500; n++ {
			w.Tick()
			loaded.Tick()
		}
		if wellsOf(w) != 1 || wellsOf(loaded) != 1 {
			t.Errorf("the half-built well did not go on: %d and %d", wellsOf(w), wellsOf(loaded))
		}
		if w.StateHash() != loaded.StateHash() {
			t.Error("the saved world does not go on the same")
		}
	}
}
