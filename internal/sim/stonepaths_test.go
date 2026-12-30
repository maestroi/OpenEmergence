package sim

import "testing"

// stoneMeadow is a stone village (stage 1) with nothing wanted: a store, a
// house, plenty of food and bushes, and one builder.
func stoneMeadow(t *testing.T) *World {
	t.Helper()
	w := meadow(t)
	w.stage = 1
	w.SetRule("evolve", 1)
	w.SetRule("stone_paths", 1)
	w.SetRule("stone_work", 3)
	w.SetRule("stone_reserve", 10)
	w.SetRule("stone_workers", 2)
	w.buildings = append(w.buildings, Building{Kind: "house", X: 20, Y: 20, Done: true})
	w.villagers[0].Home = 1
	w.villagers[0].shift.Do = "builder"
	for k := 0; k < 20; k++ {
		addBush(w, 5+k, 5)
	}
	w.village = Village{Food: 500, Wood: 500, Stone: 100}
	if got := w.lacks(); got != "" {
		t.Fatalf("stone meadow wants %s, want nothing", got)
	}
	return w
}

func TestStonePathPavesAndDiscovers(t *testing.T) {
	w := stoneMeadow(t)
	tile := 10*MapSize + 20
	w.wear = map[int]int{tile: w.Rule("path_steps") + 5}
	v := &w.villagers[0]
	v.X, v.Y, v.CarryStone = 20, 10, 3
	for k := 0; k < 3; k++ {
		if act := w.stoneWork(0); act != "stone" {
			t.Fatalf("tick %d: act %q, want stone", k, act)
		}
	}
	if !w.stonePaths[tile] || v.CarryStone != 0 {
		t.Fatalf("stonePaths=%v carry=%d, want paved and stone spent", w.stonePaths, v.CarryStone)
	}
	found := false
	for _, d := range w.Discoveries() {
		if d.Key == "stone_paths" && d.Found && d.Day == 1 {
			found = true
		}
	}
	if !found {
		t.Error("first stone path did not find the discovery on day 1")
	}
	// A stone path does not fade.
	w.fadePaths()
	if !w.stonePaths[tile] {
		t.Error("stone path faded")
	}
	// A building placed on it takes the stone with it.
	w.clearStoneUnder(Building{Kind: "house", X: 20, Y: 10})
	if w.stonePaths[tile] {
		t.Error("stone path survived under a building")
	}
}

func TestStonePathAnyAdultStarts(t *testing.T) {
	// Paving is last-resort work, not a builder/hauler shift: a fisher
	// with stone in hand paves, or it would only run while building
	// work exists — exactly when stoneWanted gates it off.
	w := stoneMeadow(t)
	tile := 10*MapSize + 20
	w.wear = map[int]int{tile: w.Rule("path_steps") + 5}
	v := &w.villagers[0]
	v.X, v.Y, v.CarryStone = 20, 10, 1
	v.shift.Do = "fisher"
	if act := w.stoneWork(0); act != "stone" {
		t.Fatalf("fisher with stone: act %q, want stone", act)
	}
}

func TestStonePathGates(t *testing.T) {
	setup := func() *World {
		w := stoneMeadow(t)
		w.wear = map[int]int{10*MapSize + 20: w.Rule("path_steps") + 5}
		v := &w.villagers[0]
		v.X, v.Y, v.CarryStone = 20, 10, 1
		return w
	}
	w := setup()
	w.village.Food = 0
	if w.stoneWork(0) != "" {
		t.Error("stone work with food short")
	}
	w = setup()
	w.village.Stone = w.Rule("stone_reserve")
	v := &w.villagers[0]
	v.CarryStone = 0
	if w.stoneWork(0) != "" {
		t.Error("stone work at the reserve")
	}
	w = setup()
	w.buildings = append(w.buildings, Building{Kind: "house", X: 40, Y: 40}) // open site
	if w.stoneWork(0) != "" {
		t.Error("stone work while a site is open")
	}
	w = setup()
	w.SetRule("stone_paths", 0)
	if w.stoneWork(0) != "" || w.StonePaths() != nil {
		t.Error("stone work with the rule off")
	}
}

func TestStonePathFaster(t *testing.T) {
	w := stoneMeadow(t)
	// Worn path row: 24 squares take 24*100/path_speed ticks.
	w.wear = map[int]int{}
	for x := 11; x <= 34; x++ {
		w.wear[10*MapSize+x] = w.Rule("path_steps")
	}
	walk := func() int {
		v := &w.villagers[0]
		v.X, v.Y, v.stride = 10, 10, 0
		n := 0
		for v.path = w.pathTo(10, 10, 34, 10); len(v.path) > 0; n++ {
			w.walk(0)
			if n > 100 {
				t.Fatal("walk never ends")
			}
		}
		return n
	}
	worn := walk()
	w.stonePaths = map[int]bool{}
	for x := 11; x <= 34; x++ {
		w.stonePaths[10*MapSize+x] = true
	}
	if got := walk(); got >= worn {
		t.Errorf("stone row took %d ticks, worn took %d, want fewer", got, worn)
	}
	// The search knows too: a detour over stone beats a worn row.
	_, cost, _ := w.search([]int{10*MapSize + 10}, nil)
	if cost[10*MapSize+34] >= int32(24*100) {
		t.Errorf("search cost over stone %d, want under %d", cost[10*MapSize+34], 24*100)
	}
}

func TestStonePathSaveLoadHash(t *testing.T) {
	w := stoneMeadow(t)
	tile := 10*MapSize + 20
	w.wear = map[int]int{tile: w.Rule("path_steps") + 5}
	w.stonePaths = map[int]bool{tile: true}
	w.stoneBank = map[int]int{10*MapSize + 21: 1}
	before := w.StateHash()
	back, err := LoadSave(w.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	if got := back.StonePaths(); len(got) != 1 || got[0] != tile {
		t.Fatalf("loaded stone paths %v, want [%d]", got, tile)
	}
	if back.StateHash() != before {
		t.Errorf("hash after load %d, want %d", back.StateHash(), before)
	}
}
