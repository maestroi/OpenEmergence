package sim

// m1b_resources_test.go — M1b (GOAL.md "Resources"/"Storehouse", PLAN M1b):
// chop (4 ticks → 2 wood, tree → stump regrowing after 2 game days), quarry
// (6 ticks → 1 stone, rock tile 10 stone → grass), fish (6 ticks → 1 fish; 4
// within 5 tiles of a fishing hut), deposit/take with the 100-per-storehouse
// village capacity and a refused over-full deposit, carry cap 10 of any kind,
// routine eating taking food from a storehouse when next to it and carrying
// none, and 2–4 rock outcrops of 6–20 tiles in the terrain. Every number is
// the GOAL's, pinned here (TestVillageResources is a literal-gate name).

import "testing"

// adjTile returns a passable tile orthogonally adjacent to tile i, or -1.
func adjTile(w *World, i int) int {
	x, y := i%MapSize, i/MapSize
	for _, d := range dirs {
		nx, ny := x+d[0], y+d[1]
		if nx < 0 || ny < 0 || nx >= MapSize || ny >= MapSize {
			continue
		}
		if w.passable(nx, ny) {
			return ny*MapSize + nx
		}
	}
	return -1
}

// stand puts villager 0 on tile i (no path) and returns the villager.
func stand(w *World, i int) *Villager {
	v := &w.villagers[0]
	v.X, v.Y = i%MapSize, i/MapSize
	v.path = nil
	v.Sleeping = false
	return v
}

func decide(w *World, action string) bool {
	_, applied := w.applyDecision(0, Decision{Action: action, Source: "test"}, "test")
	return applied
}

func TestVillageResources(t *testing.T) {
	// --- chop: 4 ticks → 2 wood, tree → stump, regrow after 2 game days ---
	w := NewWorld(1)
	if err := w.SetRule("nature", 0); err != nil { // the world before the nature rule (goal-8 M5)
		t.Fatal(err)
	}
	// loneTree picks a tree whose standing tile has no other tree next to it,
	// so the engine's first-adjacent-tree is the tree under test.
	tree := -1
	for i, tl := range w.tiles {
		if tl != Tree || w.isStump(i) {
			continue
		}
		a := adjTile(w, i)
		if a < 0 || !loneNeighbor(w, a, i, Tree) {
			continue
		}
		tree = i
		break
	}
	if tree < 0 {
		t.Fatal("seed-1 world has no tree with an adjacent tile")
	}
	v := stand(w, adjTile(w, tree))
	v.Carry, v.CarryWood, v.CarryStone, v.CarryFish = 0, 0, 0, 0
	for k := 0; k < 3; k++ {
		if !decide(w, "chop") {
			t.Fatalf("chop %d: refused while the tree stands", k+1)
		}
	}
	if v.CarryWood != 0 {
		t.Fatalf("after 3 chop ticks carry wood %d, want 0 (4 ticks give 2 wood)", v.CarryWood)
	}
	if !decide(w, "chop") {
		t.Fatal("the 4th chop tick was refused")
	}
	if v.CarryWood != 2 {
		t.Fatalf("4 chop ticks gave %d wood, want 2 (GOAL: 4 ticks → 2 wood)", v.CarryWood)
	}
	if !w.isStump(tree) {
		t.Fatal("the chopped tree is not a stump")
	}
	if decide(w, "chop") {
		t.Fatal("chop on a stump was accepted — a stump is not a tree")
	}
	// The stump regrows into a tree after 2 game days.
	for n := 0; n < 2*DayTicks; n++ {
		w.Tick()
	}
	if w.isStump(tree) {
		t.Fatal("the stump did not regrow after 2 game days")
	}
	if w.tiles[tree] != Tree {
		t.Fatalf("the regrown tile is kind %d, want Tree", w.tiles[tree])
	}

	// --- carry cap 10 of any kind: chop refused when it would overflow ---
	w = NewWorld(1)
	v = stand(w, adjTile(w, tree))
	v.Carry, v.CarryWood, v.CarryStone, v.CarryFish = 9, 0, 0, 0
	if decide(w, "chop") {
		t.Fatal("chop accepted with 9 of 10 carried — 2 wood would overflow the cap")
	}

	// --- quarry: 6 ticks → 1 stone; a rock tile holds 10 stone, then grass ---
	w = NewWorld(1)
	rock := -1
	rockStand := -1
rockLoop:
	for i := range w.rockAt {
		x, y := i%MapSize, i/MapSize
		for _, d := range dirs {
			nx, ny := x+d[0], y+d[1]
			if nx < 0 || ny < 0 || nx >= MapSize || ny >= MapSize || !w.passable(nx, ny) {
				continue
			}
			a := ny*MapSize + nx
			if soleRockNeighbor(w, a, i) {
				rock = i
				rockStand = a
				break rockLoop
			}
		}
	}
	if rock < 0 {
		t.Fatal("seed-1 world has no rock tile with an adjacent tile")
	}
	v = stand(w, rockStand)
	v.Carry, v.CarryWood, v.CarryStone, v.CarryFish = 0, 0, 0, 0
	for k := 0; k < 5; k++ {
		if !decide(w, "quarry") {
			t.Fatalf("quarry %d: refused", k+1)
		}
	}
	if v.CarryStone != 0 {
		t.Fatalf("after 5 quarry ticks carry stone %d, want 0 (6 ticks give 1 stone)", v.CarryStone)
	}
	if !decide(w, "quarry") {
		t.Fatal("the 6th quarry tick was refused")
	}
	if v.CarryStone != 1 || w.rockAt[rock] != 9 {
		t.Fatalf("6 quarry ticks: carry stone %d, rock holds %d — want 1 and 9 (GOAL: 6 ticks → 1 stone, tile holds 10)", v.CarryStone, w.rockAt[rock])
	}
	// Drain the tile: 10 stone total, then it is grass.
	for k := 0; k < 9; k++ {
		for m := 0; m < 6; m++ {
			if !decide(w, "quarry") {
				t.Fatalf("quarry cycle %d tick %d: refused", k+2, m+1)
			}
		}
	}
	if _, ok := w.rockAt[rock]; ok {
		t.Fatalf("rock tile still holds %d stone after 10 stone, want it to become grass", w.rockAt[rock])
	}

	// --- fish: 6 ticks → 1 fish from a grass tile next to water; 4 near a hut ---
	w = NewWorld(1)
	shore := -1
	for i, tl := range w.tiles {
		if tl != Grass || w.isBush(i) {
			continue
		}
		x, y := i%MapSize, i/MapSize
		for _, d := range dirs {
			nx, ny := x+d[0], y+d[1]
			if nx >= 0 && ny >= 0 && nx < MapSize && ny < MapSize && w.tiles[ny*MapSize+nx] == Water {
				shore = i
				break
			}
		}
		if shore >= 0 {
			break
		}
	}
	if shore < 0 {
		t.Fatal("seed-1 world has no grass tile next to water")
	}
	v = stand(w, shore)
	v.Carry, v.CarryWood, v.CarryStone, v.CarryFish = 0, 0, 0, 0
	for k := 0; k < 5; k++ {
		if !decide(w, "fish") {
			t.Fatalf("fish %d: refused", k+1)
		}
	}
	if v.CarryFish != 0 {
		t.Fatalf("after 5 fish ticks carry fish %d, want 0", v.CarryFish)
	}
	if !decide(w, "fish") {
		t.Fatal("the 6th fish tick was refused")
	}
	if v.CarryFish != 2 {
		t.Fatalf("6 fish ticks gave %d fish, want 2 (catch_fish 2, rules/thriving.json — T3a)", v.CarryFish)
	}
	// Within 5 tiles of a fishing hut: 4 ticks give catch_fish fish.
	w.buildings = append(w.buildings, Building{Kind: "fishing_hut", X: v.X, Y: v.Y, Done: true})
	v.CarryFish = 0
	for k := 0; k < 3; k++ {
		if !decide(w, "fish") {
			t.Fatalf("hut fish %d: refused", k+1)
		}
	}
	if v.CarryFish != 0 {
		t.Fatalf("after 3 hut fish ticks carry fish %d, want 0", v.CarryFish)
	}
	if !decide(w, "fish") {
		t.Fatal("the 4th hut fish tick was refused")
	}
	if v.CarryFish != 2 {
		t.Fatalf("4 hut fish ticks gave %d fish, want 2 (catch_fish 2, rules/thriving.json — T3a)", v.CarryFish)
	}

	// --- deposit/take: capacity 300 per storehouse (rules/thriving.json, T3a); over-full refused ---
	w = NewWorld(1)
	w.Rules().Set("layout", 0) // the store is open on every side
	bs := w.Buildings()
	if len(bs) != 1 || bs[0].Kind != "storehouse" {
		t.Fatalf("stock world buildings %+v, want one storehouse", bs)
	}
	// Stand beside the storehouse footprint: a passable tile with a footprint
	// tile orthogonally adjacent (nextToStorehouse's shape).
	bx, by, found := -1, -1, false
scan:
	for dy := -1; dy <= 2 && !found; dy++ {
		for dx := -1; dx <= 2 && !found; dx++ {
			x, y := bs[0].X+dx, bs[0].Y+dy
			if x < 0 || y < 0 || x >= MapSize || y >= MapSize || !w.passable(x, y) {
				continue
			}
			if x >= bs[0].X && x <= bs[0].X+1 && y >= bs[0].Y && y <= bs[0].Y+1 {
				continue // the footprint itself
			}
			for _, d := range dirs {
				if nx, ny := x+d[0], y+d[1]; nx >= bs[0].X && nx <= bs[0].X+1 && ny >= bs[0].Y && ny <= bs[0].Y+1 {
					bx, by, found = x, y, true
					break scan
				}
			}
		}
	}
	if !found {
		t.Fatal("no passable tile beside the storehouse")
	}
	v = stand(w, by*MapSize+bx)
	v.Carry, v.CarryWood, v.CarryStone, v.CarryFish = 5, 3, 1, 2
	if !decide(w, "deposit") {
		t.Fatal("deposit beside the storehouse was refused")
	}
	stock := w.VillageStock()
	if stock.Food != 25 || stock.Wood != 13 || stock.Stone != 1 || stock.Fish != 2 { // 20 starting_stock + the 5 deposited
		t.Fatalf("stock after deposit %+v, want food 25 wood 13 stone 1 fish 2", stock)
	}
	if v.Carry+v.CarryWood+v.CarryStone+v.CarryFish != 0 {
		t.Fatalf("carry after deposit %d/%d/%d/%d, want all 0", v.Carry, v.CarryWood, v.CarryStone, v.CarryFish)
	}
	// take: up to 10 food into the carry.
	if !decide(w, "take") {
		t.Fatal("take beside the storehouse was refused")
	}
	if v.Carry != 10 || w.VillageStock().Food != 15 { // 25 after the deposit (20 starting_stock + 5), take 10
		t.Fatalf("take gave carry %d, stock food %d — want 10 and 15 (GOAL: take up to 10)", v.Carry, w.VillageStock().Food)
	}
	// Over-full deposit: one storehouse holds 300 (T3a); fill the stock, refuse.
	w.village.Food = 299 // stock 299+10 wood+1 carried = 310 > capacity 300; even 1 carried must be refused
	v.Carry, v.CarryWood, v.CarryStone, v.CarryFish = 1, 0, 0, 0
	if decide(w, "deposit") {
		t.Fatal("deposit accepted with the storehouse over its 300-item capacity")
	}
	if v.Carry != 1 {
		t.Fatalf("the refused deposit took carry %d, want it kept", v.Carry)
	}

	// --- routine eating takes food from a storehouse next to the villager ---
	w = NewWorld(1)
	w.Rules().Set("layout", 0)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	w.Tick()                   // the world-start tick asks everyone (spawn event) — warm it up
	v = stand(w, by*MapSize+bx)
	v.Carry, v.CarryWood, v.CarryStone, v.CarryFish = 0, 0, 0, 0
	v.Hunger = 80
	food0 := w.VillageStock().Food
	w.Tick() // hunger ticks to 81, then the routine meal
	if w.VillageStock().Food != food0-1 {
		t.Fatalf("storehouse food %d after the routine meal, want %d (one food taken)", w.VillageStock().Food, food0-1)
	}
	if v.Hunger > 80-30+1 {
		t.Fatalf("hunger %d after eating storehouse food, want at most %d (GOAL: eating lowers hunger 30)", v.Hunger, 80-30+1)
	}

	// --- terrain: 2–4 rock outcrops of 6–20 rock tiles ---
	for seed := int64(1); seed <= 5; seed++ {
		w = NewWorld(seed)
		sizes := rockComponents(w)
		if len(sizes) < 2 || len(sizes) > 4 {
			t.Fatalf("seed %d: %d rock outcrops, want 2–4 (GOAL)", seed, len(sizes))
		}
		for _, n := range sizes {
			if n < 6 || n > 20 {
				t.Fatalf("seed %d: outcrop of %d tiles, want 6–20 (GOAL)", seed, n)
			}
		}
	}
}

// loneNeighbor reports whether tile i is the only tile of kind k
// orthogonally adjacent to tile a (the engine acts on the first adjacent
// target it finds).
func loneNeighbor(w *World, a, i, kind int) bool {
	x, y := a%MapSize, a/MapSize
	for _, d := range dirs {
		nx, ny := x+d[0], y+d[1]
		if nx < 0 || ny < 0 || nx >= MapSize || ny >= MapSize {
			continue
		}
		j := ny*MapSize + nx
		if j != i && w.tiles[j] == kind {
			return false
		}
	}
	return true
}

// soleRockNeighbor reports whether rock tile i is the only rock next to the
// standing tile a.
func soleRockNeighbor(w *World, a, i int) bool {
	x, y := a%MapSize, a/MapSize
	for _, d := range dirs {
		nx, ny := x+d[0], y+d[1]
		if nx < 0 || ny < 0 || nx >= MapSize || ny >= MapSize {
			continue
		}
		j := ny*MapSize + nx
		if j != i {
			if _, ok := w.rockAt[j]; ok {
				return false
			}
		}
	}
	return true
}

// rockComponents sizes the 4-connected rock outcrops of the world.
func rockComponents(w *World) []int {
	seen := map[int]bool{}
	var sizes []int
	for start := range w.rockAt {
		if seen[start] {
			continue
		}
		queue, n := []int{start}, 0
		seen[start] = true
		for len(queue) > 0 {
			i := queue[0]
			queue = queue[1:]
			n++
			x, y := i%MapSize, i/MapSize
			for _, d := range dirs {
				nx, ny := x+d[0], y+d[1]
				if nx < 0 || ny < 0 || nx >= MapSize || ny >= MapSize {
					continue
				}
				j := ny*MapSize + nx
				if _, ok := w.rockAt[j]; ok && !seen[j] {
					seen[j] = true
					queue = append(queue, j)
				}
			}
		}
		sizes = append(sizes, n)
	}
	return sizes
}
