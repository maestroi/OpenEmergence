package sim

import (
	"slices"
	"testing"
)

// bridgeMeadow is a stone village with a one-wide river down x=32, y=28..31
// between the store (west) and a house (east), nothing wanted.
func bridgeMeadow(t *testing.T) *World {
	t.Helper()
	w := meadow(t)
	w.buildings[0].X, w.buildings[0].Y = 20, 20 // the store stays west of the river
	w.villagers[0].X, w.villagers[0].Y = 22, 22
	w.stage = 1
	w.SetRule("evolve", 1)
	w.SetRule("bridges", 1)
	w.SetRule("bridge_work", 3)
	w.SetRule("bridge_workers", 2)
	w.SetRule("bridge_min_saved", 1)
	w.SetRule("bridge_gap", 0)
	w.SetRule("stone_reserve", 10)
	w.SetRule("bridge_wood_reserve", 10)
	for y := 28; y <= 31; y++ {
		w.tiles[y*MapSize+32] = Water
	}
	w.buildings = append(w.buildings, Building{Kind: "house", X: 44, Y: 30, Done: true})
	w.villagers[0].Home = 1
	for k := 0; k < 20; k++ {
		addBush(w, 5+k, 5)   // west of the river
		addBush(w, 40+k, 5)  // east of the river, so a crossing saves steps
		addBush(w, 40+k, 45) // east, on the far shore
	}
	w.village = Village{Food: 500, Wood: 500, Stone: 500}
	if got := w.lacks(); got != "" {
		t.Fatalf("bridge meadow wants %s, want nothing", got)
	}
	return w
}

func riverLine() []int {
	return []int{28*MapSize + 32, 29*MapSize + 32, 30*MapSize + 32, 31*MapSize + 32}
}

func TestBridgeCandidatesRiver(t *testing.T) {
	w := bridgeMeadow(t)
	cands := w.bridgeCandidates()
	// The four-square line down the river, plus a one-square crossing
	// at each square east-west.
	want := append([][]int{riverLine()}, [][]int{
		{28*MapSize + 32}, {29*MapSize + 32}, {30*MapSize + 32}, {31*MapSize + 32},
	}...)
	if len(cands) != len(want) {
		t.Fatalf("candidates %v, want %v", cands, want)
	}
	for _, c := range cands {
		if len(c) > w.Rule("bridge_max") {
			t.Fatalf("candidate %v longer than bridge_max", c)
		}
		for _, tile := range c {
			grassNext := false
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				if w.tiles[(tile/MapSize+d[1])*MapSize+tile%MapSize+d[0]] == Grass {
					grassNext = true
				}
			}
			if !grassNext {
				t.Fatalf("candidate %v has a square with no grass beside it", c)
			}
		}
	}
	// A wide lake offers no crossing with grass at both ends.
	w2 := bridgeMeadow(t)
	for y := 20; y <= 39; y++ {
		for x := 20; x <= 39; x++ {
			w2.tiles[y*MapSize+x] = Water
		}
	}
	if got := w2.bridgeCandidates(); len(got) != 0 {
		t.Fatalf("lake candidates %v, want none", got)
	}
}

func TestBridgeGates(t *testing.T) {
	w := bridgeMeadow(t)
	if !w.bridgesWanted() {
		t.Fatal("ready meadow does not want a bridge")
	}
	for name, mutate := range map[string]func(*World){
		"rule off":         func(w *World) { w.SetRule("bridges", 0) },
		"before village":   func(w *World) { w.stage = 0 },
		"house wanted":     func(w *World) { w.buildings = append(w.buildings, Building{Kind: "house", X: 10, Y: 40}) },
		"wood at reserve":  func(w *World) { w.village.Wood = w.Rule("bridge_wood_reserve") },
		"stone at reserve": func(w *World) { w.village.Stone = w.Rule("stone_reserve") },
		"max built":        func(w *World) { w.SetRule("bridge_max_total", 0) },
	} {
		t.Run(name, func(t *testing.T) {
			m := bridgeMeadow(t)
			mutate(m)
			if m.bridgesWanted() {
				t.Fatal("bridges wanted, want gated off")
			}
		})
	}
}

// buildSquare works one square of the plan from grass beside it, until it stands.
func buildSquare(t *testing.T, w *World, tile int) {
	t.Helper()
	v := &w.villagers[0]
	v.workKind, v.bridgeTile = "bridge", tile
	for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		if w.tiles[(tile/MapSize+d[1])*MapSize+tile%MapSize+d[0]] == Grass {
			v.X, v.Y = tile%MapSize+d[0], tile/MapSize+d[1]
			break
		}
	}
	v.CarryWood, v.CarryStone = 3*w.Rule("bridge_wood"), 3*w.Rule("bridge_stone")
	for k := 0; k < w.Rule("bridge_work"); k++ {
		if act := w.bridgeWork(0); act != "bridge" {
			t.Fatalf("square %d tick %d: act %q, want bridge", tile, k, act)
		}
	}
	if !w.bridgeDone(tile) {
		t.Fatalf("square %d not done", tile)
	}
}

// A crossing whose far side holds only empty shore squares is not
// planned: people walk to the nearest shore, which is already on the
// home side, and no bush, rock or field lies across.
func TestBridgeNoPlanForEmptyShore(t *testing.T) {
	w := bridgeMeadow(t)
	for t := range w.bushAt {
		if t%MapSize >= 32 { // keep only the west bushes
			delete(w.bushAt, t)
		}
	}
	w.buildings[len(w.buildings)-1].X = 20 // the house stands west too
	if plan := w.planBridge(); plan != nil {
		t.Fatalf("plan %+v over an empty shore, want none", plan)
	}
}

func TestBridgePlansAndBuilds(t *testing.T) {
	w := bridgeMeadow(t)
	// The nearest bush must lie across the river: with the west bushes
	// gone, the nearest bush is on the far shore and a crossing really
	// shortens the walk to it.
	for t := range w.bushAt {
		if t/MapSize == 5 && t%MapSize < 32 {
			delete(w.bushAt, t)
		}
	}
	w.bushes = w.bushes[:0]
	for t := range w.bushAt {
		w.bushes = append(w.bushes, Bush{X: t % MapSize, Y: t / MapSize, Berries: 3})
	}
	plan := w.planBridge()
	if plan == nil || plan.Saved <= 0 {
		t.Fatalf("plan %+v, want a measured plan saving steps", plan)
	}
	w.bridge = plan
	for _, tile := range plan.Tiles {
		buildSquare(t, w, tile)
	}
	if len(w.bridges) != 1 || !w.bridges[0].Done || !slices.Equal(w.bridges[0].Tiles, plan.Tiles) {
		t.Fatalf("bridges %+v, want the plan finished", w.bridges)
	}
	if w.bridge != nil {
		t.Fatal("plan still open after its last square")
	}
	found := false
	for _, e := range w.feed {
		if e.Reason == "The first bridge is built." {
			found = true
		}
	}
	if !found {
		t.Error("no first-bridge line in the feed")
	}
	for _, d := range w.Discoveries() {
		if d.Key == "bridges" && d.Found && d.Day == 1 {
			found = true
		}
	}
	if !found {
		t.Error("bridges discovery not found on day 1")
	}
	if !w.discoveryPossible("bridges") {
		t.Error("bridges discovery not possible with the rule on")
	}
}

func TestBridgeSearchSeesDoneOnly(t *testing.T) {
	w := bridgeMeadow(t)
	from, dest := 20*MapSize+20, 34*MapSize+50
	_, cost, _ := w.search([]int{from}, nil)
	without := cost[dest]
	if without < 0 {
		t.Fatal("east shore unreachable without a bridge")
	}
	w.bridgeHyp = map[int]bool{}
	for _, tile := range riverLine() {
		w.bridgeHyp[tile] = true
	}
	_, cost, _ = w.search([]int{from}, nil)
	if cost[dest] >= without {
		t.Fatalf("measured cost %d, want below the %d without", cost[dest], without)
	}
	w.bridgeHyp = nil
	if w.passable(32, 30) {
		t.Fatal("water passable before the bridge stands")
	}
	w.bridgeTiles = map[int]bool{}
	for _, tile := range riverLine() {
		w.bridgeTiles[tile] = true
	}
	if !w.passable(32, 30) {
		t.Fatal("bridge square not passable once it stands")
	}
	_, cost, _ = w.search([]int{from}, nil)
	if cost[dest] >= without {
		t.Fatalf("built cost %d, want below the %d without", cost[dest], without)
	}
	if got := w.Paths(); got != nil {
		t.Fatalf("Paths() %v, want nil with nothing worn", got)
	}
}

func TestBridgeLandsSeesDoneOnly(t *testing.T) {
	w := bridgeMeadow(t)
	// Water rows block the way round the river's ends, leaving the
	// bridge line the only way east.
	for _, y := range []int{27, 32} {
		for x := 0; x < MapSize; x++ {
			if x != 32 {
				w.tiles[y*MapSize+x] = Water
			}
		}
	}
	west, east := 30*MapSize+20, 34*MapSize+50
	if w.lands()[west] == w.lands()[east] {
		t.Fatal("shores in one land before the bridge stands")
	}
	w.bridgeTiles = map[int]bool{}
	for _, tile := range riverLine() {
		w.bridgeTiles[tile] = true
	}
	w.landAt, w.landOf = -1, nil // lands() would otherwise reuse the cached pieces
	if w.lands()[west] != w.lands()[east] {
		t.Fatal("shores still separate after the bridge stands")
	}
}

// A bridge square finished through bridgeWork, not by poking
// bridgeTiles, must drop the lands() cache itself: passability
// changes without any tile changing, so the cache keyed on the
// tiles alone would keep the shores separate (and a save and load,
// which starts with an empty cache, would disagree with the
// unloaded world).
func TestBridgeLandsCacheDroppedWhenSquareStands(t *testing.T) {
	w := bridgeMeadow(t)
	// Water rows block the way round the river's ends, leaving the
	// bridge line the only way east.
	for _, y := range []int{27, 32} {
		for x := 0; x < MapSize; x++ {
			if x != 32 {
				w.tiles[y*MapSize+x] = Water
			}
		}
	}
	west, east := 30*MapSize+20, 34*MapSize+50
	if w.lands()[west] == w.lands()[east] {
		t.Fatal("shores in one land before the bridge stands")
	}
	w.bridge = &Bridge{Tiles: riverLine()}
	for _, tile := range riverLine() {
		buildSquare(t, w, tile)
	}
	if w.lands()[west] != w.lands()[east] {
		t.Fatal("shores still separate after the bridge stands through bridgeWork")
	}
}

func TestBridgeTakeKeepsReserves(t *testing.T) {
	w := bridgeMeadow(t)
	w.bridge = &Bridge{Tiles: riverLine()}
	v := &w.villagers[0]
	atStore := false
	for y := 0; y < MapSize && !atStore; y++ {
		for x := 0; x < MapSize; x++ {
			if w.nextToStorehouse(y*MapSize + x) {
				v.X, v.Y, atStore = x, y, true
			}
		}
	}
	if !atStore {
		t.Fatal("no square beside the store")
	}
	w.village.Wood, w.village.Stone = 11, 11
	v.CarryWood, v.CarryStone = 0, 0
	if act := w.bridgeTake(0); act != "take" {
		t.Fatalf("act %q, want take", act)
	}
	if w.village.Wood < w.Rule("bridge_wood_reserve") || w.village.Stone < w.Rule("stone_reserve") {
		t.Fatalf("store below reserve: wood %d stone %d", w.village.Wood, w.village.Stone)
	}
	// At the reserve, nothing more is taken.
	v.CarryWood, v.CarryStone = 0, 0
	if act := w.bridgeTake(0); act != "" {
		t.Fatalf("act %q at the reserve, want none", act)
	}
}

func TestBridgeGapExcludesNear(t *testing.T) {
	w := bridgeMeadow(t)
	w.SetRule("bridge_gap", 6)
	w.bridges = []Bridge{{Tiles: riverLine(), Done: true, Saved: 10}}
	if !w.bridgeNear(28*MapSize + 30) {
		t.Fatal("square beside a bridge not near it")
	}
	w.SetRule("bridge_gap", 0)
	if w.bridgeNear(28*MapSize + 30) {
		t.Fatal("square near with the gap rule 0")
	}
}

func TestBridgeSaveLoadHash(t *testing.T) {
	w := bridgeMeadow(t)
	w.bridgeTiles = map[int]bool{}
	for _, tile := range riverLine() {
		w.bridgeTiles[tile] = true
	}
	w.bridges = []Bridge{{Tiles: riverLine(), Done: true, Saved: 42}}
	w.bridge = &Bridge{Tiles: []int{40*MapSize + 32}, Saved: 7}
	w.bridgeWorkBank = map[int]int{40*MapSize + 32: 2}
	v := &w.villagers[0]
	v.workKind, v.bridgeTile = "bridge", 40*MapSize+32
	wantHash := w.StateHash()
	doc := w.Snapshot()
	back, err := LoadSave(doc)
	if err != nil {
		t.Fatal(err)
	}
	if back.StateHash() != wantHash {
		t.Fatalf("loaded hash %#x, want %#x", back.StateHash(), wantHash)
	}
	if got := back.Bridges(); len(got) != 1 || !slices.Equal(got[0], riverLine()) {
		t.Fatalf("loaded Bridges() %v, want the river line", got)
	}
	if back.bridge == nil || !slices.Equal(back.bridge.Tiles, []int{40*MapSize + 32}) {
		t.Fatalf("loaded plan %+v, want it resumed", back.bridge)
	}
	if back.bridgeWorkBank[40*MapSize+32] != 2 {
		t.Fatalf("loaded bank %v, want 2 on the square", back.bridgeWorkBank)
	}
	if back.villagers[0].bridgeTile != 40*MapSize+32 {
		t.Fatalf("loaded bridgeTile %d, want the claimed square", back.villagers[0].bridgeTile)
	}
	// The hash carries the bridges only with the rule on: with it off,
	// clearing the bridge state changes nothing.
	off := bridgeMeadow(t)
	off.SetRule("bridges", 0)
	off.bridgeTiles = map[int]bool{riverLine()[0]: true}
	off.bridges = []Bridge{{Tiles: riverLine(), Done: true, Saved: 42}}
	before := off.StateHash()
	off.bridgeTiles, off.bridges = nil, nil
	if off.StateHash() != before {
		t.Fatal("hash moved by bridge state with the rule off")
	}
}

func TestBridgeRuleOffIsOldGame(t *testing.T) {
	a, b := bridgeMeadow(t), bridgeMeadow(t)
	a.stage, b.stage = 0, 0 // before the stage the rule counts from
	b.SetRule("bridges", 0)
	for range 50 {
		a.Tick()
		b.Tick()
	}
	if a.StateHash() != b.StateHash() {
		t.Fatal("bridges on changes the hash before the stage gate")
	}
	b.stage = 1
	if b.Bridges() != nil || b.bridgeDone(riverLine()[0]) {
		t.Fatal("bridges visible with the rule off")
	}
}

func TestOldSaveLoadsBridgesOff(t *testing.T) {
	doc := bridgeMeadow(t).Snapshot()
	doc.RulesFormat = 0 // a pre-change save: only changed rules recorded
	doc.Rules = nil
	w, err := LoadSave(doc)
	if err != nil {
		t.Fatal(err)
	}
	if w.Rule("bridges") != 0 {
		t.Fatalf("old save loads bridges=%d, want 0", w.Rule("bridges"))
	}
}
