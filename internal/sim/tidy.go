package sim

import "fmt"

// The rule `tidy`: graves go to a yard at the village edge, a new farm plot
// gets its eight squares as one block, and walking over a planted square
// costs more. Old fields stay where they are. With the rule off nothing
// changes.

const (
	yardW, yardH = 4, 3 // graves in the first yard, in rows
	yardMaxW     = 8
	yardMaxH     = 6
)

// Graveyard is the fenced yard, empty until the first death that finds room.
type Graveyard struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
}

func (w *World) tidyOn() bool { return w.Rule("tidy") > 0 }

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
	cx, cy := w.buildings[0].X, w.buildings[0].Y
	from := w.doorTile(w.buildings[0])
	_, reach, _ := w.search([]int{from}, nil)
	best, bestFar := Graveyard{}, -1
	for y := 0; y <= w.size-yardH; y++ {
		for x := 0; x <= w.size-yardW; x++ {
			if !w.yardFits(x, y, yardW, yardH, reach) {
				continue
			}
			far := abs(x+yardW/2-cx) + abs(y+yardH/2-cy)
			if far > bestFar {
				bestFar, best = far, Graveyard{X: x, Y: y, W: yardW, H: yardH}
			}
		}
	}
	w.spare = reach[:cap(reach)]
	if bestFar < 0 {
		return false
	}
	w.yard = best
	return true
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
	w.villagers[i] = Villager{ID: id, Dead: true, Home: -1, Action: "gone", Job: "none", workTile: -1, planIdx: -1}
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
	fw, fh, _ := BuildingSpan("farm_plot")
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
	if fw*fh != PlotFieldTiles {
		return false
	}
	for dy := 0; dy < fh; dy++ {
		for dx := 0; dx < fw; dx++ {
			tx, ty := x+dx, y+dy
			if tx < 0 || ty < 0 || tx >= w.size || ty >= w.size {
				return false
			}
			t := ty*w.size + tx
			if w.tiles[t] != Grass || w.isField(t) || w.fieldAt(tx, ty) >= 0 || w.isBush(t) || w.inGraveyard(tx, ty) {
				return false
			}
			if _, rock := w.rockAt[t]; rock || w.isStump(t) {
				return false
			}
			for _, b := range w.buildings {
				if b.covers(tx, ty) {
					return false
				}
			}
		}
	}
	return true
}

func (w *World) blockTouchesField(x, y, fw, fh int) int {
	n := 0
	for dy := 0; dy < fh; dy++ {
		for dx := 0; dx < fw; dx++ {
			for _, d := range dirs {
				if w.fieldAt(x+dx+d[0], y+dy+d[1]) >= 0 {
					n++
				}
			}
		}
	}
	return n
}

func (w *World) besideField(x, y int) bool {
	_, _, _, _, ok := w.plotBlock(x, y)
	if !ok {
		return false
	}
	for _, b := range w.buildings {
		if b.Kind == "farm_plot" && abs(b.X-x)+abs(b.Y-y) <= 8 {
			return true
		}
	}
	return false
}

func (w *World) addNeatPlot(bi int) bool {
	b := w.buildings[bi]
	x, y, fw, fh, ok := w.plotBlock(b.X, b.Y)
	if !ok {
		return false
	}
	for dy := 0; dy < fh; dy++ {
		for dx := 0; dx < fw; dx++ {
			w.field = append(w.field, FieldTile{X: x + dx, Y: y + dy})
		}
	}
	return true
}

func (w *World) planted(t int) bool {
	fi := w.fieldAt(t%w.size, t/w.size)
	return fi >= 0 && w.field[fi].Planted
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
	if !w.tidyOn() || w.fieldDest || w.Rule("crop_cost") == w.Rule("path_speed") {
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
	fw, fh, _ := BuildingSpan("farm_plot")
	bestX, bestY, bestDist, beside := -1, -1, BuildStorehouseRange+1, false
	for y := 0; y <= w.size-fh; y++ {
		for x := 0; x <= w.size-fw; x++ {
			if _, _, _, _, ok := w.plotBlock(x, y); !ok || !w.clearFootprint("farm_plot", x, y) {
				continue
			}
			d := w.buildDist("farm_plot", x, y)
			near := w.besideField(x, y)
			if d > BuildStorehouseRange {
				continue
			}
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
	grass, worn, crop := int32(w.Rule("path_speed")), w.Rule("path_steps"), int32(w.Rule("crop_cost"))
	planted := w.plantedMap()
	for t := range enter {
		enter[t], cost[t] = grass, -1
	}
	for t, steps := range w.wear {
		if steps >= worn {
			enter[t] = 100
		}
	}
	if w.tidyOn() && !w.fieldDest {
		for t, on := range planted {
			if on {
				enter[t] = crop
			}
		}
	}
	paths, rest, crops := w.queues[0][:0], w.queues[1][:0], w.queues[2][:0]
	w.queues = [3][]int32{} // fits may search too
	defer func(p, r, c *[]int32) { w.queues = [3][]int32{*p, *r, *c} }(&paths, &rest, &crops)
	nextP, nextR, nextC := 0, 0, 0
	for _, t := range from {
		cost[t] = 0
		paths = append(paths, int32(t))
	}
	size, tiles := w.size, w.tiles
	for nextP < len(paths) || nextR < len(rest) || nextC < len(crops) {
		which, best := -1, int32(0)
		take := func(q []int32, next, id int) {
			if next < len(q) && (which < 0 || cost[q[next]] < best) {
				which, best = id, cost[q[next]]
			}
		}
		take(paths, nextP, 0)
		take(rest, nextR, 1)
		take(crops, nextC, 2)
		var t int
		switch which {
		case 0:
			t = int(paths[nextP])
			nextP++
		case 1:
			t = int(rest[nextR])
			nextR++
		default:
			t = int(crops[nextC])
			nextC++
		}
		if fits != nil && cost[t] > 0 && fits(t) {
			return t, cost, prev
		}
		tx, ty := t%size, t/size
		for _, d := range dirs {
			x, y := tx+d[0], ty+d[1]
			if x < 0 || y < 0 || x >= size || y >= size {
				continue
			}
			u := y*size + x
			if cost[u] >= 0 || tiles[u] != Grass || walls[u] && !walls[t] {
				continue
			}
			cost[u], prev[u] = cost[t]+enter[u], int32(t)
			switch enter[u] {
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

func (w *World) plantedMap() []bool {
	n := len(w.tiles)
	if cap(w.sown) < n {
		w.sown = make([]bool, n)
	} else {
		w.sown = w.sown[:n]
		for i := range w.sown {
			w.sown[i] = false
		}
	}
	for _, f := range w.field {
		if f.Planted {
			w.sown[f.Y*w.size+f.X] = true
		}
	}
	return w.sown
}
