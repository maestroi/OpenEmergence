package sim

import (
	"fmt"
	"slices"
	"strings"
)

// The rule `layout`: it matters where a building stands. Buildings block
// walking and are used from their door, squares that people often walk on
// become paths, and a new building goes where it saves the most walking.
// Blocked squares and doors always follow from the buildings that stand now, so
// a building that goes or changes frees its squares by itself.

func (w *World) layoutOn() bool { return w.ruleAt(ruleLayout) > 0 }

func (b *Building) covers(x, y int) bool {
	fw, fh := b.Span()
	return x >= b.X && x < b.X+fw && y >= b.Y && y < b.Y+fh
}

// atDoor reports whether (x,y) is in front of the building: its door is drawn in
// the middle of the south side, over both squares.
func (b *Building) atDoor(x, y int) bool {
	_, fh := b.Span()
	return y == b.Y+fh && b.covers(x, b.Y)
}

// doorTile is the first of the squares at the door.
func (w *World) doorTile(b Building) int {
	_, fh := b.Span()
	return (b.Y+fh)*w.size + b.X
}

// buildingSig is what blocked() reads of one building, kept as the key
// of the last result: a square can only stop being walkable when a
// building moves, burns or becomes a ruin.
type buildingSig struct {
	kind  string
	x, y  int
	burn  bool // Burn > 0
	ruin  bool // Task == "ruin"
	sized bool
}

// blocked marks the squares nobody can walk on because of a building: all but
// the farm plots, from the moment the site opens, and the door squares of a
// burning building and of a ruin (goal-9 M3: no path leads through the flames).
// The search asks for it thousands of times a day, so the last result is
// kept and rebuilt only when a building changes; the key is read off the
// buildings themselves, so a change anywhere invalidates it.
// buildingSigs reads off every building what blocked() reads — kind,
// place, burning, ruin, footprint — into the scratch buffer and
// returns it. A change to any of them changes the key, so a change
// anywhere invalidates the cache. The scratch is reused, so a call
// allocates nothing.
func (w *World) buildingSigs() []buildingSig {
	key := w.blockedScratch[:0]
	for _, b := range w.buildings {
		key = append(key, buildingSig{b.Kind, b.X, b.Y, b.Burn > 0, b.Task == "ruin", b.Sized})
	}
	w.blockedScratch = key
	return key
}

func (w *World) blocked() []bool {
	key := w.buildingSigs()
	if w.blockedCache != nil && w.blockedLayout == w.layoutOn() && slices.Equal(key, w.blockedKey) {
		return w.blockedCache
	}
	out := make([]bool, len(w.tiles))
	if w.layoutOn() {
		for _, b := range w.buildings {
			if b.Kind == "farm_plot" {
				continue
			}
			fw, fh := b.Span()
			for y := b.Y; y < b.Y+fh; y++ {
				for x := b.X; x < b.X+fw; x++ {
					out[y*w.size+x] = true
				}
			}
			if b.Burn > 0 || b.Task == "ruin" {
				for x := 0; x < fw; x++ {
					out[w.doorTile(b)+x] = true
				}
			}
		}
	}
	w.blockedCache, w.blockedKey, w.blockedLayout = out, slices.Clone(key), w.layoutOn()
	return out
}

// Doors lists the squares at the door of building i, none for a farm plot or
// without the rule.
func (w *World) Doors(i int) (out []int) {
	b := w.buildings[i]
	fw, _ := b.Span()
	for x := 0; x < fw && b.Kind != "farm_plot" && w.layoutOn(); x++ {
		out = append(out, w.doorTile(b)+x)
	}
	return out
}

// Paths lists the squares worn to a path, in order; none without the rule.
func (w *World) Paths() (out []int) {
	for t := range w.wear {
		if w.layoutOn() && w.isPath(t) && !w.bridgeDone(t) {
			out = append(out, t)
		}
	}
	slices.Sort(out)
	return out
}

// Reason says in one line why building i stands where it does.
func (w *World) Reason(i int) string {
	switch {
	case !w.buildings[i].Done && w.buildings[i].Task == "ruin": // goal-9 M1
		return fmt.Sprintf("A %s stood here, it burned down on day %d.",
			strings.ReplaceAll(w.buildings[i].Kind, "_", " "), w.buildings[i].Ruined/DayTicks)
	case w.move != nil && w.move.Old == i && w.buildings[i].Task == "":
		return "Moves to a better spot when the new one stands."
	case w.buildings[i].Task == "upgrade":
		return "Built up to a " + stages[w.next(w.buildings[i])].upgrades[w.buildings[i].Kind].name + ", in use meanwhile."
	case w.buildings[i].Task == "demolish":
		return "Taken down, half the material comes back."
	case w.buildings[i].Why != "":
		return w.buildings[i].Why
	case i == 0 && w.buildings[0].Moved == 0:
		return "Here from the start, beside the field."
	}
	return "The nearest free spot to a store."
}

func (w *World) isPath(t int) bool { return w.wear[t] >= w.ruleAt(rulePathSteps) }

// neighbours builds, once, the neighbour squares of every square in
// dirs order — the same order the search loops used to walk, so a
// search that takes neighbours from this table takes the same ways.
func (w *World) neighbours() [][]int {
	if w.nbrs != nil {
		return w.nbrs
	}
	w.nbrs = make([][]int, w.size*w.size)
	for y := 0; y < w.size; y++ {
		for x := 0; x < w.size; x++ {
			var ns []int
			for _, d := range dirs {
				if nx, ny := x+d[0], y+d[1]; nx >= 0 && ny >= 0 && nx < w.size && ny < w.size {
					ns = append(ns, ny*w.size+nx)
				}
			}
			w.nbrs[y*w.size+x] = ns
		}
	}
	return w.nbrs
}

// search looks for the quickest ways from the squares in from, until it comes
// to a square that fits (nil: over the whole map). It returns that square or
// -1, the time to every square it saw (path_speed for a square of grass, 100
// for one of path, crop_cost for a planted square under tidy, -1 for a square
// it did not see) and the square before it. All walking under the rule is
// planned here.
func (w *World) search(from []int, fits func(t int) bool) (end int, cost, prev []int32) {
	if w.cropSearch() {
		return w.searchCrop(from, fits)
	}
	n, walls := len(w.tiles), w.blocked()
	buf := w.spare
	w.spare = nil // whoever is done with the result gives it back
	if buf == nil {
		buf = make([]int32, 3*n)
	}
	cost, prev, enter := buf[:n], buf[n:2*n], buf[2*n:]
	grass, worn := int32(w.ruleAt(rulePathSpeed)), w.ruleAt(rulePathSteps)
	stone := int32(w.ruleAt(ruleStoneSpeed))
	for t := range enter {
		enter[t], cost[t] = grass, -1
	}
	w.markWorn(enter, worn)
	if w.stonePathsOn() {
		for t := range w.stonePaths {
			enter[t] = stone
		}
	}
	// A finished bridge is walked like a path; one being measured is too.
	bridges := w.bridgesOn() // once: rules and stage do not change mid-search
	if bridges {
		for t := range w.bridgeTiles {
			enter[t] = 100
		}
	}
	for t := range w.bridgeHyp {
		enter[t] = 100
	}
	// A step costs one of three numbers (stone < path < grass), so three
	// plain queues stay in order by themselves.
	stones, paths, rest := w.queues[0][:0], w.queues[1][:0], w.queues[2][:0]
	w.queues = [3][]int32{} // fits may search too
	defer func(s, p, r *[]int32) { w.queues = [3][]int32{*s, *p, *r} }(&stones, &paths, &rest)
	nextS, nextP, nextR := 0, 0, 0
	for _, t := range from {
		cost[t] = 0
		paths = append(paths, int32(t))
	}
	tiles, bridgeTiles, bridgeHyp := w.tiles, w.bridgeTiles, w.bridgeHyp
	nbrs := w.neighbours()
	for nextS < len(stones) || nextP < len(paths) || nextR < len(rest) {
		var t int
		switch {
		case nextS < len(stones) && (nextP >= len(paths) || cost[stones[nextS]] <= cost[paths[nextP]]) && (nextR >= len(rest) || cost[stones[nextS]] <= cost[rest[nextR]]):
			t = int(stones[nextS])
			nextS++
		case nextP < len(paths) && (nextR >= len(rest) || cost[paths[nextP]] <= cost[rest[nextR]]):
			t = int(paths[nextP])
			nextP++
		default:
			t = int(rest[nextR])
			nextR++
		}
		if fits != nil && cost[t] > 0 && fits(t) {
			return t, cost, prev
		}
		wallT := walls[t]
		for _, u := range nbrs[t] {
			// out of a building is allowed, into one is not; a finished
			// bridge (or one being measured) is water that may be walked
			if cost[u] >= 0 || tiles[u] != Grass && !(bridges && bridgeTiles[u]) && !bridgeHyp[u] || walls[u] && !wallT {
				continue
			}
			cost[u], prev[u] = cost[t]+enter[u], int32(t)
			switch enter[u] {
			case stone:
				stones = append(stones, int32(u))
			case 100:
				paths = append(paths, int32(u))
			default:
				rest = append(rest, int32(u))
			}
		}
	}
	return -1, cost, prev
}

// nearest is the square that fits and is reached soonest from (x0,y0).
func (w *World) nearest(x0, y0 int, fits func(x, y int) bool) (int, int, bool) {
	return w.nearestSquare(y0*w.size+x0, func(t int) bool { return fits(t%w.size, t/w.size) })
}

func (w *World) nearestSquare(from int, fits func(t int) bool) (int, int, bool) {
	was := w.fieldDest
	if !was && w.tidyOn() && w.fieldAt(from%w.size, from/w.size) >= 0 {
		w.fieldDest = true
	}
	end, cost, _ := w.search([]int{from}, fits)
	w.fieldDest = was
	w.spare = cost[:cap(cost)]
	if end < 0 {
		return -1, -1, false
	}
	return end % w.size, end / w.size, true
}

// route is pathTo under the rule: the quickest way, not the shortest.
func (w *World) route(x0, y0, x1, y1 int) (steps [][2]int) {
	from, to := y0*w.size+x0, y1*w.size+x1
	was := w.fieldDest
	w.fieldDest = was || w.fieldAt(x0, y0) >= 0 || w.fieldAt(x1, y1) >= 0
	end, cost, prev := w.search([]int{from}, func(t int) bool { return t == to })
	w.fieldDest = was
	w.spare = cost[:cap(cost)]
	for t := end; t >= 0 && t != from; t = int(prev[t]) {
		steps = append(steps, [2]int{t % w.size, t / w.size})
	}
	slices.Reverse(steps)
	return steps
}

// walk moves villager i along its way: one square a tick on grass, path_speed
// percent of that on a path. Every step wears the square.
func (w *World) walk(i int) {
	v := &w.villagers[i]
	if !w.layoutOn() {
		v.X, v.Y, v.path = v.path[0][0], v.path[0][1], v.path[1:]
		w.dayWalked++
		return
	}
	if w.wear == nil {
		w.wear = map[int]int{}
	}
	speed, worn := w.Rule("path_speed"), w.Rule("path_steps")
	if w.cropSearch() && !v.fieldWalk && len(v.path) > 0 {
		crosses := false
		for _, s := range v.path {
			if w.planted(s[1]*w.size + s[0]) {
				crosses = true
				break
			}
		}
		if crosses {
			x, y := v.path[len(v.path)-1][0], v.path[len(v.path)-1][1]
			if p := w.pathFor(i, x, y); len(p) > 0 && p[0] != v.path[0] {
				v.path = p
				w.markFieldWalk(i, x, y)
			}
		}
	}
	for v.stride += speed; len(v.path) > 0; v.path = v.path[1:] {
		t, cost := v.path[0][1]*w.size+v.path[0][0], speed
		if w.bridgeDone(t) {
			cost = 100
		} else if w.stonePathsOn() && w.stonePaths[t] {
			cost = w.Rule("stone_speed")
		} else if w.wear[t] >= worn {
			cost = 100
		}
		if w.tidyOn() && w.planted(t) && !v.fieldWalk && w.Rule("crop_cost") != w.Rule("path_speed") {
			cost = w.Rule("crop_cost")
		}
		if v.stride < cost {
			return
		}
		v.stride -= cost
		v.X, v.Y = v.path[0][0], v.path[0][1]
		if !w.bridgeDone(t) { // a bridge is built, not worn
			if _, ok := w.wear[t]; !ok {
				w.wearList = append(w.wearList, t) // the key set of w.wear, for the search
			}
			w.wear[t] = min(w.wear[t]+1, 3*worn) // so that a busy path is gone some days after its last step
		}
		w.dayWalked++
	}
	v.stride = 0
}

// fadePaths takes a day's wear off every square.
func (w *World) fadePaths() {
	for t := range w.wear {
		if w.wear[t] -= w.Rule("path_fade"); w.wear[t] <= 0 {
			delete(w.wear, t)
		}
	}
	w.wearList = w.wearList[:0]
	for t := range w.wear {
		w.wearList = append(w.wearList, t)
	}
}

// markWorn lists the squares with wear >= worn for the search's enter
// array. The list of keys is kept by walk and fadePaths; a write that
// bypasses them (a save loaded, a test) is caught by the length.
func (w *World) markWorn(enter []int32, worn int) {
	if len(w.wearList) != len(w.wear) {
		w.wearList = w.wearList[:0]
		for t := range w.wear {
			w.wearList = append(w.wearList, t)
		}
	}
	for _, t := range w.wearList {
		if w.wear[t] >= worn {
			enter[t] = 100
		}
	}
}

// clearTheWay moves whoever stands where a building is to the nearest free
// square, and plans the walks that lead through one again.
func (w *World) clearTheWay() {
	walls := w.blocked()
	free := func(x, y int) bool { return !walls[y*w.size+x] }
	for i := range w.villagers {
		v := &w.villagers[i]
		if v.Dead {
			continue
		}
		if w.isTrapped(i) { // goal-9 M8a: the one trapped inside is not moved out
			continue
		}
		again := slices.ContainsFunc(v.path, func(s [2]int) bool { return !free(s[0], s[1]) })
		if !free(v.X, v.Y) {
			if x, y, ok := w.nearest(v.X, v.Y, free); ok {
				v.X, v.Y, again = x, y, len(v.path) > 0
			}
		}
		if !again {
			continue
		}
		x, y := v.path[len(v.path)-1][0], v.path[len(v.path)-1][1]
		if !free(x, y) {
			x, y, _ = w.nearest(x, y, free)
		}
		if v.path = w.pathFor(i, x, y); len(v.path) == 0 {
			v.shift.Goal = ""
			v.fieldWalk = false
		} else {
			w.markFieldWalk(i, x, y)
		}
	}
}

// cutsOff reports whether a building at (x,y) would stand on a door, would keep
// anybody from a square they can walk to now (a person, a building, food or
// material), or could not be reached itself.
func (w *World) cutsOff(kind string, x, y int) bool {
	b := Building{Kind: kind, X: x, Y: y, Sized: w.sizesOn()}
	for _, o := range w.buildings {
		fw, _ := o.Span()
		for d := w.doorTile(o); fw > 0 && o.Kind != "farm_plot"; d, fw = d+1, fw-1 { // a farm has no door
			if b.covers(d%w.size, d/w.size) {
				return true
			}
		}
	}
	_, before, _ := w.search([]int{w.doorTile(b)}, nil)
	w.buildings = append(w.buildings, b)
	_, after, _ := w.search([]int{w.doorTile(b)}, nil)
	w.buildings = w.buildings[:len(w.buildings)-1]
	for t := range before {
		if before[t] >= 0 && after[t] < 0 && !b.covers(t%w.size, t/w.size) {
			return true
		}
	}
	return !slices.ContainsFunc(w.buildings, func(o Building) bool {
		return o.Kind == "storehouse" && o.Done && after[w.doorTile(o)] >= 0
	})
}

// rate judges spots for a building by the walking they ask for, the less the
// better; -1 is a spot nobody can reach. The score is
//
//	twice the way from the door to a store: people eat there and bring loads
//	+ the way to work: to the nearest field, bush, shore, tree and rock, on average
//	+ two squares for every square of path it covers, the way around it.
//
// A farm plot is work itself and only looks at the store, a fishing hut at the
// store and the shore. A store is judged by the way from work to the nearest
// store once it stands. The line says the same in words.
func (w *World) rate(kind string) func(x, y int) spot {
	if kind == "well" { // goal-9 M11: the well is judged by the water it saves
		return w.rateWell()
	}
	var doors []int
	for _, b := range w.buildings {
		if b.Kind == "storehouse" && b.Done {
			doors = append(doors, w.doorTile(b))
		}
	}
	_, store, _ := w.search(doors, nil)
	var homeDoors []int
	for _, b := range w.buildings {
		if b.Kind == "house" && b.Done {
			homeDoors = append(homeDoors, w.doorTile(b))
		}
	}
	// school: how far the door is from each home — the nearest home is
	// not enough, for a school by one home is far from every other.
	var homeFields [][]int32
	for _, d := range homeDoors {
		_, cost, _ := w.search([]int{d}, nil)
		homeFields = append(homeFields, cost)
	}
	kinds := []func(t int) bool{
		func(t int) bool { return w.fieldAt(t%w.size, t/w.size) >= 0 },
		w.isBush,
		w.nextToWater,
		func(t int) bool { return w.adjacentTree(t) >= 0 },
		func(t int) bool { return w.adjacentRock(t) >= 0 },
	}
	switch kind {
	case "farm_plot", "quarry_pit":
		kinds = nil
	case "fishing_hut":
		kinds = kinds[2:3]
	}
	var work [][][]int32 // for each kind of work the ways from its squares
	var today [][]int32  // and for a store the ways to a store now
	for k, fits := range kinds {
		var at []int
		near := -1
		for t, c := range store {
			if c >= 0 && (k > 1 || w.inMiddle(t)) && fits(t) { // a bush further out is no daily work
				at = append(at, t)
				if near < 0 || c < store[near] {
					near = t
				}
			}
		}
		if near < 0 {
			continue
		}
		from := [][]int{at}
		if kind == "storehouse" {
			// Loads come from every field and bush, but from the nearest water, tree and rock.
			// ponytail: one search a square, some 100 for a new store; search from the spots if that gets too slow.
			from = [][]int{{near}}
			if k < 2 {
				from = nil
				for _, t := range at {
					from = append(from, []int{t})
				}
			}
		}
		var ways [][]int32
		var now []int32
		for _, f := range from {
			_, c, _ := w.search(f, nil)
			ways, now = append(ways, c), append(now, store[f[0]])
		}
		work, today = append(work, ways), append(today, now)
	}
	speed, worn := w.Rule("path_speed"), w.Rule("path_steps")
	fw, fh, _ := w.newSpan(kind)
	steps := func(cost int) int { return (cost + speed/2) / speed }
	var farmland []bool
	if kind == "farm_plot" && w.landOn() {
		farmland = w.farmland()
	}
	return func(x, y int) spot {
		b := Building{Kind: kind, X: x, Y: y, Sized: w.sizesOn()}
		d := w.doorTile(b)
		if store[d] < 0 || w.landOn() && int(store[d]) > footRange*speed {
			return spot{score: -1}
		}
		far, was := 0, 0
		for k, ways := range work {
			sum, old := 0, 0
			for i, c := range ways {
				way := c[d]
				if kind == "storehouse" {
					way = min(way, today[k][i])
				}
				sum, old = sum+int(way), old+int(today[k][i])
			}
			far, was = far+sum/len(ways), was+old/len(ways)
		}
		far, was = far/max(1, len(work)), was/max(1, len(work))
		covered := 0
		for i := 0; i < fw*fh && kind != "farm_plot"; i++ {
			if w.wear[(y+i/fw)*w.size+x+i%fw] >= worn {
				covered += 2 * speed
			}
		}
		if kind != "farm_plot" {
			covered += w.onSoil(x, y, fw, fh) * speed // good soil is for the farms
		}
		near := int(store[d])
		s := spot{near: steps(near), far: steps(far)}
		switch kind {
		case "storehouse":
			s.score, s.near = far+covered, 0
			if s.why = fmt.Sprintf("Shorter way from work: %d steps, not %d.", s.far, steps(was)); s.far == steps(was) {
				s.why = fmt.Sprintf("Room for more goods, %d steps from work.", s.far)
			}
		case "farm_plot", "quarry_pit":
			s.score, s.why = near, fmt.Sprintf("Near a store (%d steps).", s.near)
			if farmland != nil {
				return w.rateFarm(x, y, s.near, farmland)
			}
			if w.stonyPit(x, y) && kind == "quarry_pit" {
				s.score -= 10 * speed // a pit is dug for good: worth ten steps
				s.score, s.why = max(0, s.score), fmt.Sprintf("On stony ground, %d steps from a store.", s.near)
			}
			if kind == "farm_plot" && w.tidyOn() && w.besideField(x, y) {
				s.score--
				s.why = fmt.Sprintf("Beside a field, near a store (%d steps).", s.near)
			}
		case "fishing_hut":
			s.score, s.why = far+near+covered, fmt.Sprintf("Near water (%d steps) and a store (%d).", s.far, s.near)
		case "school": // school: the morning finds the teacher and the pupils at home, and the rest at the store
			home := -1
			if len(homeFields) > 0 {
				sum, ok := 0, true
				for _, f := range homeFields {
					if f[d] < 0 {
						ok = false
						break
					}
					sum += int(f[d])
				}
				if ok {
					home = steps(sum / len(homeFields))
				}
			}
			if home < 0 && len(homeDoors) > 0 {
				return spot{score: -1} // some home cannot reach it: the morning would never arrive
			}
			if home < 0 {
				home = s.near
			}
			s.score, s.why = max(home, s.near)+covered, fmt.Sprintf("Near homes (%d steps) and a store (%d).", home, s.near)
		default:
			s.score, s.why = far+2*near+covered, fmt.Sprintf("Near a store (%d steps) and work (%d on average).", s.near, s.far)
		}
		return s
	}
}

// spot is a judged spot: the steps to a store and to work, and why in words.
type spot struct {
	score, near, far int
	why              string
}

// bestSpot is the allowed spot with the lowest score, the first of equals;
// -1,-1 when there is none. clearFootprint wants a free ring around the
// building, so cutsOff has nothing to refuse here.
func (w *World) bestSpot(kind string) (int, int) {
	x, y, _ := w.bestOf(kind, nil, nil)
	return x, y
}

// bestOf is bestSpot among the spots that fit (nil: all), judged by rate (nil:
// w.rate, which searches the map some 100 times for a store: only when there is
// a spot to judge, because without one every builder asks again on every tick).
func (w *World) bestOf(kind string, rate func(x, y int) spot, fits func(x, y int) bool) (int, int, spot) {
	fw, fh, _ := w.newSpan(kind)
	var spots [][2]int
	for y := 0; y <= len(w.tiles)/w.size-fh; y++ {
		for x := 0; x <= w.size-fw; x++ {
			if (fits == nil || fits(x, y)) && w.buildDist(kind, x, y) <= BuildStorehouseRange && w.clearFootprint(kind, x, y) {
				if w.tidyOn() && kind == "farm_plot" && !w.sizesOn() { // sizes.go: rateFarm asks for the whole field
					if !w.hasPlotBlock(x, y) {
						continue
					}
				}
				spots = append(spots, [2]int{x, y})
			}
		}
	}
	if len(spots) == 0 {
		return -1, -1, spot{}
	}
	if rate == nil {
		rate = w.rate(kind)
	}
	low, best := spot{}, [2]int{-1, -1}
	spots = slices.DeleteFunc(spots, func(s [2]int) bool {
		at := rate(s[0], s[1])
		if at.score >= 0 && (best[0] < 0 || at.score < low.score || at.score == low.score && w.tidyOn() && kind == "farm_plot" && w.besideField(s[0], s[1]) && !w.besideField(best[0], best[1])) {
			low, best = at, s
		}
		return at.score < 0
	})
	if w.anySpot != nil && len(spots) > 0 {
		best = spots[w.anySpot(len(spots))]
	}
	return best[0], best[1], low
}

// visit walks villager i to building b, to its door under the rule, when it is
// more than near squares away.
func (w *World) visit(i int, b Building, near int) bool {
	v, x, y := &w.villagers[i], b.X+i%2, b.Y+i/2%2
	if w.layoutOn() {
		y = w.doorTile(b) / w.size
		b.Y = y
	}
	return abs(v.X-b.X)+abs(v.Y-b.Y) > near && w.walkTo(i, x, y, "")
}

// eveningStore is where villager i spends the evening: the first one, and
// under the rule the nearest.
func (w *World) eveningStore(i int) Building {
	v, best := &w.villagers[i], w.buildings[0]
	for _, b := range w.buildings {
		if w.layoutOn() && b.Kind == "storehouse" && usable(b) && (best.Kind != "storehouse" || !usable(best) || abs(v.X-b.X)+abs(v.Y-b.Y) < abs(v.X-best.X)+abs(v.Y-best.Y)) {
			best = b
		}
	}
	return best
}

// hashLayout adds what the rule knows to the state hash.
func (w *World) hashLayout(h *quickHash) {
	fmt.Fprint(h, w.Rule("path_speed"), w.Rule("path_steps"), w.Rule("path_fade"))
	putResourceMap(h, w.wear)
	for i := range w.villagers {
		putInt(h, int64(w.villagers[i].stride))
	}
	for i := range w.buildings {
		putStr(h, w.buildings[i].Why)
	}
}

// laterRules are 1 in a new world and 0 in one from before they existed.
var laterRules = []string{"layout", "evolve", "years", "town", "nature", "people", "disasters", "tidy", "writing", "land", "sizes", "care", "real_names", "go_home", "school", "stone_paths", "bridges", "spread_day", "day_talk", "own_plans"}

// shortLives are the days people lived and grew up in before the rule `care`.
var shortLives = []SaveRule{{Name: "life_days", Value: 120}, {Name: "child_days", Value: 12}}

// RulesFromBefore switches off the rule `first` and every later one, as in a
// world from before it. Tests that replay an old village use it, so a new rule
// only has to be added to laterRules.
func (w *World) RulesFromBefore(first string) {
	at := slices.Index(laterRules, first)
	if at < 0 {
		panic("no such later rule: " + first)
	}
	for _, name := range laterRules[at:] {
		w.SetRule(name, 0)
	}
	if at <= slices.Index(laterRules, "care") {
		for _, r := range shortLives {
			w.SetRule(r.Name, r.Value)
		}
	}
}

// isOff reports the entry in the god log of a world that began without a rule.
func isOff(g SaveGod) bool {
	return g == SaveGod{Action: "set_rule", Rule: g.Rule, Value: g.Value} && asBefore(g.Rule, g.Value)
}

// asBefore reports whether rule name has the value it has in a world from before it.
func asBefore(name string, value int) bool {
	return value == 0 && slices.Contains(laterRules, name) || slices.Contains(shortLives, SaveRule{Name: name, Value: value})
}

// beforeRules gives a document from before a later rule that rule at 0, now and
// in its history: a new world and a reset would give it the default.
func beforeRules(doc SaveDoc) SaveDoc {
	has := func(name string) bool {
		return slices.ContainsFunc(doc.Rules, func(r SaveRule) bool { return r.Name == name })
	}
	var before []SaveRule
	for _, name := range laterRules {
		if !has(name) {
			before = append(before, SaveRule{Name: name})
		}
	}
	if !has("care") {
		before = append(before, shortLives...)
	}
	for _, r := range before {
		if doc.RulesFormat == 1 && !has(r.Name) { // else preChangeRuleDefaults holds it
			doc.Rules = append(slices.Clone(doc.Rules), r)
		}
		god := []SaveGod{{Action: "set_rule", Rule: r.Name, Value: r.Value}}
		for _, g := range doc.God {
			if god = append(god, g); g.Action == "reset_rules" {
				god = append(god, SaveGod{Tick: g.Tick, Action: "set_rule", Rule: r.Name, Value: r.Value})
			}
		}
		doc.God = god
	}
	return doc
}
