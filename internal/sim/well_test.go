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
