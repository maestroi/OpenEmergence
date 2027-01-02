package sim

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// hamlet is the meadow with n people, a house for every five of them in a row
// north of the store, food for days and everybody a builder. It is a stone
// village when stage is 1.
func hamlet(t *testing.T, n, stage int) *World {
	t.Helper()
	w := meadow(t)
	full := NewWorld(1)
	w.villagers = full.villagers[:n]
	for i := range w.villagers {
		if i%5 == 0 {
			w.buildings = append(w.buildings, Building{Kind: "house", X: 20 + 4*(i/5), Y: 24, Done: true, Work: 12})
		}
		v := &w.villagers[i]
		v.X, v.Y, v.Home, v.Hunger, v.Energy, v.Carry = 30, 32, len(w.buildings)-1, 0, 100, 0
	}
	w.rules.Set("harvest_food", 10) // food is no reason to build now
	w.rules.Set("winter_days", 0)   // nor is the winter
	w.rules.Set("hunger_per_tick", 0)
	w.rules.Set("day_talk", 0)   // nor does anybody stop to talk
	w.rules.Set("house_beds", 7) // three places are free in every house
	for x := 8; x < 18; x++ {
		w.field = append(w.field, FieldTile{X: x, Y: 50}, FieldTile{X: x, Y: 51})
	}
	w.buildings = append(w.buildings, Building{Kind: "storehouse", X: 36, Y: 30, Done: true, Work: 20})
	w.village = Village{Food: 200, Wood: 100, Stone: 100}
	w.stage = stage
	w.SetBrain(always("builder"))
	return w
}

// until plays until done says so, at most days days, and after every tick looks
// for whatever the village must never do.
func until(t *testing.T, w *World, days int, what string, done func() bool) {
	t.Helper()
	guard := NewGuard(w)
	for i := 0; i < days*DayTicks; i++ {
		if done() {
			return
		}
		w.Tick()
		if bad := guard.Check(); bad != "" {
			t.Fatalf("tick %d: %s", w.tick, bad)
		}
	}
	if !done() {
		t.Fatalf("not within %d days: %s", days, what)
	}
}

func said(w *World, text string) bool {
	return slices.ContainsFunc(w.feed, func(e Event) bool { return strings.Contains(e.Reason, text) })
}

func TestEvolveRules(t *testing.T) {
	w := NewWorld(1)
	if w.Rule("rebuild") != 0 { // its proof failed on 64 maps
		t.Error("a new world moves buildings by itself")
	}
	for _, name := range []string{"rebuild"} {
		if err := w.SetRule(name, 2); err == nil || !strings.Contains(err.Error(), "outside") {
			t.Errorf("%s = 2: %v, want it refused as out of range", name, err)
		}
	}
}

func TestEvolveStage(t *testing.T) {
	w := hamlet(t, 20, 0)
	if name, next, missing := w.Stage(); name != "wooden camp" || next != "stone village" || len(missing) == 0 {
		t.Fatalf("a new village is a %q on its way to a %q, missing %q", name, next, missing)
	}
	need := stages[1]
	w.SetRule("quiet_places", 0) // or a shy village needs fewer people
	w.villagers = nil
	for len(w.villagers) < need.people {
		w.villagers = append(w.villagers, Villager{ID: len(w.villagers), Name: string(rune('a' + len(w.villagers))), Health: 100, Home: 1})
	}
	w.village = Village{Food: 10 * need.people, Wood: need.wood, Stone: need.stone}
	w.initRelations()
	if _, _, missing := w.Stage(); len(missing) > 0 {
		t.Fatalf("everything is there, but it misses %q", missing)
	}
	for what, spoil := range map[string]func(){
		"people": func() { w.villagers[0].Dead = true },
		"home":   func() { w.villagers[0].Home = -1 },
		"food":   func() { w.village.Food = 0 },
		"wood":   func() { w.village.Wood-- },
		"stone":  func() { w.village.Stone-- },
	} {
		v, stock := w.villagers[0], w.village
		spoil()
		if _, _, missing := w.Stage(); len(missing) != 1 || !strings.Contains(missing[0], what) {
			t.Errorf("without the %s it misses %q", what, missing)
		}
		if w.grow(); w.stage != 0 {
			t.Fatalf("a stone village without the %s", what)
		}
		w.villagers[0], w.village = v, stock
	}
	if w.grow(); w.stage != 1 || !said(w, "stone village") {
		t.Fatalf("stage %d, or the feed does not say it", w.stage)
	}
	w.village, w.villagers = Village{}, w.villagers[:3]
	if w.grow(); w.stage != 1 {
		t.Error("the village fell back a stage")
	}
}

func TestEvolveUpgrade(t *testing.T) {
	w := townHamlet(t, 30, 0) // with fewer than half its people a village upgrades nothing
	if why := w.AdminUpgrade(1); why == nil || !strings.Contains(why.Error(), "wooden camp") {
		t.Errorf("a camp builds in stone: %v", why)
	}
	w.stage = 1
	w.SetRule("rebuild", 0)
	doors, room, hold, wood, stone := w.Doors(1), w.room(1), w.VillageCapacity(), w.village.Wood, w.village.Stone
	w.village.Stone = 0
	if why := w.AdminUpgrade(1); why == nil || !strings.Contains(why.Error(), "stone") {
		t.Errorf("an upgrade without stone: %v", why)
	}
	w.village.Stone = stone
	if err := w.AdminUpgrade(1); err != nil {
		t.Fatal(err)
	}
	if err := w.AdminUpgrade(1); err == nil {
		t.Error("upgraded twice at once")
	}
	if b := w.buildings[1]; !b.Done || b.Level != 0 || w.livesIn(1) != 5 || b.StoneNeed == 0 {
		t.Errorf("a house that is upgraded stays in use: %+v", b)
	}
	up := stages[1].upgrades["house"]
	until(t, w, 5, "a stone house", func() bool { return w.buildings[1].Level == 1 })
	b := w.buildings[1]
	if b.X != 20 || b.Y != 24 || !slices.Equal(doors, w.Doors(1)) || b.Task != "" {
		t.Errorf("the stone house is another building: %+v", b)
	}
	if w.room(1) != 10 || w.room(1) <= room || w.Name(1) != "stone house" {
		t.Errorf("%s for %d people of one family, was for %d", w.Name(1), w.room(1), room)
	}
	if w.village.Wood > wood-up.wood || w.village.Stone > stone-up.stone {
		t.Errorf("wood %d and stone %d left of %d and %d", w.village.Wood, w.village.Stone, wood, stone)
	}
	w.villagers[0].Energy, w.villagers[0].Sleeping, w.tick = 10, true, 0
	w.villagers[5].Energy, w.villagers[5].Sleeping = 10, true // lives in a wooden one
	if w.Tick(); w.villagers[0].Energy <= w.villagers[5].Energy {
		t.Errorf("energy %d after a tick in a stone house, %d in a wooden one", w.villagers[0].Energy, w.villagers[5].Energy)
	}
	store := 5
	w.village.Wood, w.village.Stone = 100, 100
	if err := w.AdminUpgrade(store); err != nil {
		t.Fatal(err)
	}
	until(t, w, 5, "a big storehouse", func() bool { return w.buildings[store].Level == 1 })
	if w.VillageCapacity() <= hold || w.Name(store) != "big storehouse" {
		t.Errorf("a %s: the stores hold %d, held %d", w.Name(store), w.VillageCapacity(), hold)
	}
	if err := w.AdminUpgrade(store); err == nil {
		t.Error("there is nothing after a big storehouse yet")
	}
}

// The village upgrades by itself: first the building most people use.
func TestEvolveUpgradesByItself(t *testing.T) {
	w := townHamlet(t, 30, 1)
	w.SetRule("rebuild", 0)
	w.SetRule("disasters", 0)
	w.village.Wood, w.village.Stone = 220, 220
	w.buildings = append(w.buildings, Building{Kind: "storehouse", X: 30, Y: 36, Done: true}) // 30 people want three
	coops(w)
	w.villagers[5].Home = 3 // six in the third house
	until(t, w, 120, "everything in stone", func() bool {
		if w.buildings[2].Level > w.buildings[3].Level && w.buildings[2].Kind == "house" {
			t.Fatal("the house with four people came before the one with six")
		}
		return !slices.ContainsFunc(w.buildings, func(b Building) bool { return b.Level == 0 && b.Kind != "henhouse" && b.Kind != "farm_plot" })
	})
	hungry := hamlet(t, 15, 1)
	hungry.village.Food = 5
	hungry.SetBrain(always("none"))
	if ticks(hungry, 5*DayTicks); len(hungry.openSites()) > 0 {
		t.Error("an upgrade during a food shortage")
	}
}

// Beds that are missing come from an upgrade, not from one more wooden house,
// also while a building moves.
func TestEvolveUpgradeBeforeANewHouse(t *testing.T) {
	w := farHouse(t)
	until(t, w, 2, "a move", func() bool { return w.move != nil })
	w.buildings[1].Level = 0
	w.rules.Set("house_beds", 3) // four places, and four people are left in it
	// Take the whole household outside, not one member: a house
	// that fits the household reunited is a fitting house. The
	// stone houses hold five singles each, full at the shared cap
	// of five, so the household has no fitting house.
	w.rules.Set("stone_house_shared", 5)
	for _, group := range w.homeGroups() {
		if slices.Contains(group, 0) {
			for _, i := range group {
				w.villagers[i].Home = -1
			}
		}
	}
	if w.lacks() == "house" {
		t.Error("the village wants a new house")
	}
	w.tick = 2*DayTicks + planAt
	if w.evolve(); w.buildings[1].Task != "upgrade" {
		t.Errorf("no upgrade while a building moves: %+v", w.buildings)
	}
	w.village.Stone = 0
	w.buildings[1].Task = ""
	if w.lacks() != "house" {
		t.Errorf("without stone for an upgrade the village lacks %q, want a house", w.lacks())
	}
}

// An upgrade that fits nobody is not a reason to wait: a household
// whose house burned sleeps outside while every other house is
// full, and upgrading a full house to stone gives it room for one
// family, not for this household beside the people who live there.
// The village builds a new house instead.
func TestEvolveHouseUpgradeMustFitTheHomeless(t *testing.T) {
	w := hamlet(t, 30, 1)
	w.rules.Set("house_beds", 4) // five places, and five people live in each house
	for x := 8; x < 18; x++ {    // more field: food is no reason to build now
		w.field = append(w.field, FieldTile{X: x, Y: 52}, FieldTile{X: x, Y: 53})
	}
	w.SetRule("rebuild", 0)
	// Villagers 0 and 1 a couple, 2, 3 and 4 their children: one
	// household of five, all of the house's people.
	w.villagers[0].shift.Partner, w.villagers[1].shift.Partner = 2, 1
	for _, i := range []int{2, 3, 4} {
		w.villagers[i].shift.Parents = [2]int{1, 2}
	}
	// Their house burns: a ruin, and the household outside.
	w.buildings[1].Task, w.buildings[1].Done = "ruin", false // their house, after the storehouse
	for _, i := range []int{0, 1, 2, 3, 4} {
		w.villagers[i].Home = -1
	}
	if !w.homesShort() {
		t.Fatal("the household with no fitting house is not short of homes")
	}
	if i := w.houseUpgradeForHomeless(); i >= 0 {
		t.Errorf("house %d upgraded would house them beside five people: %+v", i, w.buildings[i])
	}
	if w.lacks() != "house" {
		t.Errorf("lacks %q, want a house", w.lacks())
	}
	w.tick = 2*DayTicks + planAt
	w.evolve()
	if slices.ContainsFunc(w.buildings, func(b Building) bool { return b.Task == "upgrade" }) {
		t.Errorf("an upgrade that fits nobody: %+v", w.buildings)
	}
}

// Work on what stands never keeps a new building from its site.
func TestEvolveTasksLeaveRoomForSites(t *testing.T) {
	w := hamlet(t, 15, 1)
	for i := 1; i <= 2; i++ {
		if err := w.AdminUpgrade(i); err != nil {
			t.Fatal(err)
		}
	}
	x, y := w.bestSpot("farm_plot")
	if why := w.proposeReason("farm_plot", x, y); why != "" {
		t.Errorf("a farm plot beside two upgrades: %s", why)
	}
}

func TestEvolveDemolish(t *testing.T) {
	w := hamlet(t, 10, 0)
	w.SetRule("rebuild", 0)
	w.buildings = append(w.buildings, Building{Kind: "house", X: 24, Y: 36, Done: true})
	wood, stone := w.village.Wood, w.village.Stone
	refuse := func(i int, want string) {
		t.Helper()
		before, _ := json.Marshal(w.Snapshot())
		if err := w.AdminDemolish(i); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("demolishing the %s: %v, want %q", w.Name(i), err, want)
		}
		if after, _ := json.Marshal(w.Snapshot()); string(before) != string(after) {
			t.Error("a refusal changes something")
		}
	}
	w.village.Food = 550
	refuse(0, "goods")
	w.village.Food = 200
	w.buildings[3].Done = false
	refuse(0, "last storehouse")
	w.buildings[3].Done = true
	w.buildings[4].Done = false
	refuse(1, "no other place")
	refuse(4, "not finished")
	w.buildings[4].Done = true
	refuse(99, "no building")
	if err := w.AdminDemolish(1); err != nil {
		t.Fatal(err)
	}
	for i := range w.villagers {
		if h := w.villagers[i].Home; h < 0 || h == 1 || w.livesIn(h) > w.room(h) {
			t.Errorf("%s now lives in building %d", w.villagers[i].Name, h)
		}
	}
	until(t, w, 5, "the house is gone", func() bool { return len(w.buildings) == 4 })
	if got := w.village; got.Wood != wood+5 || got.Stone != stone+2 {
		t.Errorf("wood %d and stone %d came back, want half: 5 and 2", got.Wood-wood, got.Stone-stone)
	}
	if !w.clearFootprint("house", 20, 24) {
		t.Error("the squares are not free again")
	}
	w.SetRule("shifts", 0)
	refuse(1, "shifts")
}

// A store that is the only one on this side of the water is not taken down.
func TestEvolveDemolishStrandsNobody(t *testing.T) {
	w := hamlet(t, 5, 0)
	for y := 0; y < MapSize; y++ {
		w.tiles[y*MapSize+34] = Water
	}
	w.village = Village{Food: 100}
	if err := w.AdminDemolish(0); err == nil || !strings.Contains(err.Error(), "reach") {
		t.Errorf("the only store in reach: %v", err)
	}
}

// Fields come and go with their farm plot.
func TestEvolveDemolishFarmPlot(t *testing.T) {
	w := hamlet(t, 5, 0)
	was := len(w.field)
	w.buildings = append(w.buildings, Building{Kind: "farm_plot", X: 40, Y: 40, Done: true, Sized: true})
	w.addPlotTiles(3)
	if err := w.AdminDemolish(3); err != nil {
		t.Fatal(err)
	}
	until(t, w, 5, "the plot is gone", func() bool { return len(w.buildings) == 3 })
	if len(w.field) != was {
		t.Errorf("%d field squares, %d before the plot", len(w.field), was)
	}
	w.buildings = append(w.buildings, Building{Kind: "farm_plot", X: 40, Y: 40, Done: true, Sized: true})
	w.addPlotTiles(3)
	for food := 1; food == 1 || w.lacks() == "farm_plot"; food++ { // just enough with the plot
		w.rules.Set("harvest_food", food)
	}
	if err := w.AdminDemolish(3); err == nil || !strings.Contains(err.Error(), "food") {
		t.Errorf("the village needs these fields: %v", err)
	}
}

// Every place that keeps the index of a building follows it.
func TestEvolveRemovalShiftsIndexes(t *testing.T) {
	w := hamlet(t, 15, 0) // store, three houses, store
	w.birthCooldown = map[int]int{1: 11, 3: 33}
	w.villagers[1].workKind, w.villagers[1].workTile = "build", 4
	w.villagers[2].workKind, w.villagers[2].workTile = "build", 1
	w.villagers[3].workKind, w.villagers[3].workTile = "chop", 4 // a tree, not a building
	w.villagers[4].Dead = true
	w.move = &Move{Old: 2, New: 4}
	names := map[string]Building{}
	for i, v := range w.villagers {
		names[v.Name] = w.buildings[w.villagers[i].Home]
	}
	w.removeBuilding(1)
	for i, v := range w.villagers {
		was := names[v.Name]
		if was.X == 20 {
			if v.Home != -1 {
				t.Errorf("%s lives in %d, but the house is gone", v.Name, v.Home)
			}
		} else if !reflect.DeepEqual(w.buildings[w.villagers[i].Home], was) {
			t.Errorf("%s moved from %+v to %+v", v.Name, was, w.buildings[v.Home])
		}
	}
	if len(w.birthCooldown) != 1 || w.birthCooldown[2] != 33 {
		t.Errorf("cooldowns %v, want house 3 at 2", w.birthCooldown)
	}
	if w.villagers[1].workTile != 3 || w.villagers[2].workKind != "" || w.villagers[3].workTile != 4 {
		t.Errorf("work at %d, %q and %d", w.villagers[1].workTile, w.villagers[2].workKind, w.villagers[3].workTile)
	}
	if *w.move != (Move{Old: 1, New: 3}) {
		t.Errorf("the move is %+v", *w.move)
	}
}

// farHouse is a hamlet whose third house stands far from everything. All the
// others came to stand where they do a moment ago, so only that one may move.
func farHouse(t *testing.T) *World {
	w := townHamlet(t, 30, 1)
	w.SetRule("rebuild", 1)
	w.buildings = append(w.buildings, Building{Kind: "storehouse", X: 30, Y: 36, Done: true}) // 30 people want three
	coops(w)
	w.tick = 2
	for i := range w.buildings {
		if w.buildings[i].Moved = 1; w.buildings[i].Kind != "henhouse" {
			w.buildings[i].Level = 1
		}
	}
	w.buildings[3].Moved = 0
	w.buildings[3].X, w.buildings[3].Y = 10, 30
	return w
}

func TestEvolveMoves(t *testing.T) {
	w := farHouse(t)
	who := []string{}
	for _, v := range w.villagers {
		if v.Home == 3 {
			who = append(who, v.Name)
		}
	}
	var at int
	until(t, w, 40, "the far house stands near the store", func() bool {
		if m := w.move; m != nil && w.buildings[m.New].Done && w.buildings[m.Old].Done {
			t.Fatal("the new house is finished and the old one still in use")
		}
		near := 0
		for _, b := range w.buildings {
			if b.X == 10 && b.Task == "" {
				near++
			}
		}
		if near == 0 && at == 0 {
			at = w.tick
			for _, v := range w.villagers {
				if h := w.buildings[v.Home]; slices.Contains(who, v.Name) && (h.Moved != w.tick || !h.Done || h.Level != 1) {
					t.Errorf("%s lives in %+v, want the new house as good as the old one", v.Name, h)
				}
			}
		}
		return near == 0 && !slices.ContainsFunc(w.buildings, func(b Building) bool { return b.X == 10 })
	})
	if !said(w, "closer") {
		t.Error("the feed does not say why the house moved")
	}
	// it stays put for 30 days, also when the store goes away from it
	i := slices.IndexFunc(w.buildings, func(b Building) bool { return b.Moved > 1 })
	w.buildings[i].X, w.buildings[i].Y = 10, 30
	since := w.buildings[i].Moved
	w.village = Village{Food: 200, Wood: 100, Stone: 100}
	for _, days := range []int{1, 15, 29} {
		w.tick = since + days*DayTicks
		if w.moveOne(); w.move != nil && w.move.Old == i {
			t.Fatalf("moves again after %d days", days)
		}
		w.move = nil
	}
	w.tick = since + 30*DayTicks
	if w.moveOne(); w.move == nil || w.move.Old != i {
		t.Errorf("30 days later it may move again, but the move is %+v", w.move)
	}
}

func TestEvolveMovesOnlyWhenItPays(t *testing.T) {
	plan := func(w *World) { // three days, or until something moves
		for i := 0; i < 3*DayTicks && w.move == nil; i++ {
			w.Tick()
		}
	}
	w := farHouse(t)
	if plan(w); w.move == nil || w.move.Old != 3 {
		t.Fatal("the far house does not move, so the rest shows nothing")
	}
	still := func(what string, change func(w *World)) {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			w := farHouse(t)
			change(w)
			if plan(w); w.move != nil {
				t.Fatalf("moves %+v", w.buildings[w.move.Old])
			}
		})
	}
	still("rebuild 0", func(w *World) { w.SetRule("rebuild", 0) })
	still("shifts 0", func(w *World) { w.SetRule("shifts", 0) })
	still("a food shortage", func(w *World) { w.village.Food = 10; w.rules.Set("harvest_food", 1); w.SetBrain(always("none")) })
	// A house with nobody in it does not move. This one is asked
	// directly: households() would house the people moved out of
	// house 3 in the empty house again, which is right — the move
	// decision itself is what is under test here.
	t.Run("nobody lives there", func(t *testing.T) {
		t.Parallel()
		w := farHouse(t)
		for i := range w.villagers {
			if v := &w.villagers[i]; v.Home == 3 {
				v.Home = 1 + i%2
			}
		}
		if w.moveOne(); w.move != nil && w.move.Old == 3 {
			t.Fatalf("moves %+v", w.buildings[w.move.Old])
		}
	})
	spot := func(w *World) (int, int) { // the best one, once the farm of the first morning stands
		w.SetRule("rebuild", 0)
		for range DayTicks {
			w.Tick()
		}
		w.SetRule("rebuild", 1)
		return w.bestSpot("house")
	}
	still("one step nearer", func(w *World) {
		x, y := spot(w)
		w.buildings[3].X, w.buildings[3].Y = x, y
	})
	still("one step nearer for everybody", func(w *World) {
		x, y := spot(w)
		for i := range w.buildings {
			w.buildings[i].Moved = 1
		}
		w.buildings[3].X, w.buildings[3].Y, w.buildings[3].Moved = x-1, y, 0
	})
	still("no material", func(w *World) { w.village.Wood = 0 })
}

// A workshop as big as a house needs the spot of a house.
func TestEvolveMakesRoom(t *testing.T) {
	wasSpec := sizedSpecs["workshop"]
	sizedSpecs["workshop"] = buildingSpec{6, 2, 10, 2, 2}
	was := stages
	stages = slices.Clone(stages)
	stages[1].builds = []wish{{kind: "workshop", want: 1, over: []string{"house"}}} // and no henhouse
	t.Cleanup(func() {
		sizedSpecs["workshop"] = wasSpec
		stages = was
	})

	// Bushes everywhere, but for the two houses, one free spot far from the
	// stores and the squares around them. Nothing can be built on a bush.
	island := func() *World {
		w := hamlet(t, 10, 1)
		w.SetRule("rebuild", 1)
		w.SetRule("pit_at", 0) // so that lacks() reaches the wish and not the pit's case
		for i := range w.buildings {
			w.buildings[i].Level = 1
		}
		w.buildings[1].X, w.buildings[1].Y, w.buildings[2].X, w.buildings[2].Y = 28, 25, 34, 25
		for i := range w.tiles {
			x, y := i%MapSize, i/MapSize
			free := false
			for _, at := range [][2]int{{21, 26}, {28, 25}, {34, 25}} {
				free = free || x >= at[0]-1 && x < at[0]+3 && y >= at[1]-1 && y < at[1]+3
			}
			if !free {
				w.bushAt[i] = len(w.bushes)
				w.bushes = append(w.bushes, Bush{X: x, Y: y})
			}
		}
		return w
	}
	w := island()
	if w.lacks() != "workshop" {
		t.Fatalf("the village lacks %q, want the workshop", w.lacks())
	}
	until(t, w, 40, "a workshop", func() bool {
		return slices.ContainsFunc(w.buildings, func(b Building) bool { return b.Kind == "workshop" && b.Done })
	})
	at := func(x, y int) string {
		for _, b := range w.buildings {
			if b.covers(x, y) {
				return b.Kind
			}
		}
		return ""
	}
	if at(21, 26) != "house" || at(28, 25) != "workshop" && at(34, 25) != "workshop" || len(w.buildings) != 5 {
		t.Errorf("the workshop is not where a house was: %+v", w.buildings)
	}
	off := island()
	off.SetRule("rebuild", 0)
	if until(t, off, 40, "a workshop", func() bool { return len(off.buildings) == 5 }); off.move != nil || off.buildings[4].X != 21 {
		t.Errorf("rebuild 0 cleared a spot: %+v", off.buildings)
	}
	camp := island()
	camp.stage = 0
	if x, y := camp.bestSpot("workshop"); camp.proposeReason("workshop", x, y) == "" {
		t.Error("a camp may build a workshop")
	}
}

func TestEvolveInTheStateHash(t *testing.T) {
	w := hamlet(t, 10, 0)
	seen := map[uint64]string{}
	check := func(what string) {
		t.Helper()
		if h := w.StateHash(); seen[h] != "" {
			t.Errorf("%s: same state hash as %s", what, seen[h])
		} else {
			seen[h] = what
		}
	}
	steps := []struct {
		what string
		do   func()
	}{
		{"the start", func() {}},
		{"a stage", func() { w.stage = 1 }},
		{"a stone house", func() { w.buildings[1].Level = 1 }},
		{"a task", func() { w.buildings[2].Task = "upgrade" }},
		{"a moved building", func() { w.buildings[3].Moved = 7 }},
		{"a move", func() { w.move = &Move{Old: 1, New: 2} }},
		{"a move for something", func() { w.move.For = "x" }},
		{"the last upgrade", func() { w.upgraded = 5 }},
		{"rebuild", func() { w.SetRule("rebuild", 1-w.Rule("rebuild")) }},
	}
	for _, s := range steps {
		s.do()
		check(s.what)
	}
}

func TestEvolveRefusesABrokenSave(t *testing.T) {
	for what, spoil := range map[string]func(*SaveDoc){
		"a stage that does not exist": func(d *SaveDoc) { d.Stage = 99 },
		"a level that does not exist": func(d *SaveDoc) { d.Buildings[0].Level = 99 },
		"a hut in stone":              func(d *SaveDoc) { d.Buildings[0].Kind, d.Buildings[0].Level = "fishing_hut", 1 },
		"a task that does not exist":  func(d *SaveDoc) { d.Buildings[0].Task = "paint" },
		"a move of nothing":           func(d *SaveDoc) { d.Move = &Move{Old: 0, New: 9} },
	} {
		doc := hamlet(t, 5, 1).Snapshot()
		if spoil(&doc); doc.Move == nil {
			doc.Move = nil
		}
		if _, err := LoadSave(doc); err == nil {
			t.Errorf("%s loads", what)
		}
	}
}

// Saved in the middle of each kind of work, a village goes on as if it never was.
func TestEvolveSaveHalfway(t *testing.T) {
	mira := chooseFunc(func(v ChoiceView) Choice { // one builder, so that the work takes a while
		if v.Slot == "evening" {
			return Choice{Do: "work on"}
		} else if v.Name == "Mira" {
			return Choice{Do: "builder"}
		}
		return Choice{Do: "farmer"}
	})
	for what, start := range map[string]func(w *World) error{
		"upgrade":  func(w *World) error { w.buildings[1].Level = 0; return w.AdminUpgrade(1) },
		"demolish": func(w *World) error { return w.AdminDemolish(2) },
		"move":     func(w *World) error { return nil },
	} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			w := farHouse(t)
			w.SetBrain(mira)
			if what != "move" {
				w.SetRule("rebuild", 0)
			}
			if err := start(w); err != nil {
				t.Fatal(err)
			}
			saved := 0
			for i := 0; i < 40*DayTicks && saved < 4; i++ {
				w.Tick()
				if !slices.ContainsFunc(w.buildings, func(b Building) bool { return b.Task == what && b.Work > saved }) {
					continue
				}
				saved++
				b, _ := json.Marshal(w.Snapshot())
				var doc SaveDoc
				if err := json.Unmarshal(b, &doc); err != nil {
					t.Fatal(err)
				}
				half, err := LoadSave(doc)
				if err != nil {
					t.Fatal(err)
				}
				if half.StateHash() != w.StateHash() {
					t.Fatal("the loaded state is another one")
				}
				half.SetBrain(mira)
				for j, after := 0, 0; after < DayTicks; j++ { // until the work is done, and a day more
					if w.Tick(); !slices.ContainsFunc(w.buildings, func(b Building) bool { return b.Task != "" }) || j > 8*DayTicks {
						after++
					}
					if half.Tick(); half.StateHash() != w.StateHash() {
						t.Fatalf("the loaded world differs %d ticks after the save", j+1)
					}
				}
				if w, err = LoadSave(doc); err != nil { // and once more a little later
					t.Fatal(err)
				}
				w.SetBrain(mira)
			}
			if saved < 3 {
				t.Fatalf("saved only %d times while something was half done", saved)
			}
		})
	}
}
