package sim

// goal-9 M10: somebody thinks of it. A fire that people fought may bring the
// idea for the well; the third fought fire that nobody knows after brings it
// for certain. Knowledge rides the person and the save, and a dead carrier or
// a child never learns. This test is what M10 owes.

import (
	"fmt"
	"strings"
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

// TestWellKnowledge is goal-9 M12: knowledge lives in people. A builder who
// works on a well site beside an adult who knows, and who built there in the
// same or the last 6 ticks, learns; a child with a living parent who knows
// learns at midnight; when the last who knows dies the feed says it once and
// no new well is begun, though standing ones keep working and a later fire
// brings the idea back. This test is what M12 owes.
func TestWellKnowledge(t *testing.T) {
	// wellSite puts a well site with its materials delivered.
	wellSite := func(w *World, x, y int) int {
		w.buildings = append(w.buildings, Building{Kind: "well", X: x, Y: y})
		return len(w.buildings) - 1
	}
	wellsOf := func(w *World) int {
		n := 0
		for _, b := range w.buildings {
			if b.Kind == "well" && b.Done {
				n++
			}
		}
		return n
	}
	// wantOf counts the wells that stand or are begun.
	haveOf := func(w *World) int {
		n := 0
		for _, b := range w.buildings {
			if b.Kind == "well" && b.Task != "ruin" {
				n++
			}
		}
		return n
	}

	// Two builders, one knowing: both know when the well stands, and a third
	// who built alone does not.
	{
		w := hamlet(t, 20, 0)
		w.Rules().Set("fire_chance", 0)
		w.tick = 1          // so a WellBuilt of 0 can mean "never built"
		wellSite(w, 40, 40) // the 2x2 site covers (40,40)..(41,41)
		w.villagers[0].X, w.villagers[0].Y = 39, 40
		w.villagers[1].X, w.villagers[1].Y = 42, 41
		w.villagers[2].X, w.villagers[2].Y = 59, 60
		w.learn(0)
		for n := 0; n < 40; n++ {
			w.execute(0, Decision{Action: "build", Source: "stub"})
			w.execute(1, Decision{Action: "build", Source: "stub"})
		}
		if wellsOf(w) != 1 {
			t.Fatalf("the well does not stand: %d", wellsOf(w))
		}
		if !w.knowsWell(0) || !w.knowsWell(1) {
			t.Errorf("the two builders do not both know: %v", knowers(w))
		}
		line := fmt.Sprintf("%s learned how to build a well from %s.", w.villagers[1].Name, w.villagers[0].Name)
		if !said(w, line) {
			t.Errorf("the feed does not say %q", line)
		}
		// The third, who built alone far away, does not.
		wellSite(w, 60, 60)
		for n := 0; n < 40; n++ {
			w.execute(2, Decision{Action: "build", Source: "stub"})
		}
		if w.knowsWell(2) {
			t.Error("the builder who worked alone learned how to build a well")
		}
	}

	// A child learns from a living parent who knows, not from a stranger and
	// not from a dead parent.
	{
		w := hamlet(t, 20, 0)
		w.learn(0) // the parent who knows
		for _, c := range []int{1, 2, 3} {
			w.villagers[c].IsChild = true
			w.villagers[c].bornTick = w.tick
		}
		w.villagers[1].shift.Parents = [2]int{1, 0} // parent 0 knows
		w.villagers[2].shift.Parents = [2]int{3, 0} // parent 3 does not; 0 is a stranger
		w.villagers[3].shift.Parents = [2]int{5, 0} // parent 4 knew and died
		w.learn(4)
		w.villagers[4].Dead = true
		for n := 0; n < DayTicks+5; n++ {
			w.Tick()
		}
		if !w.knowsWell(1) {
			t.Error("the child did not learn from its parent who knows")
		}
		if w.knowsWell(2) {
			t.Error("the child learned from a stranger")
		}
		if w.knowsWell(3) {
			t.Error("the child learned from a dead parent")
		}
	}

	// A village of 40 that wants two wells, with one who knows and one well
	// standing.
	prepared := func(t *testing.T) *World {
		t.Helper()
		w := townHamlet(t, 40, 1)
		w.Rules().Set("disasters", 2)
		w.Rules().Set("fire_chance", 0)
		w.Rules().Set("well_people", 10) // 39-40 people want three wells
		for x := 18; x < 30; x++ {
			w.field = append(w.field, FieldTile{X: x, Y: 50}, FieldTile{X: x, Y: 51})
		}
		for s := 0; s < 4; s++ {
			w.buildings = append(w.buildings, Building{Kind: "storehouse", X: 40 + 4*s, Y: 30, Done: true, Work: 20})
		}
		w.learn(0)
		for n := 0; n < 8000 && wellsOf(w) < 1; n++ {
			w.Tick()
		}
		if wellsOf(w) != 1 {
			t.Fatalf("the prepared village never built its well: %d", wellsOf(w))
		}
		// The village wants two; keep only the one that stands, so the check
		// below sees one well and one wanted.
		kept := -1
		rest := w.buildings[:0]
		for i, b := range w.buildings {
			if b.Kind == "well" && b.Done && kept < 0 {
				kept = i
				rest = append(rest, b)
				continue
			}
			if b.Kind == "well" {
				continue // the second site, begun or not, goes away
			}
			rest = append(rest, b)
		}
		w.buildings = rest
		// The builders at the site learned from the knower while it built
		// (goal-9 M12); for this leg only villager 0 may know.
		for i := range w.villagers {
			if i != 0 {
				w.villagers[i].Knows = nil
				w.villagers[i].WellBuilt = 0
			}
		}
		if len(knowers(w)) != 1 {
			t.Fatalf("the prepared village has %v who know, want exactly [0]", knowers(w))
		}
		return w
	}
	// kill starves the villager to death: Health 0 alone would be healed
	// before the death block reads it, hunger above 90 makes health fall.
	kill := func(w *World, i int) {
		w.villagers[i].Health = 1
		w.villagers[i].Hunger = 200
	}
	countLines := func(w *World, text string) int {
		n := 0
		for _, e := range w.feed {
			if strings.Contains(e.Reason, text) {
				n++
			}
		}
		return n
	}

	// Kill the last who knows: the line comes once, 60 days bring no new well
	// though one is wanted, water can still be drawn at the old one and the
	// field beside it still grows faster; then a fought fire with idea_chance
	// 1000 brings the idea back and a well is begun. The same with `people` 0.
	// Saved right before the death goes on the same; replay is OK.
	killLeg := func(t *testing.T, people int) {
		t.Helper()
		w := prepared(t)
		if people == 0 {
			w.Rules().Set("people", 0)
		}
		if got := w.daySnapshot(w.tick / DayTicks).Knowers; got != 1 {
			t.Errorf("the metrics row holds %d knowers, want 1", got)
		}
		if have := haveOf(w); have != 1 || w.Survivors()/w.Rule("well_people") <= 1 {
			t.Fatalf("the village has %d wells and %d people, want one well and more than one wanted", have, w.Survivors())
		}
		kill(w, 0)
		w.Tick()
		line := fmt.Sprintf("%s was the last who knew how to build a well.", w.villagers[0].Name)
		if n := countLines(w, line); n != 1 {
			t.Errorf("the last-knower line came %d times, want 1", n)
		}
		if got := w.daySnapshot(w.tick / DayTicks).Knowers; got != 0 {
			t.Errorf("the metrics row holds %d knowers after the death, want 0", got)
		}
		// 60 days bring no new well though one is wanted: 40 people want two,
		// one stands, and nobody living knows.
		for n := 0; n < 60*DayTicks; n++ {
			w.Tick()
		}
		if haveOf(w) != 1 {
			t.Errorf("60 days after the last knower died %d wells stand or are begun, want 1", haveOf(w))
		}
		if w.allowed("well") {
			t.Error("a well may still be begun though nobody lives who knows")
		}
		// Water can still be drawn at the old one: a fire is fought with the
		// well's water alone (the hamlet's meadow holds no shore).
		if err := w.AdminFire(-1); err != nil {
			t.Fatalf("AdminFire: %v", err)
		}
		drawn := false
		for n := 0; n < 400 && w.fire != nil && !drawn; n++ {
			w.Tick()
			for i := range w.villagers {
				if w.villagers[i].bucket || w.villagers[i].poured > 0 {
					drawn = true
				}
			}
		}
		clearFire(w)
		if !drawn {
			t.Error("no water was drawn at the old well after the last knower died")
		}
		// The field beside it still grows faster.
		var wx, wy = -1, -1
		for _, b := range w.buildings {
			if b.Kind == "well" && b.Done {
				wx, wy = b.X, b.Y
			}
		}
		w.field = append(w.field,
			FieldTile{X: wx + 1, Y: wy + 3, Planted: true},
			FieldTile{X: 70, Y: 70, Planted: true})
		near, far := len(w.field)-2, len(w.field)-1
		for n := 0; n < 200; n++ {
			w.Tick()
		}
		if w.field[near].Growth <= w.field[far].Growth {
			t.Errorf("the field beside the well grew %d, the other %d", w.field[near].Growth, w.field[far].Growth)
		}
		// A fought fire with idea_chance 1000 brings the idea back and a well
		// is begun.
		w.Rules().Set("idea_chance", 1000)
		fightEnd(t, w, 5)
		if !w.knowsWell(5) {
			t.Fatalf("with people %d the idea did not come back: %v", people, knowers(w))
		}
		begun := false
		for n := 0; n < 8000 && !begun; n++ {
			w.Tick()
			for _, b := range w.buildings {
				if b.Kind == "well" && !b.Done {
					begun = true
				}
			}
		}
		if !begun {
			t.Error("no new well is begun though the idea came back")
		}
	}
	killLeg(t, 20)
	killLeg(t, 0) // the same with `people` 0

	// Saved right before the death goes on the same.
	{
		w := prepared(t)
		doc := w.Snapshot()
		loaded, err := LoadSave(doc)
		if err != nil {
			t.Fatalf("LoadSave: %v", err)
		}
		loaded.SetBrain(always("builder")) // the brain is not part of the save
		kill(w, 0)
		kill(loaded, 0)
		for n := 0; n < 100; n++ {
			w.Tick()
			loaded.Tick()
			if w.StateHash() != loaded.StateHash() {
				t.Fatalf("tick %d: the world saved right before the death went another way", n)
			}
		}
	}

	// Replay is OK, windowed as an autosave is.
	w := prepared(t)
	w.TrimLogs(w.CurrentTick())
	for n := 0; n < 10; n++ {
		w.Tick()
	}
	if r := ReplaySave(w.Snapshot()); !r.OK {
		t.Errorf("a world with a knower does not replay: tick %d %v", r.DifferTick, r.Err)
	}
}
