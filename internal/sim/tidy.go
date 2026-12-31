package sim

import "fmt"

// The rule `tidy`: graves go to a yard just outside the village, a new farm plot
// gets its eight squares as one block, and walking over a planted square
// costs more. Old fields stay where they are. With the rule off nothing
// changes.

const (
	yardW, yardH      = 4, 3 // graves in the first yard, in rows
	yardMaxW          = 8
	yardMaxH          = 6
	yardNear, yardFar = 4, 8 // squares from the nearest building
)

// Graveyard is the fenced yard, empty until the first death that finds room.
type Graveyard struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
}

func (w *World) tidyOn() bool { return w.ruleAt(ruleTidy) > 0 }

// Graveyard is the yard, or false when there is none.
func (w *World) Graveyard() (Graveyard, bool) {
	if !w.tidyOn() || w.yard.W == 0 {
		return Graveyard{}, false
	}
	return w.yard, true
}

func (w *World) inGraveyard(x, y int) bool {
	g := w.yard
	return g.W > 0 && x >= g.X && x < g.X+g.W && y >= g.Y && y < g.Y+g.H
}

func (w *World) graveyardTiles() []int {
	if w.yard.W == 0 {
		return nil
	}
	var out []int
	for y := w.yard.Y; y < w.yard.Y+w.yard.H; y++ {
		for x := w.yard.X; x < w.yard.X+w.yard.W; x++ {
			out = append(out, y*w.size+x)
		}
	}
	return out
}

// bury moves a new grave to the yard. The first death picks the yard; if
// there is no room the grave stays where the person died.
func (w *World) bury(i int) {
	if !w.tidyOn() {
		return
	}
	v := &w.villagers[i]
	v.since = w.tick
	if w.yard.W == 0 && !w.pickGraveyard() {
		return
	}
	slot, ok := w.freeGrave()
	if !ok && w.yearsOn() {
		ok = w.extendGraveyard()
		if ok {
			slot, ok = w.freeGrave()
		}
	}
	if !ok {
		slot, ok = w.oldestGrave()
		if !ok {
			return
		}
		w.clearGrave(slot)
		slot, ok = w.freeGrave()
		if !ok {
			return
		}
	}
	v.X, v.Y = slot%w.size, slot/w.size
}

func (w *World) pickGraveyard() bool {
	if len(w.buildings) == 0 {
		return false
	}
	from := w.doorTile(w.buildings[0])
	_, reach, _ := w.search([]int{from}, nil)
	best, bestScore := Graveyard{}, 1<<30
	for y := 0; y <= w.size-yardH; y++ {
		for x := 0; x <= w.size-yardW; x++ {
			if !w.yardFits(x, y, yardW, yardH, reach) {
				continue
			}
			g := Graveyard{X: x, Y: y, W: yardW, H: yardH}
			d := w.yardBuildingDist(g)
			grow := w.yardCanGrow(g, reach)
			score := yardFar - d
			if d < yardNear || d > yardFar {
				score += 10000
				if d < yardNear {
					score += yardNear - d
				} else {
					score += d - yardFar
				}
			}
			if !grow {
				score += 1000
			}
			if score < bestScore {
				bestScore, best = score, g
			}
		}
	}
	w.spare = reach[:cap(reach)]
	if bestScore == 1<<30 {
		return false
	}
	w.yard = best
	return true
}

// yardBuildingDist is the Manhattan distance from the yard to the nearest
// building footprint.
func (w *World) yardBuildingDist(g Graveyard) int {
	best := 1 << 30
	for dy := 0; dy < g.H; dy++ {
		for dx := 0; dx < g.W; dx++ {
			tx, ty := g.X+dx, g.Y+dy
			for i := range w.buildings {
				b := &w.buildings[i]
				bw, bh := b.Span()
				cx, cy := tx, ty
				if cx < b.X {
					cx = b.X
				} else if cx >= b.X+bw {
					cx = b.X + bw - 1
				}
				if cy < b.Y {
					cy = b.Y
				} else if cy >= b.Y+bh {
					cy = b.Y + bh - 1
				}
				if d := abs(tx-cx) + abs(ty-cy); d < best {
					best = d
				}
			}
		}
	}
	return best
}

func (w *World) yardCanGrow(g Graveyard, reach []int32) bool {
	try := []Graveyard{
		{g.X, g.Y, g.W + 1, g.H},
		{g.X, g.Y, g.W, g.H + 1},
		{g.X - 1, g.Y, g.W + 1, g.H},
		{g.X, g.Y - 1, g.W, g.H + 1},
	}
	for _, n := range try {
		if n.W > yardMaxW || n.H > yardMaxH || n.X < 0 || n.Y < 0 || n.X+n.W > w.size || n.Y+n.H > w.size {
			continue
		}
		if w.yardFits(n.X, n.Y, n.W, n.H, reach) {
			return true
		}
	}
	return false
}

func (w *World) yardFits(x, y, fw, fh int, reach []int32) bool {
	doors := map[int]bool{}
	for i := range w.buildings {
		for _, d := range w.Doors(i) {
			doors[d] = true
		}
	}
	open := false
	for dy := 0; dy < fh; dy++ {
		for dx := 0; dx < fw; dx++ {
			tx, ty := x+dx, y+dy
			t := ty*w.size + tx
			if w.tiles[t] != Grass || w.isBush(t) || w.fieldAt(tx, ty) >= 0 || w.isField(t) {
				return false
			}
			if _, rock := w.rockAt[t]; rock || w.isStump(t) {
				return false
			}
			if w.layoutOn() && w.isPath(t) || doors[t] {
				return false
			}
			for _, b := range w.buildings {
				if b.covers(tx, ty) {
					return false
				}
			}
			if reach != nil && reach[t] >= 0 {
				open = true
			}
		}
	}
	return reach == nil || open
}

func (w *World) graveAt(t int) int {
	for i := range w.villagers {
		v := &w.villagers[i]
		if v.Dead && v.Name != "" && v.Action == "grave" && v.Y*w.size+v.X == t {
			return i
		}
	}
	return -1
}

func (w *World) freeGrave() (int, bool) {
	for _, t := range w.graveyardTiles() {
		if w.graveAt(t) < 0 {
			return t, true
		}
	}
	return 0, false
}

func (w *World) oldestGrave() (int, bool) {
	best, when := -1, 0
	for _, t := range w.graveyardTiles() {
		i := w.graveAt(t)
		if i < 0 {
			continue
		}
		since := w.villagers[i].since
		if best < 0 || since < when || since == when && i < best {
			best, when = i, since
		}
	}
	return best, best >= 0
}

func (w *World) clearGrave(i int) {
	id := w.villagers[i].ID
	w.villagers[i] = Villager{ID: id, Dead: true, Home: -1, Action: "gone", Job: "none", workTile: -1, stoneTile: -1, bridgeTile: -1, planIdx: -1}
	w.forget(i)
}

func (w *World) extendGraveyard() bool {
	g := w.yard
	try := []Graveyard{
		{g.X, g.Y, g.W + 1, g.H},
		{g.X, g.Y, g.W, g.H + 1},
		{g.X - 1, g.Y, g.W + 1, g.H},
		{g.X, g.Y - 1, g.W, g.H + 1},
	}
	from := w.doorTile(w.buildings[0])
	_, reach, _ := w.search([]int{from}, nil)
	defer func() { w.spare = reach[:cap(reach)] }()
	for _, n := range try {
		if n.W > yardMaxW || n.H > yardMaxH || n.X < 0 || n.Y < 0 || n.X+n.W > w.size || n.Y+n.H > w.size {
			continue
		}
		if w.yardFits(n.X, n.Y, n.W, n.H, reach) {
			w.yard = n
			return true
		}
	}
	return false
}

// plotBlock is the eight field squares of a new plot: one 4×2 or 2×4 block
// beside the footprint. It prefers a side that already touches a field.
func (w *World) plotBlock(x, y int) (bx, by, bw, bh int, ok bool) {
	fw, fh, _ := w.newSpan("farm_plot")
	bestTouch := -1
	try := func(cx, cy, cw, ch int) {
		if !w.blockFits(cx, cy, cw, ch) || !w.blockBeside(x, y, fw, fh, cx, cy, cw, ch) {
			return
		}
		touch := w.blockTouchesField(cx, cy, cw, ch)
		if !ok || touch > bestTouch {
			bx, by, bw, bh, ok, bestTouch = cx, cy, cw, ch, true, touch
		}
	}
	for dy := -2; dy <= fh; dy++ {
		for dx := -4; dx <= fw; dx++ {
			try(x+dx, y+dy, 4, 2)
			try(x+dx, y+dy, 2, 4)
		}
	}
	return bx, by, bw, bh, ok
}

// hasPlotBlock reports whether a neat block of eight fits beside (x,y).
func (w *World) hasPlotBlock(x, y int) bool {
	fw, fh, _ := w.newSpan("farm_plot")
	for dy := -2; dy <= fh; dy++ {
		for dx := -4; dx <= fw; dx++ {
			if w.blockFits(x+dx, y+dy, 4, 2) && w.blockBeside(x, y, fw, fh, x+dx, y+dy, 4, 2) {
				return true
			}
			if w.blockFits(x+dx, y+dy, 2, 4) && w.blockBeside(x, y, fw, fh, x+dx, y+dy, 2, 4) {
				return true
			}
		}
	}
	return false
}

func (w *World) blockBeside(x, y, fw, fh, bx, by, bw, bh int) bool {
	for dy := 0; dy < bh; dy++ {
		for dx := 0; dx < bw; dx++ {
			tx, ty := bx+dx, by+dy
			if tx >= x && tx < x+fw && ty >= y && ty < y+fh {
				return false
			}
			for _, d := range dirs {
				if tx+d[0] >= x && tx+d[0] < x+fw && ty+d[1] >= y && ty+d[1] < y+fh {
					return true
				}
			}
		}
	}
	return false
}

func (w *World) blockFits(x, y, fw, fh int) bool {
	return fw*fh == PlotFieldTiles && w.fieldFits(x, y, fw, fh)
}

// fieldFits reports whether so many squares are free for a field.
func (w *World) fieldFits(x, y, fw, fh int) bool {
	for dy := 0; dy < fh; dy++ {
		for dx := 0; dx < fw; dx++ {
			tx, ty := x+dx, y+dy
			if tx < 0 || ty < 0 || tx >= w.size || ty >= w.size {
				return false
			}
			t := ty*w.size + tx
			if w.tiles[t] != Grass || w.isField(t) || w.plotFieldAt(tx, ty) || w.isBush(t) || w.inGraveyard(tx, ty) {
				return false
			}
			if _, rock := w.rockAt[t]; rock || w.isStump(t) {
				return false
			}
		}
	}
	for i := range w.buildings {
		b := &w.buildings[i]
		bw, bh := b.Span()
		if b.X < x+fw && b.X+bw > x && b.Y < y+fh && b.Y+bh > y {
			return false
		}
	}
	return true
}

func (w *World) blockTouchesField(x, y, fw, fh int) int {
	n := 0
	for dy := 0; dy < fh; dy++ {
		for dx := 0; dx < fw; dx++ {
			for _, d := range dirs {
				if w.plotFieldAt(x+dx+d[0], y+dy+d[1]) {
					n++
				}
			}
		}
	}
	return n
}

func (w *World) besideField(x, y int) bool {
	for _, b := range w.buildings {
		if b.Kind == "farm_plot" && abs(b.X-x)+abs(b.Y-y) <= 8 {
			return true
		}
	}
	return false
}

func (w *World) addNeatPlot(bi int) bool {
	b := w.buildings[bi]
	if b.Sized {
		squares, corner, _, _ := w.farmhouse(b.X, b.Y, w.farmland())
		for _, t := range squares {
			w.field = append(w.field, FieldTile{X: t % w.size, Y: t / w.size})
			w.fieldGen++
		}
		w.buildings[bi].Corner = corner + 1
		return true
	}
	x, y, fw, fh, ok := w.plotBlock(b.X, b.Y)
	if w.landOn() {
		if by, _, _, fits := w.farm(b.X, b.Y, w.farmland()); fits {
			x, y, fw, fh, ok = b.X, by, 4, 2, true
		}
	}
	if !ok {
		return false
	}
	for dy := 0; dy < fh; dy++ {
		for dx := 0; dx < fw; dx++ {
			w.field = append(w.field, FieldTile{X: x + dx, Y: y + dy})
			w.fieldGen++
		}
	}
	return true
}

func (w *World) planted(t int) bool {
	fi := w.fieldAt(t%w.size, t/w.size)
	return fi >= 0 && w.field[fi].Planted
}

func (w *World) plotFieldAt(x, y int) bool {
	if x < 0 || y < 0 || x >= w.size || y >= w.size {
		return false
	}
	n := len(w.tiles)
	if len(w.fieldOcc) != n || w.fieldOccN != len(w.field) {
		if cap(w.fieldOcc) < n {
			w.fieldOcc = make([]bool, n)
		} else {
			w.fieldOcc = w.fieldOcc[:n]
			for i := range w.fieldOcc {
				w.fieldOcc[i] = false
			}
		}
		for _, f := range w.field {
			if f.X >= 0 && f.Y >= 0 && f.X < w.size && f.Y < w.size {
				w.fieldOcc[f.Y*w.size+f.X] = true
			}
		}
		w.fieldOccN = len(w.field)
	}
	return w.fieldOcc[y*w.size+x]
}

// markFieldWalk records whether villager i's current walk starts or ends on a
// field, so planted squares keep their usual cost while they work there.
func (w *World) markFieldWalk(i, x, y int) {
	v := &w.villagers[i]
	v.fieldWalk = w.tidyOn() && (w.fieldAt(v.X, v.Y) >= 0 || w.fieldAt(x, y) >= 0 || v.Job == "farmer" || v.shift.Do == "farmer")
}

// pathFor is pathTo for villager i: a farmer may cross planted squares.
func (w *World) pathFor(i, x, y int) [][2]int {
	v := &w.villagers[i]
	was := w.fieldDest
	if w.tidyOn() && (v.Job == "farmer" || v.shift.Do == "farmer") {
		w.fieldDest = true
	}
	p := w.pathTo(v.X, v.Y, x, y)
	w.fieldDest = was
	return p
}

// cropSearch reports whether planted squares cost more than grass, so the
// walk needs the third step cost. Otherwise the two-queue search stays.
func (w *World) cropSearch() bool {
	if !w.tidyOn() || w.fieldDest || w.ruleAt(ruleCropCost) == w.ruleAt(rulePathSpeed) {
		return false
	}
	for _, f := range w.field {
		if f.Planted {
			return true
		}
	}
	return false
}

func (w *World) hashTidy(h *quickHash) {
	fmt.Fprint(h, w.Rule("crop_cost"), w.yard)
	for i := range w.villagers {
		putByte(h, b2(w.villagers[i].fieldWalk))
	}
}

// neatPlotSpot is firstBuildTile for a farm plot without the layout rule:
// the nearest clear spot that has a full block of eight, preferring one
// beside another plot or field.
func (w *World) neatPlotSpot() (int, int) {
	fw, fh, _ := w.newSpan("farm_plot")
	bestX, bestY, bestDist, beside := -1, -1, BuildStorehouseRange+1, false
	for y := 0; y <= w.size-fh; y++ {
		for x := 0; x <= w.size-fw; x++ {
			d := w.buildDist("farm_plot", x, y)
			if d > BuildStorehouseRange || !w.clearFootprint("farm_plot", x, y) {
				continue
			}
			if !w.hasPlotBlock(x, y) {
				continue
			}
			near := w.besideField(x, y)
			if bestX < 0 || d < bestDist || d == bestDist && near && !beside {
				bestX, bestY, bestDist, beside = x, y, d, near
			}
		}
	}
	return bestX, bestY
}

// searchCrop is search with a third step cost: a planted square. Three queues
// stay in order the same way the two-queue search does: path, grass, then crop.
// Ties take path first, then grass, then crop, so with no planted square the
// way is the same as the two-queue search.
func (w *World) searchCrop(from []int, fits func(t int) bool) (end int, cost, prev []int32) {
	n, walls := len(w.tiles), w.blocked()
	buf := w.spare
	w.spare = nil
	if buf == nil {
		buf = make([]int32, 3*n)
	}
	cost, prev, enter := buf[:n], buf[n:2*n], buf[2*n:]
	grass, worn, crop := int32(w.ruleAt(rulePathSpeed)), w.ruleAt(rulePathSteps), int32(w.ruleAt(ruleCropCost))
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
	bridges := w.bridgesOn() // once: rules and stage do not change mid-search
	if bridges {
		for t := range w.bridgeTiles {
			enter[t] = 100
		}
	}
	for t := range w.bridgeHyp {
		enter[t] = 100
	}
	if w.tidyOn() && !w.fieldDest {
		// Only the field tiles can be planted: the field has a few,
		// the map has thousands.
		for _, f := range w.field {
			if t := f.Y*w.size + f.X; f.Planted && !w.stonePaths[t] {
				enter[t] = crop
			}
		}
	}
	paths, rest, crops := w.queues[0][:0], w.queues[1][:0], w.queues[2][:0]
	var stones []int32      // stone < path < grass < crop; only when stone paths exist
	w.queues = [3][]int32{} // fits may search too
	defer func(p, r, c *[]int32) { w.queues = [3][]int32{*p, *r, *c} }(&paths, &rest, &crops)
	nextS, nextP, nextR, nextC := 0, 0, 0, 0
	for _, t := range from {
		cost[t] = 0
		paths = append(paths, int32(t))
	}
	tiles, bridgeTiles, bridgeHyp := w.tiles, w.bridgeTiles, w.bridgeHyp
	nbrs := w.neighbours()
	for nextS < len(stones) || nextP < len(paths) || nextR < len(rest) || nextC < len(crops) {
		// The head of each queue in turn: the cheapest head goes
		// first, ties take stone, then path, then grass, then crop.
		var t int
		switch {
		case nextS < len(stones) && (nextP >= len(paths) || cost[stones[nextS]] <= cost[paths[nextP]]) && (nextR >= len(rest) || cost[stones[nextS]] <= cost[rest[nextR]]) && (nextC >= len(crops) || cost[stones[nextS]] <= cost[crops[nextC]]):
			t = int(stones[nextS])
			nextS++
		case nextP < len(paths) && (nextR >= len(rest) || cost[paths[nextP]] <= cost[rest[nextR]]) && (nextC >= len(crops) || cost[paths[nextP]] <= cost[crops[nextC]]):
			t = int(paths[nextP])
			nextP++
		case nextR < len(rest) && (nextC >= len(crops) || cost[rest[nextR]] <= cost[crops[nextC]]):
			t = int(rest[nextR])
			nextR++
		default:
			t = int(crops[nextC])
			nextC++
		}
		if fits != nil && cost[t] > 0 && fits(t) {
			return t, cost, prev
		}
		wallT := walls[t]
		for _, u := range nbrs[t] {
			if cost[u] >= 0 || tiles[u] != Grass && !(bridges && bridgeTiles[u]) && !bridgeHyp[u] || walls[u] && !wallT {
				continue
			}
			cost[u], prev[u] = cost[t]+enter[u], int32(t)
			switch enter[u] {
			case stone:
				stones = append(stones, int32(u))
			case 100:
				paths = append(paths, int32(u))
			case crop:
				crops = append(crops, int32(u))
			default:
				rest = append(rest, int32(u))
			}
		}
	}
	return -1, cost, prev
}
