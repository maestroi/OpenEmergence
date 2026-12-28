package sim

import (
	"fmt"
	"testing"
)

// TestBuildings pins goal-4 M1c (GOAL.md "Buildings"): the four buildings
// with their costs and effects, the propose placement rules (grass, not
// touching water/trees/rock/buildings, ≤12 tiles from a storehouse, at most
// 2 open sites, a refusal carries a reason), deliver/build (1 work a tick),
// the house beds going to sleep-outside villagers, and the sites, beds and
// work riding the save and the state hash (GOAL "Conventions").
func TestBuildings(t *testing.T) {
	// --- costs and footprints (GOAL's table) ---
	for kind, want := range map[string][3]int{
		"house": {10, 4, 12}, "storehouse": {15, 6, 20},
		"fishing_hut": {8, 0, 10}, "farm_plot": {4, 0, 6},
	} {
		wood, stone, work, ok := BuildingSpec(kind)
		if !ok {
			t.Fatalf("BuildingSpec(%q) not ok", kind)
		}
		if [3]int{wood, stone, work} != want {
			t.Errorf("%s cost %d/%d/%d, want %d/%d/%d (GOAL table)", kind, wood, stone, work, want[0], want[1], want[2])
		}
	}
	for kind, want := range map[string][2]int{"house": {2, 2}, "storehouse": {2, 2}, "fishing_hut": {2, 2}, "farm_plot": {4, 2}} {
		fw, fh, ok := BuildingSpan(kind)
		if !ok || [2]int{fw, fh} != want {
			t.Errorf("%s footprint %dx%d (ok %v), want %dx%d", kind, fw, fh, ok, want[0], want[1])
		}
	}
	// The three new actions join ActionNames (GOAL: propose/deliver/build).
	names := map[string]bool{}
	for _, a := range ActionNames {
		names[a] = true
	}
	for _, a := range []string{"propose", "deliver", "build"} {
		if !names[a] {
			t.Errorf("ActionNames lacks %q (GOAL goal-4 buildings)", a)
		}
	}

	// --- the placement rules on the real seed-1 map ---
	w := NewWorld(1)
	if len(w.buildings) != 1 || w.buildings[0].Kind != "storehouse" {
		t.Fatalf("want the stock storehouse first, got %+v", w.buildings)
	}
	// No materials yet (stone 0): no house tile is valid — the materials rule.
	if x, y := w.firstBuildTile("house"); x >= 0 {
		t.Errorf("house tile (%d,%d) offered with stone 0 — the village lacks materials", x, y)
	}
	w.village.Stone = 4
	x0, y0 := w.firstBuildTile("house")
	if x0 < 0 {
		t.Fatal("seed 1 offers no valid house tile once the village holds the materials")
	}
	if r := w.proposeReason("house", x0, y0); r != "" {
		t.Fatalf("valid house tile (%d,%d) refused: %s", x0, y0, r)
	}
	// Unknown kind, water and tree tiles are refused.
	if r := w.proposeReason("tower", x0, y0); r == "" {
		t.Error("unknown building kind must be refused")
	}
	for i, tile := range w.tiles {
		x, y := i%MapSize, i/MapSize
		switch tile {
		case Water:
			if r := w.proposeReason("house", x, y); r == "" {
				t.Errorf("house proposed on water at (%d,%d)", x, y)
			}
		case Tree:
			if r := w.proposeReason("house", x, y); r == "" {
				t.Errorf("house proposed on a tree at (%d,%d)", x, y)
			}
		}
	}
	// Far from the storehouse: a clear tile whose nearest footprint tile is
	// more than 12 tiles (Manhattan) from every storehouse tile is refused
	// with the storehouse reason.
	found := false
	for i, tile := range w.tiles {
		if tile != Grass {
			continue
		}
		x, y := i%MapSize, i/MapSize
		if !w.clearFootprint("house", x, y) {
			continue
		}
		if w.buildDist("house", x, y) > BuildStorehouseRange {
			found = true
			if r := w.proposeReason("house", x, y); r == "" {
				t.Errorf("house at (%d,%d), %d tiles from the storehouse, was accepted", x, y, w.buildDist("house", x, y))
			}
			break
		}
	}
	if !found {
		t.Error("seed 1 has no clear tile beyond the storehouse range — the distance rule is untested")
	}

	// --- propose opens a site; the site cap and overlaps refuse ---
	if ok := w.execute(0, Decision{Action: "propose", Target: fmt.Sprintf("house,%d,%d", x0, y0), Source: "stub"}); !ok {
		t.Fatal("propose on a valid tile was refused by the engine")
	}
	sites := w.openSites()
	if len(sites) != 1 {
		t.Fatalf("want 1 open site, got %d", len(sites))
	}
	si := sites[0]
	if w.buildings[si].WoodNeed != 10 || w.buildings[si].StoneNeed != 4 || w.buildings[si].Done {
		t.Errorf("site needs %+v, want wood 10 stone 4, open", w.buildings[si])
	}
	// Overlap: the site's own tile refuses.
	if r := w.proposeReason("house", x0, y0); r == "" {
		t.Error("propose on top of an open site must be refused")
	}
	// The second site opens on the next valid tile; with two open the cap
	// refuses every further proposal ("at most 2 sites are open at once").
	x1, y1 := w.firstBuildTile("house")
	if x1 < 0 || !w.execute(0, Decision{Action: "propose", Target: fmt.Sprintf("house,%d,%d", x1, y1), Source: "stub"}) {
		t.Fatalf("second site refused: %s", w.proposeRefusal)
	}
	if len(w.openSites()) != 2 {
		t.Fatalf("want 2 open sites, got %d", len(w.openSites()))
	}
	if r := w.proposeReason("house", x0, y0); r != "two sites are already open" {
		t.Errorf("a third open site refusal %q, want the cap reason", r)
	}

	// --- deliver and build: 1 work a tick, the house finishes ---
	w.villagers[0].X, w.villagers[0].Y = x0, y0-1 // orthogonally adjacent to the footprint
	w.villagers[0].CarryWood, w.villagers[0].CarryStone = 10, 4
	if _, ok := w.applyDecision(0, Decision{Action: "deliver", Source: "stub"}, "test"); !ok {
		t.Fatal("deliver beside the site was refused")
	}
	if w.buildings[si].WoodNeed != 0 || w.buildings[si].StoneNeed != 0 {
		t.Errorf("site needs after deliver %+v, want 0/0", w.buildings[si])
	}
	if w.villagers[0].CarryWood != 0 || w.villagers[0].CarryStone != 0 {
		t.Error("delivered materials stay in the carry")
	}
	for k := 0; k < 11; k++ {
		if _, ok := w.applyDecision(0, Decision{Action: "build", Source: "stub"}, "test"); !ok {
			t.Fatalf("build tick %d refused", k)
		}
		if w.buildings[si].Done {
			t.Fatalf("house done after %d work ticks, want 12 (GOAL table)", k+1)
		}
	}
	if _, ok := w.applyDecision(0, Decision{Action: "build", Source: "stub"}, "test"); !ok {
		t.Fatal("the 12th build tick was refused")
	}
	if !w.buildings[si].Done {
		t.Fatal("the house is not done after 12 work ticks")
	}
	finished := false
	for _, ev := range w.feed {
		if ev.Action == "build" && ev.Reason == "house finished" {
			finished = true
		}
	}
	if !finished {
		t.Error("the feed lacks 'house finished' (GOAL 'Buildings': the feed shows it)")
	}
	// --- the house's beds go to sleep-outside villagers (families first is
	// M5; every villager sleeps outside at start, so the first four by ID) ---
	beds := 0
	for _, v := range w.villagers {
		if v.Home == si {
			beds++
		}
	}
	if beds != HouseBeds {
		t.Errorf("%d villagers got a bed in the house, want %d", beds, HouseBeds)
	}
	for _, v := range w.villagers {
		if v.Home != si && v.Home != -1 {
			t.Errorf("villager %s home %d, want -1 (no bed)", v.Name, v.Home)
		}
	}

	// --- a finished storehouse adds +100 capacity ---
	w2 := NewWorld(1)
	w2.village.Wood, w2.village.Stone = 15, 6
	sx, sy := w2.firstBuildTile("storehouse")
	if sx < 0 || !w2.execute(0, Decision{Action: "propose", Target: fmt.Sprintf("storehouse,%d,%d", sx, sy), Source: "stub"}) {
		t.Fatalf("storehouse site not opened (%d,%d): %s", sx, sy, w2.proposeRefusal)
	}
	si2 := w2.openSites()[0]
	w2.villagers[0].X, w2.villagers[0].Y = sx, sy-1
	w2.villagers[0].CarryWood, w2.villagers[0].CarryStone = 15, 6
	w2.execute(0, Decision{Action: "deliver", Source: "stub"})
	for k := 0; k < 20; k++ {
		w2.execute(0, Decision{Action: "build", Source: "stub"})
	}
	if !w2.buildings[si2].Done {
		t.Fatal("the second storehouse is not done after 20 work ticks")
	}
	if got := w2.villageCapacity(); got != 600 {
		t.Errorf("village capacity %d with two storehouses, want 600 (storehouse_cap 300, rules/thriving.json — T3a)", got)
	}

	// --- the fishing hut: 4 ticks within 5 tiles, 6 outside ---
	w3 := NewWorld(1)
	gx, gy := -1, -1
	for i, tile := range w3.tiles {
		if tile == Grass && w3.nextToWater(i) {
			gx, gy = i%MapSize, i/MapSize
			break
		}
	}
	if gx < 0 {
		t.Fatal("seed 1 has no grass tile next to water")
	}
	w3.villagers[0].X, w3.villagers[0].Y = gx, gy
	w3.buildings = append(w3.buildings, Building{Kind: "fishing_hut", X: gx + 1, Y: gy + 1, Done: true})
	for k := 0; k < 4; k++ {
		w3.execute(0, Decision{Action: "fish", Source: "stub"})
	}
	if w3.villagers[0].CarryFish != 2 {
		t.Errorf("fish beside a hut: %d fish after 4 ticks, want 2 (catch_fish 2, rules/thriving.json — T3a)", w3.villagers[0].CarryFish)
	}
	w4 := NewWorld(1)
	w4.villagers[0].X, w4.villagers[0].Y = gx, gy
	for k := 0; k < 5; k++ {
		w4.execute(0, Decision{Action: "fish", Source: "stub"})
	}
	if w4.villagers[0].CarryFish != 0 {
		t.Errorf("fish without a hut: %d fish after 5 ticks, want 0 (6 ticks needed)", w4.villagers[0].CarryFish)
	}
	w4.execute(0, Decision{Action: "fish", Source: "stub"})
	if w4.villagers[0].CarryFish != 2 {
		t.Errorf("fish without a hut: %d fish after 6 ticks, want 2 (catch_fish 2, rules/thriving.json — T3a)", w4.villagers[0].CarryFish)
	}

	// --- the farm plot adds 8 field tiles next to it ---
	w5 := NewWorld(1)
	w5.SetRule("land", 0) // the old farm; land_test.go and sizes_test.go have the new ones
	w5.SetRule("care", 0) // and long lives
	w5.SetRule("life_days", 120)
	w5.SetRule("child_days", 12)
	w5.village.Wood = 4
	px, py := w5.firstBuildTile("farm_plot")
	if px < 0 || !w5.execute(0, Decision{Action: "propose", Target: fmt.Sprintf("farm_plot,%d,%d", px, py), Source: "stub"}) {
		t.Fatalf("farm plot site not opened (%d,%d): %s", px, py, w5.proposeRefusal)
	}
	pi := w5.openSites()[0]
	fieldBefore := len(w5.field)
	w5.villagers[0].X, w5.villagers[0].Y = px, py-1
	w5.villagers[0].CarryWood = 4
	w5.execute(0, Decision{Action: "deliver", Source: "stub"})
	for k := 0; k < 6; k++ {
		w5.execute(0, Decision{Action: "build", Source: "stub"})
	}
	if !w5.buildings[pi].Done {
		t.Fatal("the farm plot is not done after 6 work ticks")
	}
	if len(w5.field) != fieldBefore+8 {
		t.Errorf("farm plot added %d field tiles, want 8 (GOAL table)", len(w5.field)-fieldBefore)
	}
	for _, f := range w5.field[fieldBefore:] {
		if w5.tiles[f.Y*MapSize+f.X] != Grass {
			t.Errorf("farm plot field tile (%d,%d) is not grass", f.X, f.Y)
		}
	}

	// --- sites, beds and work ride the save and the state hash ---
	doc := w.Snapshot()
	loaded, err := LoadSave(doc)
	if err != nil {
		t.Fatalf("LoadSave: %v", err)
	}
	if !loaded.buildings[si].Done || loaded.buildings[si].WoodNeed != 0 {
		t.Errorf("loaded site %+v, want the finished house", loaded.buildings[si])
	}
	bedsLoaded := 0
	for _, v := range loaded.villagers {
		if v.Home == si {
			bedsLoaded++
		}
	}
	if bedsLoaded != HouseBeds {
		t.Errorf("loaded beds %d, want %d", bedsLoaded, HouseBeds)
	}
	h0 := loaded.StateHash()
	loaded.buildings[si].Work = 0
	if loaded.StateHash() == h0 {
		t.Error("state hash must cover the site work (GOAL Conventions)")
	}
	loaded2, _ := LoadSave(doc)
	loaded2.villagers[0].Home = -1
	if loaded2.StateHash() == h0 {
		t.Error("state hash must cover the villager's home (GOAL Conventions)")
	}
}
