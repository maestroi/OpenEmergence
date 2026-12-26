package sim

import (
	"fmt"
	"testing"
)

// TestNatureHens is goal-8 M4: the henhouse. buildingSpecs gets henhouse
// {14 wood, 2 stone, 18 work, 2x2} and the stone village's builds gets it with
// want 2; wished() and allowed() skip it without natureOn(), as for the
// workshop and the pit. A finished henhouse starts with 2 hens. Once a day, at
// the turn of the day and in the order of the buildings, each finished
// henhouse: with at least 1 day of food in store its hens eat
// Hens*hen_feed/10 food (rounded up), then lay Hens*hen_eggs eggs (at most 40
// lying), and every hen_days days one hen more up to hen_max. With too little
// in store nobody is fed, nothing is laid and one hen is slaughtered for
// hen_meat food into the store as far as there is room; a henhouse without
// hens gets 2 new ones with food for 3 days; the store never goes below 0.
// Foragers fetch lying eggs before berries (choiceView counts them with the
// berries). A taken-down henhouse is slaughtered first; a moved one keeps hens
// and eggs.

// henWorld is a prepared stone village with nature on and the hen numbers the
// test pins.
func henWorld(t *testing.T) *World {
	t.Helper()
	w := hamlet(t, 20, 1)
	for name, v := range map[string]int{"nature": 1, "hen_feed": 5, "hen_eggs": 1, "hen_days": 2, "hen_max": 4, "hen_meat": 2} {
		if err := w.SetRule(name, v); err != nil {
			t.Fatal(err)
		}
	}
	return w
}

// finishedHenhouses counts the finished henhouses and returns them.
func henHouses(w *World) []*Building {
	var out []*Building
	for i := range w.buildings {
		if w.buildings[i].Kind == "henhouse" && w.buildings[i].Done {
			out = append(out, &w.buildings[i])
		}
	}
	return out
}

func TestNatureHens(t *testing.T) {
	// --- the spec (GOAL "Henhouse": 2x2) and the cost ---
	{
		wood, stone, work, ok := BuildingSpec("henhouse")
		if !ok || wood != 14 || stone != 2 || work != 18 {
			t.Fatalf("henhouse spec %d/%d/%d (ok %v), want 14/2/18", wood, stone, work, ok)
		}
		if fw, fh, ok := BuildingSpan("henhouse"); !ok || fw != 2 || fh != 2 {
			t.Fatalf("henhouse footprint %dx%d (ok %v), want 2x2", fw, fh, ok)
		}
	}

	// --- with nature 0 nobody wants one and it cannot be proposed ---
	{
		w := hamlet(t, 20, 1)
		if err := w.SetRule("nature", 0); err != nil { // the world before the nature rule (goal-8 M5)
			t.Fatal(err)
		}
		if got := w.wished(); got == "henhouse" {
			t.Fatal("nature 0: wished() names a henhouse")
		}
		if w.allowed("henhouse") {
			t.Fatal("nature 0: allowed() allows a henhouse")
		}
		w.SetRule("nature", 1)
		x, y := w.firstBuildTile("henhouse")
		if x < 0 {
			t.Fatal("no henhouse tile offered with nature 1")
		}
		w.SetRule("nature", 0)
		if r := w.proposeReason("henhouse", x, y); r == "" {
			t.Fatal("nature 0: a henhouse proposal was accepted")
		}
	}

	// --- a prepared stone village wants and builds exactly two, and each
	// finished henhouse starts with 2 hens ---
	w := henWorld(t)
	if got := w.wished(); got != "henhouse" {
		t.Fatalf("wished() %q, want henhouse", got)
	}
	if !w.allowed("henhouse") {
		t.Fatal("a stone village with nature 1 does not allow a henhouse")
	}
	for n := 0; n < 2; n++ {
		x, y := w.firstBuildTile("henhouse")
		if x < 0 {
			t.Fatalf("no henhouse tile offered for the %d", n+1)
		}
		if !w.execute(0, Decision{Action: "propose", Target: fmt.Sprintf("henhouse,%d,%d", x, y), Source: "test"}) {
			t.Fatalf("propose henhouse %d refused: %s", n+1, w.proposeRefusal)
		}
	}
	sites := w.openSites()
	if len(sites) != 2 {
		t.Fatalf("want 2 open henhouse sites, got %d", len(sites))
	}
	for _, si := range sites {
		b := &w.buildings[si]
		if b.WoodNeed != 14 || b.StoneNeed != 2 {
			t.Fatalf("site needs wood %d stone %d, want 14 and 2", b.WoodNeed, b.StoneNeed)
		}
		a := adjTile(w, b.Y*w.size+b.X)
		if a < 0 {
			t.Fatal("no passable tile beside the henhouse site")
		}
		stand(w, a)
		v := &w.villagers[0]
		v.Carry, v.CarryWood, v.CarryStone, v.CarryFish = 0, 14, 2, 0
		if !decide(w, "deliver") {
			t.Fatal("deliver to the henhouse site was refused")
		}
		for k := 0; k < 18; k++ {
			if !decide(w, "build") {
				t.Fatalf("build %d: refused", k+1)
			}
		}
	}
	houses := henHouses(w)
	if len(houses) != 2 {
		t.Fatalf("%d finished henhouses stand, want exactly 2", len(houses))
	}
	for _, b := range houses {
		if b.Hens != 2 || b.Eggs != 0 {
			t.Fatalf("a finished henhouse starts with %d hens and %d eggs, want 2 and 0", b.Hens, b.Eggs)
		}
	}
	if got := w.wished(); got != "" {
		t.Fatalf("wished() %q after the two henhouses, want \"\"", got)
	}

	// --- the day's turn: hens eat, lay and multiply up to hen_max, and the
	// eggs lie at most 40 ---
	{
		w.village.Food = 500
		w.tick = DayTicks // d = 1: no multiply (hen_days 2)
		w.henDay()
		// each house eats ceil(2*5/10) = 1 and lays 2*1 = 2
		if got, want := w.village.Food, 498; got != want {
			t.Fatalf("the hens ate to %d food, want %d", got, want)
		}
		for _, b := range henHouses(w) {
			if b.Eggs != 2 || b.Hens != 2 {
				t.Fatalf("after a fed day: %d hens, %d eggs, want 2 and 2", b.Hens, b.Eggs)
			}
		}
		w.tick = 2 * DayTicks // d = 2: one hen more, up to hen_max 4
		w.henDay()
		if got, want := w.village.Food, 496; got != want {
			t.Fatalf("the hens ate to %d food, want %d", got, want)
		}
		for _, b := range henHouses(w) {
			if b.Hens != 3 || b.Eggs != 4 { // 3 hens lay, the hen came after
				t.Fatalf("after the multiply day: %d hens, %d eggs, want 3 and 4", b.Hens, b.Eggs)
			}
		}
		w.tick = 4 * DayTicks // d = 4: the last hen (max 4)
		w.henDay()
		for _, b := range henHouses(w) {
			if b.Hens != 4 {
				t.Fatalf("%d hens, want the max 4", b.Hens)
			}
		}
		for k := 0; k < 15; k++ { // 4 hens lay 4 a day: the 40 cap binds
			w.tick += DayTicks
			w.henDay()
		}
		for _, b := range henHouses(w) {
			if b.Eggs != 40 {
				t.Fatalf("%d eggs lie ready, want the cap 40", b.Eggs)
			}
			if b.Hens != 4 {
				t.Fatalf("%d hens over the max 4", b.Hens)
			}
		}

		// --- saved halfway it goes on the same ---
		doc := w.Snapshot()
		w2, err := LoadSave(doc)
		if err != nil {
			t.Fatalf("LoadSave: %v", err)
		}
		w.henDay()
		w2.henDay()
		for i := range houses {
			if w2.buildings[i].Hens != w.buildings[i].Hens || w2.buildings[i].Eggs != w.buildings[i].Eggs {
				t.Fatal("the loaded henhouse lost its hens or eggs")
			}
		}
		if w.village.Food != w2.village.Food {
			t.Fatalf("the loaded store holds %d food, the saved one %d", w2.village.Food, w.village.Food)
		}
		if w.StateHash() != w2.StateHash() {
			t.Fatal("the loaded world went another way")
		}
	}

	// --- with an empty store they are slaughtered one a day and come back
	// when there is plenty; the store never goes below 0 ---
	{
		for _, b := range henHouses(w) {
			b.Hens, b.Eggs = 4, 0
		}
		w.village.Food, w.village.Fish, w.village.Wood, w.village.Stone = 0, 0, 0, 0
		for day := 1; day <= 4; day++ {
			w.tick += DayTicks
			w.henDay()
			if got, want := w.village.Food, 4*day; got != want { // one hen a day per house, hen_meat 2, into the store
				t.Fatalf("the hungry day %d left %d food, want %d", day, got, want)
			}
			for _, b := range henHouses(w) {
				if b.Hens != 4-day || b.Eggs != 0 {
					t.Fatalf("the hungry day %d left %d hens and %d eggs, want %d and 0", day, b.Hens, b.Eggs, 4-day)
				}
			}
		}
		w.tick += DayTicks // no hens left and no food for 3 days: nothing comes
		w.henDay()
		if got := w.village.Food; got != 16 {
			t.Fatalf("the store went to %d food with no hens left, want 16", got)
		}
		w.village.Food = 500 // plenty again: 2 new hens, then they eat and lay
		w.tick += DayTicks
		w.henDay()
		for _, b := range henHouses(w) {
			if b.Hens != 2 {
				t.Fatalf("a henhouse without hens got %d new ones, want 2", b.Hens)
			}
		}
		w.tick += DayTicks
		w.henDay()
		if got, want := w.village.Food, 498; got != want {
			t.Fatalf("the new hens ate to %d food, want %d", got, want)
		}
		for _, b := range henHouses(w) {
			if b.Eggs != 2 {
				t.Fatalf("the new hens laid %d eggs, want 2", b.Eggs)
			}
		}
	}

	// --- a forager fetches lying eggs: 5 or more, or 1 with no berry ---
	{
		b := henHouses(w)[0]
		b.Eggs = 6
		w.bushes = nil // no bush holds berries
		v := &w.villagers[0]
		v.Carry, v.path = 0, nil
		door := w.doorTile(*b)
		v.X, v.Y = door%w.size, door/w.size
		if act := w.forage(0, 5, ""); act != "gather" || v.Carry != 1 || b.Eggs != 5 {
			t.Fatalf("the egg forage gave %q with carry %d and %d eggs left, want gather, 1 and 5", act, v.Carry, b.Eggs)
		}
		// the egg reaches the store through the haul
		w.village.Food = 0
		stand(w, 32*w.size+36) // the storehouse door (36,30)
		if act := w.haul(0); act != "deposit" || w.village.Food != 1 {
			t.Fatalf("the egg haul gave %q and %d food in store, want deposit and 1", act, w.village.Food)
		}
		// 1 egg and a berry in the world: no egg forage
		b.Eggs = 1
		v.Carry, v.path = 0, nil
		addBush(w, 5, 5)
		if act := w.forage(0, 5, ""); act == "gather" || b.Eggs != 1 {
			t.Fatalf("the forager took an egg with a berry around: %q, %d eggs left", act, b.Eggs)
		}
		w.bushes = nil // no bush has berries: the one egg is fetched
		v.Carry, v.path = 0, nil
		v.X, v.Y = door%w.size, door/w.size
		if act := w.forage(0, 5, ""); act != "gather" || v.Carry != 1 || b.Eggs != 0 {
			t.Fatalf("the lone egg was not fetched: %q, carry %d, %d left", act, v.Carry, b.Eggs)
		}
		// the eggs lie in choiceView with the berries
		b.Eggs = 7
		for _, o := range henHouses(w) {
			if o != b {
				o.Eggs = 0 // one house's eggs are counted here
			}
		}
		addBush(w, 6, 5) // 3 berries there
		if got, want := w.choiceView(0).Berries, 7+3; got != want {
			t.Fatalf("choiceView counts %d berries, want %d (the eggs with them)", got, want)
		}
	}

	// --- a taken-down henhouse is slaughtered first; a moved one keeps its
	// hens and eggs ---
	{
		w2 := henWorld(t)
		w2.village.Food, w2.village.Fish, w2.village.Wood, w2.village.Stone = 0, 0, 0, 0
		w2.village.Wood, w2.village.Stone = 100, 100
		x, y := w2.firstBuildTile("henhouse")
		if !w2.execute(0, Decision{Action: "propose", Target: fmt.Sprintf("henhouse,%d,%d", x, y), Source: "test"}) {
			t.Fatalf("propose refused: %s", w2.proposeRefusal)
		}
		si := w2.openSites()[0]
		b := &w2.buildings[si]
		b.Done, b.Hens, b.Eggs = true, 3, 4
		b.WoodNeed, b.StoneNeed = 0, 0 // it stood finished, materials spent
		w2.beginDemolish(si)
		for k := 0; k < 18; k++ {
			gone := true
			for i := range w2.buildings {
				if w2.buildings[i].Kind == "henhouse" {
					gone = false
					b = &w2.buildings[i]
					break
				}
			}
			if gone {
				break // taken down
			}
			stand(w2, adjTile(w2, b.Y*w2.size+b.X))
			w2.villagers[0].CarryWood, w2.villagers[0].CarryStone = 0, 0
			if !decide(w2, "build") {
				t.Fatalf("demolish %d: refused", k+1)
			}
		}
		// 3 hens slaughtered for hen_meat 2 each, into the empty store
		if got, want := w2.village.Food, 6; got != want {
			t.Fatalf("the taken-down henhouse gave %d food, want %d", got, want)
		}
	}
}
