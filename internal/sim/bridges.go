package sim

import "slices"

// Bridge is one straight line of water squares being built or built.
// Saved is the steps it was measured to save on the ways people walk.
type Bridge struct {
	Tiles []int
	Done  bool
	Saved int
}

// The rule `bridges`: from the stone village stage on, the village builds a
// bridge where the water makes ways long. A bridge is one straight line of
// water squares with land at both ends, at most `bridge_max` squares long,
// costing `bridge_wood` wood and `bridge_stone` stone and `bridge_work`
// ticks of work per square. A square is worked from the land beside it, the
// way a building is worked from its door. Only a finished bridge is walked:
// it counts as a path square for the quickest-way search (cost 100) and for
// `passable`, so `lands` and every search see the far land once it stands,
// and not before. Nothing is built on it — a building needs grass, and the
// ring around a building needs grass too.
//
// Where: measured, not guessed. A candidate is judged by the steps it saves
// on ways people really walk — from every house and store door to field,
// bush and rock squares, and to the nearest tree and shore square —
// against the same costs without it. Field, bush and rock squares are
// distinct errands worth summing over; tree and shore squares are not:
// people walk to the nearest tree or shore, so only the nearest of each
// counts, else a crossing scores for hundreds of empty shoreline
// squares nobody ever walks to. Below `bridge_min_saved` steps there
// is no bridge, never two bridges within `bridge_gap`, and at most
// `bridge_max_total` bridges. Bridges are
// the last thing a village spends wood and stone on: only with food not
// short, no home, store, well, archive or school wanted or being built, and
// the store above `bridge_wood_reserve` wood and `stone_reserve` stone,
// and before stone paths. With the rule 0 nothing here runs and the game
// is the one before this change.

func (w *World) bridgesOn() bool {
	return w.ruleAt(ruleBridges) > 0 && w.layoutOn() && w.evolveOn() && w.stage >= 1
}

// bridgeDone reports whether t is a square of a finished bridge.
func (w *World) bridgeDone(t int) bool { return w.bridgeTiles[t] && w.bridgesOn() }

// bridgeTry reports whether t is a square of the bridge being measured
// (nil between measurements).
func (w *World) bridgeTry(t int) bool { return w.bridgeHyp[t] }

// Bridges lists the finished bridges, each as its squares in order.
func (w *World) Bridges() (out [][]int) {
	if !w.bridgesOn() {
		return nil
	}
	for _, b := range w.bridges {
		out = append(out, slices.Clone(b.Tiles))
	}
	return out
}

// bridgesWanted reports whether anybody may start a new bridge now. The
// answer is cached for the tick: lacks() is not cheap, and every idle
// villager asks.
func (w *World) bridgesWanted() bool {
	if w.bridgeWantedTick == w.tick {
		return w.bridgeWantedVal
	}
	w.bridgeWantedTick = w.tick
	w.bridgeWantedVal = w.bridgesWantedNow()
	return w.bridgeWantedVal
}

func (w *World) bridgesWantedNow() bool {
	if !w.bridgesOn() || w.short() {
		return false
	}
	for _, b := range w.buildings { // never while one of these is being built
		if !b.Done && slices.Contains([]string{"house", "storehouse", "well", "archive", "school"}, b.Kind) {
			return false
		}
	}
	switch l := w.lacks(); l {
	case "house", "storehouse", "well", "archive", "school":
		return false
	}
	if w.village.Wood <= w.Rule("bridge_wood_reserve") || w.village.Stone <= w.Rule("stone_reserve") {
		return false
	}
	if len(w.bridges) >= w.Rule("bridge_max_total") {
		return false
	}
	return true
}

func (w *World) bridgeWorkersNow() int {
	n := 0
	for i := range w.villagers {
		if v := &w.villagers[i]; !v.Dead && v.workKind == "bridge" {
			n++
		}
	}
	return n
}

// bridgeNear reports whether t lies within bridge_gap (Manhattan) of any
// square of a finished or planned bridge, other than the plan itself.
func (w *World) bridgeNear(t int) bool {
	gap := w.Rule("bridge_gap")
	if gap <= 0 {
		return false
	}
	x, y := t%w.size, t/w.size
	near := func(tiles []int) bool {
		for _, u := range tiles {
			if abs(x-u%w.size)+abs(y-u/w.size) <= gap {
				return true
			}
		}
		return false
	}
	for _, b := range w.bridges {
		if near(b.Tiles) {
			return true
		}
	}
	return false
}

// bridgeCandidates enumerates the straight lines of water with grass at
// both ends, in scan order: eastward then southward, shortest first. The
// grass ends make a sub-run of a longer water stretch fail, so each
// crossing appears once, at its full width.
func (w *World) bridgeCandidates() (out [][]int) {
	walls := w.blocked()
	land := func(t int) bool {
		return t >= 0 && t < len(w.tiles) && w.tiles[t] == Grass && !walls[t] && !w.bridgeDone(t)
	}
	for y := 0; y < w.size; y++ {
		for x := 0; x < w.size; x++ {
			t := y*w.size + x
			if w.tiles[t] != Water || w.bridgeDone(t) {
				continue
			}
			for _, d := range [][2]int{{1, 0}, {0, 1}} {
				// before the first square: step back along d
				bx, by := x-d[0], y-d[1]
				if bx < 0 || by < 0 || bx >= w.size || by >= w.size || !land(by*w.size+bx) {
					continue
				}
				for n := 0; n < w.Rule("bridge_max"); n++ {
					ex, ey := x+d[0]*n, y+d[1]*n
					if ex >= w.size || ey >= w.size {
						break
					}
					if w.tiles[ey*w.size+ex] != Water || w.bridgeDone(ey*w.size+ex) {
						break
					}
					ax, ay := x+d[0]*(n+1), y+d[1]*(n+1)
					if ax < 0 || ay < 0 || ax >= w.size || ay >= w.size || !land(ay*w.size+ax) {
						continue
					}
					// Every square must be workable from land beside it:
					// a square ringed by water alone can never be built.
					workable := true
					for k := 0; k <= n; k++ {
						sx, sy := x+d[0]*k, y+d[1]*k
						ok := false
						for _, dd := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
							if nx, ny := sx+dd[0], sy+dd[1]; nx >= 0 && ny >= 0 && nx < w.size && ny < w.size && land(ny*w.size+nx) {
								ok = true
								break
							}
						}
						if !ok {
							workable = false
							break
						}
					}
					if !workable {
						continue
					}
					line := make([]int, n+1)
					for k := 0; k <= n; k++ {
						line[k] = (y+d[1]*k)*w.size + x + d[0]*k
					}
					out = append(out, line)
				}
			}
		}
	}
	return out
}

// bridgeAnchors are the doors bridges save walking from: houses and
// storehouses that stand.
func (w *World) bridgeAnchors() (out []int) {
	seen := map[int]bool{}
	for _, b := range w.buildings {
		if b.Done && (b.Kind == "house" || b.Kind == "storehouse") {
			if d := w.doorTile(b); !seen[d] {
				seen[d] = true
				out = append(out, d)
			}
		}
	}
	return out
}

// bridgeDestinations marks, by kind, the squares people really walk to:
// field squares, bushes, rocks, grass next to a tree, and shore squares.
// The first three kinds are summed over; tree and shore are measured to
// the nearest square only (see bridgeRank).
func (w *World) bridgeDestinations() (kinds [][]bool) {
	mark := func() []bool { return make([]bool, len(w.tiles)) }
	field, bush, rock, tree, shore := mark(), mark(), mark(), mark(), mark()
	for _, f := range w.field {
		field[f.Y*w.size+f.X] = true
	}
	for t := range w.bushAt {
		bush[t] = true
	}
	for t := range w.rockAt {
		rock[t] = true
	}
	for t := range w.tiles {
		if w.tiles[t] == Grass {
			if w.adjacentTree(t) >= 0 {
				tree[t] = true
			}
			if w.nextToWater(t) {
				shore[t] = true
			}
		}
	}
	return [][]bool{field, bush, rock, tree, shore}
}

// nearestCost is the cheapest cost to any square of dest, or -1 when
// none is reachable.
func nearestCost(cost []int32, dest []bool) int32 {
	best := int32(-1)
	for t, d := range dest {
		if d && cost[t] >= 0 && (best < 0 || cost[t] < best) {
			best = cost[t]
		}
	}
	return best
}

// bridgeRank measures every candidate against the costs without a bridge
// and returns them best first: steps saved from house and store doors to
// field, bush and rock squares (summed over every square) and to the
// nearest tree and shore square, then fewer squares, then the lowest
// first square. Tree and shore kinds are last in bridgeDestinations.
func (w *World) bridgeRank() []Bridge {
	anchors := w.bridgeAnchors()
	if len(anchors) == 0 {
		return nil
	}
	dest := w.bridgeDestinations()
	var base [][]int32
	var baseMins [][]int32 // nearest cost without a bridge, for tree/shore kinds
	for _, a := range anchors {
		_, c, _ := w.search([]int{a}, nil)
		base = append(base, slices.Clone(c))
		mins := make([]int32, 2) // tree, shore: the last two kinds
		for k := range mins {
			mins[k] = nearestCost(c, dest[len(dest)-2+k])
		}
		baseMins = append(baseMins, mins)
	}
	w.bridgeHyp = map[int]bool{}
	defer func() { w.bridgeHyp = nil }()
	measure := func(line []int, use []int) (saved int) {
		for _, t := range line {
			w.bridgeHyp[t] = true
		}
		for _, ai := range use {
			_, c, _ := w.search([]int{anchors[ai]}, nil)
			for k := 0; k < len(dest)-2; k++ { // field, bush, rock: every square
				for t, d := range dest[k] {
					if d && base[ai][t] >= 0 && c[t] >= 0 && c[t] < base[ai][t] {
						saved += int(base[ai][t] - c[t])
					}
				}
			}
			for k, d := range dest[len(dest)-2:] { // tree, shore: nearest only
				if hyp := nearestCost(c, d); baseMins[ai][k] >= 0 && hyp >= 0 && hyp < baseMins[ai][k] {
					saved += int(baseMins[ai][k] - hyp)
				}
			}
		}
		for _, t := range line {
			delete(w.bridgeHyp, t)
		}
		return saved / w.Rule("path_speed")
	}
	// First pass against one door only, then measure the best few
	// against every door: measuring every crossing from every door
	// costs more than the bridge is worth.
	var quick []Bridge
	for _, line := range w.bridgeCandidates() {
		near := false
		for _, t := range line {
			if w.bridgeNear(t) {
				near = true
				break
			}
		}
		if !near {
			quick = append(quick, Bridge{Tiles: line, Saved: measure(line, []int{0})})
		}
	}
	slices.SortFunc(quick, func(a, b Bridge) int { return b.Saved - a.Saved })
	var out []Bridge
	for _, q := range quick {
		if len(out) >= 5 {
			break
		}
		all := make([]int, len(anchors))
		for i := range all {
			all[i] = i
		}
		out = append(out, Bridge{Tiles: q.Tiles, Saved: measure(q.Tiles, all)})
	}
	slices.SortFunc(out, func(a, b Bridge) int {
		if a.Saved != b.Saved {
			return b.Saved - a.Saved
		}
		if len(a.Tiles) != len(b.Tiles) {
			return len(a.Tiles) - len(b.Tiles)
		}
		return a.Tiles[0] - b.Tiles[0]
	})
	return out
}

// planBridge returns the best candidate, or nil below bridge_min_saved.
// It runs at most once every few days: the water does not move, and
// measuring every crossing costs more than a bridge is worth daily.
func (w *World) planBridge() *Bridge {
	if w.bridge != nil || w.tick-w.bridgeChecked < 3*DayTicks {
		return w.bridge
	}
	w.bridgeChecked = w.tick
	ranked := w.bridgeRank()
	if len(ranked) == 0 || ranked[0].Saved < w.Rule("bridge_min_saved") {
		return nil
	}
	b := ranked[0]
	return &b
}

// bridgeTake takes the wood and stone for the squares of the plan still
// to build, in one load, from the store, keeping both reserves.
func (w *World) bridgeTake(i int) string {
	v := &w.villagers[i]
	if !w.nextToStorehouse(v.Y*w.size + v.X) {
		if x, y, ok := w.find(i, w.nextToStorehouse); ok {
			w.walkTo(i, x, y, "")
		}
		return ""
	}
	undone := 1
	if w.bridge != nil {
		undone = 0
		for _, t := range w.bridge.Tiles {
			if !w.bridgeDone(t) {
				undone++
			}
		}
	}
	wood := min(w.Rule("bridge_wood")*undone-v.CarryWood, w.Rule("carry_cap")-v.carryTotal())
	stone := min(w.Rule("bridge_stone")*undone-v.CarryStone, w.Rule("carry_cap")-v.carryTotal()-wood)
	if wood > 0 && w.village.Wood > w.Rule("bridge_wood_reserve") {
		wood = min(wood, w.village.Wood-w.Rule("bridge_wood_reserve"))
	} else {
		wood = 0
	}
	if stone > 0 && w.village.Stone > w.Rule("stone_reserve") {
		stone = min(stone, w.village.Stone-w.Rule("stone_reserve"))
	} else {
		stone = 0
	}
	if wood == 0 && stone == 0 {
		return ""
	}
	w.village.Wood, v.CarryWood = w.village.Wood-wood, v.CarryWood+wood
	w.village.Stone, v.CarryStone = w.village.Stone-stone, v.CarryStone+stone
	v.Action = "take"
	return "take"
}

// bridgeBeside reports whether t stands on land beside bridge square u.
// walls is the map's blocked() for this call: find tests it on every
// square, and blocked() rebuilds the whole map each time.
func (w *World) bridgeBeside(t, u int, walls []bool) bool {
	return w.tiles[t] == Grass && !walls[t] &&
		(abs(t%w.size-u%w.size)+abs(t/w.size-u/w.size) == 1)
}

// bridgeWork is one tick of bridge building. It reports the action done,
// or "" with a path when a walk has begun, like stoneWork.
func (w *World) bridgeWork(i int) string {
	v := &w.villagers[i]
	if v.IsChild || v.shift.Do == "teacher" || v.Job == "teacher" || !w.bridgesOn() {
		if v.workKind == "bridge" {
			v.workKind, v.bridgeTile = "", -1
		}
		return ""
	}
	if v.bridgeTile >= 0 {
		t := v.bridgeTile
		walls := w.blocked()
		if w.bridgeDone(t) || w.tiles[t] != Water || w.bridge == nil || !slices.Contains(w.bridge.Tiles, t) {
			v.workKind, v.bridgeTile = "", -1
		} else {
			v.workKind = "bridge" // the claim survived, the work was put down
			if v.CarryWood < w.Rule("bridge_wood") || v.CarryStone < w.Rule("bridge_stone") {
				if act := w.bridgeTake(i); act != "" || len(v.path) > 0 {
					return act
				}
				// Beside a store that holds only its reserve: wait for
				// stock above it, keeping the claim (and the spot).
				if w.nextToStorehouse(v.Y*w.size + v.X) {
					return "bridge"
				}
				return ""
			}
			if w.bridgeBeside(v.Y*w.size+v.X, t, walls) {
				v.CarryWood -= w.Rule("bridge_wood")
				v.CarryStone -= w.Rule("bridge_stone")
				if w.bridgeWorkBank == nil {
					w.bridgeWorkBank = map[int]int{}
				}
				w.bridgeWorkBank[t]++
				v.Action = "bridge"
				if w.bridgeWorkBank[t] >= w.Rule("bridge_work") {
					delete(w.bridgeWorkBank, t)
					if w.bridgeTiles == nil {
						w.bridgeTiles = map[int]bool{}
					}
					w.bridgeTiles[t] = true
					// The square is walkable now, but no tile changed:
					// lands() must not reuse the pieces keyed on the
					// tiles alone (speed.go), or the two shores stay
					// separate until a save and load starts afresh.
					w.landAt, w.landOf = -1, nil
					w.finishBridgeTile(t)
				}
				return "bridge"
			}
			if x, y, ok := w.find(i, func(u int) bool { return w.bridgeBeside(u, t, walls) }); ok {
				w.walkTo(i, x, y, "")
			} else {
				v.workKind, v.bridgeTile = "", -1
			}
			return ""
		}
	}
	if !w.bridgesWanted() || w.bridgeWorkersNow() >= w.Rule("bridge_workers") {
		return ""
	}
	if w.bridge == nil {
		w.bridge = w.planBridge()
	}
	if w.bridge == nil {
		return ""
	}
	best, bestDist := -1, 1<<30
	for _, t := range w.bridge.Tiles {
		if w.bridgeDone(t) {
			continue
		}
		claimed := false
		for j := range w.villagers {
			if j != i && !w.villagers[j].Dead && w.villagers[j].workKind == "bridge" && w.villagers[j].bridgeTile == t {
				claimed = true
				break
			}
		}
		if d := abs(t%w.size-v.X) + abs(t/w.size-v.Y); !claimed && d < bestDist {
			best, bestDist = t, d
		}
	}
	if best < 0 {
		return ""
	}
	v.workKind, v.bridgeTile = "bridge", best
	if v.CarryWood < w.Rule("bridge_wood") || v.CarryStone < w.Rule("bridge_stone") {
		if act := w.bridgeTake(i); act != "" || len(v.path) > 0 {
			return act
		}
		if w.nextToStorehouse(v.Y*w.size + v.X) {
			return "bridge"
		}
		return ""
	}
	return w.bridgeWork(i)
}

// finishBridgeTile closes the plan when its last square stands.
func (w *World) finishBridgeTile(t int) {
	if w.bridge == nil {
		return
	}
	for _, u := range w.bridge.Tiles {
		if !w.bridgeDone(u) {
			return
		}
	}
	b := *w.bridge
	b.Done = true
	w.bridges = append(w.bridges, b)
	w.bridge = nil
	if len(w.bridges) == 1 {
		w.say("The first bridge is built.")
		w.recordFound("bridges", w.tick)
	}
}

// hashBridges adds the bridges and work in flight to the state hash, only
// with the rule on.
func (w *World) hashBridges(h *quickHash) {
	putInt(h, int64(len(w.bridges)))
	for _, b := range w.bridges {
		putInt(h, int64(len(b.Tiles)))
		for _, t := range b.Tiles {
			putInt(h, int64(t))
		}
		putInt(h, int64(b.Saved))
	}
	if w.bridge != nil {
		putInt(h, int64(len(w.bridge.Tiles)))
		for _, t := range w.bridge.Tiles {
			putInt(h, int64(t))
		}
		putInt(h, int64(w.bridge.Saved))
	} else {
		putInt(h, 0)
	}
	keys := make([]int, 0, len(w.bridgeWorkBank))
	for t := range w.bridgeWorkBank {
		keys = append(keys, t)
	}
	slices.Sort(keys)
	putInt(h, int64(len(keys)))
	for _, t := range keys {
		putInt(h, int64(t))
		putInt(h, int64(w.bridgeWorkBank[t]))
	}
}
