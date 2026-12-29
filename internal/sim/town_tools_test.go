package sim

// town_tools_test.go — goal-7 M4 (GOAL.md "Tools", PLAN M4): tools make work
// faster and wear out. A farmer, woodcutter, quarrier or builder without a
// tool who stands beside a store takes one if there is any, and nobody walks
// extra for it. effort(i) gives the work of the tick: 1, and with a tool one
// more in tool_speed of 100 ticks counted from w.tick, not by chance; chop,
// quarry (rock and pit) and build add effort(i) where they add 1. A farmer
// with a tool plants the square again in the same tick as the harvest. Every
// finished tree, stone or harvest and every 4 ticks of building is one use;
// at 0 the tool is gone and the work goes on without it.

import "testing"

// loneTreeSpot returns the first tree tile with a passable adjacent tile that
// has no other tree beside it, and that adjacent tile.
func loneTreeSpot(t *testing.T, w *World) (tree, standTile int) {
	t.Helper()
	for i, tl := range w.tiles {
		if tl != Tree || w.isStump(i) {
			continue
		}
		a := adjTile(w, i)
		if a < 0 || !loneNeighbor(w, a, i, Tree) {
			continue
		}
		return i, a
	}
	t.Fatal("seed-1 world has no tree with an adjacent tile")
	return -1, -1
}

// loneTreeSpots returns up to n tree spots with a passable adjacent tile and
// no other tree beside it.
func loneTreeSpots(t *testing.T, w *World, n int) [][2]int {
	t.Helper()
	var spots [][2]int
	for i, tl := range w.tiles {
		if tl != Tree || w.isStump(i) {
			continue
		}
		a := adjTile(w, i)
		if a < 0 || !loneNeighbor(w, a, i, Tree) {
			continue
		}
		spots = append(spots, [2]int{i, a})
		if len(spots) == n {
			return spots
		}
	}
	if len(spots) < n {
		t.Fatalf("seed-1 world has %d tree spots, want %d", len(spots), n)
	}
	return spots
}

// loneRockSpot returns the first rock tile with a passable adjacent tile that
// is the only rock beside it, and that adjacent tile.
func loneRockSpot(t *testing.T, w *World) (rock, standTile int) {
	t.Helper()
	for i := range w.rockAt {
		x, y := i%MapSize, i/MapSize
		for _, d := range dirs {
			nx, ny := x+d[0], y+d[1]
			if nx < 0 || ny < 0 || nx >= MapSize || ny >= MapSize || !w.passable(nx, ny) {
				continue
			}
			a := ny*MapSize + nx
			if soleRockNeighbor(w, a, i) {
				return i, a
			}
		}
	}
	t.Fatal("seed-1 world has no rock tile with an adjacent tile")
	return -1, -1
}

// storeTreeStand returns a tile beside a finished storehouse sh that
// nextToStorehouse accepts and a tree tile beside it with no other tree
// beside the stand tile; the tree tile is -1 when a tree already stands there.
func storeTreeStand(w *World, sh Building) (standTile, treeTile int) {
	cands := [][2]int{{sh.X, sh.Y + 2}, {sh.X - 1, sh.Y}, {sh.X + 2, sh.Y}, {sh.X, sh.Y - 1}, {sh.X + 1, sh.Y - 1}, {sh.X - 1, sh.Y + 1}, {sh.X + 2, sh.Y + 1}, {sh.X + 1, sh.Y + 2}}
	for _, c := range cands {
		sx, sy := c[0], c[1]
		if sx < 0 || sy < 0 || sx >= MapSize || sy >= MapSize {
			continue
		}
		s := sy*MapSize + sx
		if !w.nextToStorehouse(s) {
			continue
		}
		tr, two := -1, false
		for _, d := range dirs {
			nx, ny := sx+d[0], sy+d[1]
			if nx < 0 || ny < 0 || nx >= MapSize || ny >= MapSize {
				continue
			}
			j := ny*MapSize + nx
			if w.tiles[j] == Tree {
				if tr >= 0 {
					two = true
				}
				tr = j
			}
		}
		if two {
			continue
		}
		if tr < 0 { // a free tile beside the stand tile holds the tree
			for _, d := range dirs {
				nx, ny := sx+d[0], sy+d[1]
				if nx < 0 || ny < 0 || nx >= MapSize || ny >= MapSize {
					continue
				}
				j := ny*MapSize + nx
				if w.tiles[j] == Tree {
					continue
				}
				inB := false
				for bi := range w.buildings {
					b := &w.buildings[bi]
					if nx >= b.X && nx < b.X+2 && ny >= b.Y && ny < b.Y+2 {
						inB = true
					}
				}
				if !inB {
					tr = j
					break
				}
			}
		}
		if tr >= 0 {
			return s, tr
		}
	}
	return -1, -1
}

// besideStore returns the first tile nextToStorehouse accepts beside sh, -1.
func besideStore(w *World, sh Building) int {
	cands := [][2]int{{sh.X, sh.Y + 2}, {sh.X - 1, sh.Y}, {sh.X + 2, sh.Y}, {sh.X, sh.Y - 1}, {sh.X + 1, sh.Y - 1}, {sh.X - 1, sh.Y + 1}, {sh.X + 2, sh.Y + 1}, {sh.X + 1, sh.Y + 2}}
	for _, c := range cands {
		if c[0] < 0 || c[1] < 0 || c[0] >= MapSize || c[1] >= MapSize {
			continue
		}
		if s := c[1]*MapSize + c[0]; w.nextToStorehouse(s) {
			return s
		}
	}
	return -1
}

// siteAt opens a house site on a free passable tile beside v and returns its
// index.
func siteAt(t *testing.T, w *World, v *Villager) int {
	t.Helper()
	for _, d := range dirs {
		nx, ny := v.X+d[0], v.Y+d[1]
		if nx < 0 || ny < 0 || nx >= MapSize || ny >= MapSize || !w.passable(nx, ny) {
			continue
		}
		taken := false
		for bi := range w.buildings {
			b := &w.buildings[bi]
			if nx >= b.X && nx < b.X+2 && ny >= b.Y && ny < b.Y+2 {
				taken = true
			}
		}
		if taken {
			continue
		}
		w.buildings = append(w.buildings, Building{Kind: "house", X: nx, Y: ny})
		return len(w.buildings) - 1
	}
	t.Fatal("no free tile beside the villager for a site")
	return -1
}

// clearHands empties villager 0's carry.
func clearHands(w *World) {
	v := &w.villagers[0]
	v.Carry, v.CarryWood, v.CarryStone, v.CarryFish = 0, 0, 0, 0
}

// toolWorld is a seed-1 world with the town rule on.
func toolWorld(t *testing.T) *World {
	t.Helper()
	w := NewWorld(1)
	w.Rules().Set("town", 1)
	w.Rules().Set("land", 0)       // a pit on plain ground
	w.Rules().Set("care", 0)       // and long lives
	w.Rules().Set("real_names", 0) // and old seed names
	w.Rules().Set("go_home", 0)    // and from before go_home
	w.Rules().Set("life_days", 120)
	w.Rules().Set("child_days", 12)
	return w
}

func TestTownTools(t *testing.T) {
	// --- the rules carry the first values (PLAN "Where things go") ---
	w := toolWorld(t)
	if w.Rule("tool_uses") != 60 || w.Rule("tool_speed") != 50 {
		t.Fatalf("tool wear rules %d/%d, want 60/50", w.Rule("tool_uses"), w.Rule("tool_speed"))
	}

	// --- chop without a tool: 4 ticks give 2 wood, the work as before ---
	w = toolWorld(t)
	_, treeStand := loneTreeSpot(t, w)
	v := stand(w, treeStand)
	clearHands(w)
	for k := 0; k < 4; k++ {
		if !decide(w, "chop") {
			t.Fatalf("chop %d: refused while the tree stands", k+1)
		}
	}
	if v.CarryWood != 2 {
		t.Fatalf("4 chop ticks gave %d wood, want 2 without a tool", v.CarryWood)
	}

	// --- chop with a tool: the same work takes fewer ticks (effort 2 in the
	// tool_speed half of the 100 ticks counted from w.tick 0) ---
	w = toolWorld(t)
	_, treeStand = loneTreeSpot(t, w)
	v = stand(w, treeStand)
	clearHands(w)
	v.Tool = 60
	ticks := 0
	for v.CarryWood != 2 && ticks < 4 {
		if !decide(w, "chop") {
			t.Fatalf("chop %d: refused while the tree stands", ticks+1)
		}
		ticks++
	}
	if v.CarryWood != 2 || ticks != 2 {
		t.Fatalf("chop with a tool took %d ticks for %d wood, want 2 ticks and 2 wood", ticks, v.CarryWood)
	}
	if v.Tool != 59 {
		t.Fatalf("a finished tree spent %d uses, want 1 (Tool %d)", 60-v.Tool, v.Tool)
	}

	// --- the tool is gone after tool_uses, and the work goes on without it ---
	w = toolWorld(t)
	w.Rules().Set("tool_uses", 2)
	spots := loneTreeSpots(t, w, 3)
	v = stand(w, spots[0][1])
	clearHands(w)
	v.Tool = 2
	if !decide(w, "chop") || !decide(w, "chop") {
		t.Fatal("the first tree's chop was refused")
	}
	if v.Tool != 1 {
		t.Fatalf("Tool %d after one tree, want 1", v.Tool)
	}
	v = stand(w, spots[1][1])
	if !decide(w, "chop") || !decide(w, "chop") {
		t.Fatal("the second tree's chop was refused")
	}
	if v.Tool != 0 {
		t.Fatalf("Tool %d after two trees, want 0 — the tool is gone", v.Tool)
	}
	v = stand(w, spots[2][1])
	clearHands(w)
	for k := 0; k < 4; k++ {
		if !decide(w, "chop") {
			t.Fatalf("chop %d without a tool: refused", k+1)
		}
	}
	if v.CarryWood != 2 || v.Tool != 0 {
		t.Fatalf("the third tree gave %d wood with Tool %d, want 2 wood and no tool — the work goes on", v.CarryWood, v.Tool)
	}

	// --- take: a toolless woodcutter beside a store takes one, and nobody
	// walks extra for it ---
	w = toolWorld(t)
	sh := w.buildings[0]
	if sh.Kind != "storehouse" {
		t.Fatalf("buildings[0] is %q, want storehouse", sh.Kind)
	}
	standTile, treeTile := storeTreeStand(w, sh)
	if standTile < 0 {
		t.Fatal("no tile beside the storehouse holds a tree spot")
	}
	if w.tiles[treeTile] != Tree {
		w.tiles[treeTile] = Tree
	}
	v = stand(w, standTile)
	clearHands(w)
	w.village.Tools = 1
	if !decide(w, "chop") {
		t.Fatal("the chop beside the store was refused")
	}
	if v.Tool != 60 || w.village.Tools != 0 {
		t.Fatalf("Tool %d with %d in store after the take, want 60 and 0", v.Tool, w.village.Tools)
	}
	if w.treeWork[treeTile] != 2 {
		t.Fatalf("treeWork %d after the take tick, want 2 (effort 2)", w.treeWork[treeTile])
	}
	// a toolless worker away from any store takes nothing
	w = toolWorld(t)
	_, treeStand = loneTreeSpot(t, w)
	v = stand(w, treeStand)
	clearHands(w)
	w.village.Tools = 1
	if w.nextToStorehouse(treeStand) {
		t.Fatal("the lone tree stands beside a store — the walk-free leg needs one away")
	}
	if !decide(w, "chop") {
		t.Fatal("the chop away from the store was refused")
	}
	if v.Tool != 0 || w.village.Tools != 1 {
		t.Fatalf("Tool %d with %d in store away from a store, want 0 and 1 — nobody walks extra", v.Tool, w.village.Tools)
	}

	// --- quarry a rock: 6 ticks give 1 stone without a tool, 3 with one ---
	w = toolWorld(t)
	_, rockStand := loneRockSpot(t, w)
	v = stand(w, rockStand)
	clearHands(w)
	for k := 0; k < 6; k++ {
		if !decide(w, "quarry") {
			t.Fatalf("quarry %d: refused while the rock holds", k+1)
		}
	}
	if v.CarryStone != 1 {
		t.Fatalf("6 quarry ticks gave %d stone, want 1 without a tool", v.CarryStone)
	}
	w = toolWorld(t)
	_, rockStand = loneRockSpot(t, w)
	v = stand(w, rockStand)
	clearHands(w)
	v.Tool = 60
	ticks = 0
	for v.CarryStone != 1 && ticks < 6 {
		if !decide(w, "quarry") {
			t.Fatalf("quarry %d: refused while the rock holds", ticks+1)
		}
		ticks++
	}
	if v.CarryStone != 1 || ticks != 3 {
		t.Fatalf("quarry with a tool took %d ticks for %d stone, want 3 ticks and 1 stone", ticks, v.CarryStone)
	}
	if v.Tool != 59 {
		t.Fatalf("a finished stone spent %d uses, want 1 (Tool %d)", 60-v.Tool, v.Tool)
	}
	// gone after tool_uses, and the work goes on without it
	w = toolWorld(t)
	w.Rules().Set("tool_uses", 1)
	_, rockStand = loneRockSpot(t, w)
	v = stand(w, rockStand)
	clearHands(w)
	v.Tool = 1
	for k := 0; k < 3; k++ {
		if !decide(w, "quarry") {
			t.Fatalf("quarry %d: refused", k+1)
		}
	}
	if v.Tool != 0 || v.CarryStone != 1 {
		t.Fatalf("one stone left Tool %d and %d stone, want 0 and 1", v.Tool, v.CarryStone)
	}
	for k := 0; k < 6; k++ { // the same rock, now without a tool
		if !decide(w, "quarry") {
			t.Fatalf("quarry %d without a tool: refused", k+1)
		}
	}
	if v.CarryStone != 2 || v.Tool != 0 {
		t.Fatalf("the work went on with %d stone and Tool %d, want 2 stone and no tool", v.CarryStone, v.Tool)
	}

	// --- the pit's door: 10 ticks give 1 stone without a tool, 5 with one ---
	w = toolWorld(t)
	w.rockAt = map[int]int{}
	feedFields(w)
	pi := buildPitFromWood(t, w)
	b := &w.buildings[pi]
	v = stand(w, (b.Y+2)*w.size+b.X) // the door tile
	clearHands(w)
	for k := 0; k < 10; k++ {
		if !decide(w, "quarry") {
			t.Fatalf("pit quarry %d: refused", k+1)
		}
	}
	if v.CarryStone != 1 {
		t.Fatalf("10 pit ticks gave %d stone, want 1 without a tool", v.CarryStone)
	}
	w = toolWorld(t)
	w.rockAt = map[int]int{}
	feedFields(w)
	pi = buildPitFromWood(t, w)
	b = &w.buildings[pi]
	v = stand(w, (b.Y+2)*w.size+b.X)
	clearHands(w)
	v.Tool = 60
	ticks = 0
	for v.CarryStone != 1 && ticks < 10 {
		if !decide(w, "quarry") {
			t.Fatalf("pit quarry %d: refused", ticks+1)
		}
		ticks++
	}
	if v.CarryStone != 1 || ticks != 5 {
		t.Fatalf("pit quarry with a tool took %d ticks for %d stone, want 5 ticks and 1 stone", ticks, v.CarryStone)
	}
	if v.Tool != 59 {
		t.Fatalf("a finished pit stone spent %d uses, want 1 (Tool %d)", 60-v.Tool, v.Tool)
	}

	// --- harvest: a farmer with a tool plants the square again in the same
	// tick as the harvest ---
	w = hamlet(t, 20, 1)
	w.Rules().Set("town", 1)
	fi := w.fieldAt(9, 50)
	w.field[fi].Planted, w.field[fi].Growth = true, CropRipeTicks
	v = stand(w, 50*w.size+9)
	clearHands(w)
	if !decide(w, "harvest") {
		t.Fatal("the ripe harvest was refused")
	}
	if v.Carry != 10 || w.field[fi].Planted {
		t.Fatalf("harvest gave %d carry and left planted %v, want 10 and a bare square without a tool", v.Carry, w.field[fi].Planted)
	}
	w.field[fi].Planted, w.field[fi].Growth = true, CropRipeTicks
	v = stand(w, 50*w.size+9)
	clearHands(w)
	v.Tool = 60
	if !decide(w, "harvest") {
		t.Fatal("the second ripe harvest was refused")
	}
	if v.Carry != 10 || !w.field[fi].Planted || w.field[fi].Growth != 0 || v.Tool != 59 {
		t.Fatalf("harvest with a tool: carry %d, planted %v growth %d, Tool %d — want 10, true, 0, 59 (the square planted again in the same tick)", v.Carry, w.field[fi].Planted, w.field[fi].Growth, v.Tool)
	}
	// gone after tool_uses, and the harvest goes on without it
	w.Rules().Set("tool_uses", 1)
	v.Tool = 1
	w.field[fi].Planted, w.field[fi].Growth = true, CropRipeTicks
	clearHands(w)
	if !decide(w, "harvest") {
		t.Fatal("the third harvest was refused")
	}
	if v.Tool != 0 || w.field[fi].Planted {
		t.Fatalf("the last use left Tool %d and planted %v, want 0 and no replant — the tool is gone", v.Tool, w.field[fi].Planted)
	}
	w.field[fi].Planted, w.field[fi].Growth = true, CropRipeTicks
	clearHands(w)
	if !decide(w, "harvest") || v.Carry != 10 {
		t.Fatalf("the harvest went on without a tool: carry %d", v.Carry)
	}

	// --- a farmer beside a store takes one the same way ---
	w = hamlet(t, 20, 1)
	w.Rules().Set("town", 1)
	sh = w.buildings[0] // the storehouse (meadow's, at 30,30)
	if sh.Kind != "storehouse" {
		t.Fatalf("buildings[0] is %q, want storehouse", sh.Kind)
	}
	standTile = besideStore(w, sh)
	if standTile < 0 {
		t.Fatal("no tile beside the storehouse")
	}
	w.field = append(w.field, FieldTile{X: standTile % MapSize, Y: standTile / MapSize, Planted: true, Growth: CropRipeTicks})
	fi = w.fieldAt(standTile%MapSize, standTile/MapSize)
	v = stand(w, standTile)
	clearHands(w)
	w.village.Tools = 1
	if !decide(w, "harvest") {
		t.Fatal("the harvest beside the store was refused")
	}
	if v.Tool != 59 || w.village.Tools != 0 || !w.field[fi].Planted {
		t.Fatalf("the farmer took one: Tool %d, %d in store, planted %v — want 59, 0, true", v.Tool, w.village.Tools, w.field[fi].Planted)
	}

	// --- build: 12 work without a tool, 6 with one; every 4 work a use ---
	w = toolWorld(t)
	v = stand(w, 40*w.size+40)
	if w.siteAdjacentTo(40*w.size+40) >= 0 {
		t.Fatal("tile 40,40 already stands beside a site")
	}
	si := siteAt(t, w, v)
	clearHands(w)
	for k := 0; k < 12 && !w.buildings[si].Done; k++ {
		if !decide(w, "build") {
			t.Fatalf("build %d: refused", k+1)
		}
	}
	if !w.buildings[si].Done || w.buildings[si].Work != 12 {
		t.Fatalf("the site finished with work %d (done %v), want 12 and done without a tool", w.buildings[si].Work, w.buildings[si].Done)
	}
	w = toolWorld(t)
	v = stand(w, 40*w.size+40)
	si = siteAt(t, w, v)
	clearHands(w)
	v.Tool = 60
	ticks = 0
	for !w.buildings[si].Done && ticks < 12 {
		if !decide(w, "build") {
			t.Fatalf("build %d: refused", ticks+1)
		}
		ticks++
	}
	if !w.buildings[si].Done || ticks != 6 {
		t.Fatalf("build with a tool took %d ticks (done %v), want 6", ticks, w.buildings[si].Done)
	}
	if v.Tool != 57 {
		t.Fatalf("12 work spent %d uses, want 3 (Tool %d)", 60-v.Tool, v.Tool)
	}
	// gone after tool_uses mid-build, and the build goes on without it
	w = toolWorld(t)
	w.Rules().Set("tool_uses", 2)
	v = stand(w, 40*w.size+40)
	si = siteAt(t, w, v)
	clearHands(w)
	v.Tool = 2
	for k := 0; k < 4 && v.Tool > 0; k++ { // work 2,4,6,8 — the uses go at 4 and 8
		if !decide(w, "build") {
			t.Fatalf("build %d: refused", k+1)
		}
	}
	if v.Tool != 0 {
		t.Fatalf("Tool %d after 8 work with tool_uses 2, want 0 — the tool is gone", v.Tool)
	}
	for k := 0; k < 4 && !w.buildings[si].Done; k++ { // work 9..12 without a tool
		if !decide(w, "build") {
			t.Fatalf("build %d without a tool: refused", k+1)
		}
	}
	if !w.buildings[si].Done {
		t.Fatal("the build did not go on without the tool")
	}
}
