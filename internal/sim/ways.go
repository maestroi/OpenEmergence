package sim

import "slices"

// Ways: all walking is planned here, by one search over the map, and what a
// step onto every square costs is kept between searches.
//
// The costs are read from the map again at the start of every tick, so nothing
// that changes between two ticks (an admin's rule, a loaded save, a test) can be
// missed. In a tick footing() itself sees a rule, a stage or a building that
// changed, and with the building the stone path under it or the field of a farm
// taken down. Whatever else changes the ground calls groundChanged:
//
//	walk, fadePaths   a square becomes a path, or is one no longer
//	stoneWork         a square is paved
//	bridgeWork        a bridge square is finished
//	execute           a crop is planted or harvested
//
// Between ticks every search reads the map afresh.

// What lies on a square: what it costs to step there, or nothing where nobody
// can, and two marks.
const (
	shut = iota
	onStone
	onPath
	onGrass
	footingKinds = 4

	crops = 4 // a planted square: dearer, unless the walk starts or ends on a field
	wall  = 8 // inside a building: a way may lead out of it, not into it
)

// stepCosts is what footing depends on besides the map: the rules, and
// whether stone paths and bridges count at this stage.
type stepCosts struct {
	grass, stone, crop, worn int
	stage                    bool
}

type footing struct {
	on    []uint8 // by square; one more at the end is shut, the neighbour of the map's edge
	costs stepCosts
	walls []bool // the blocked() it was made with
	tick  int    // when the map was read
	stale bool
	gen   int     // goes up whenever on or costs changes
	next  []uint8 // room for the next on
	// queue and cost of a step by what lies on the square, without and with
	// dearer crops: see search.
	queue [2][wall]uint8
	cost  [2][wall]int32
}

// groundChanged makes the next search read the map again.
func (w *World) groundChanged() { w.underfoot.stale = true }

func (w *World) footing() *footing {
	f, walls := &w.underfoot, w.blocked()
	costs := stepCosts{w.ruleAt(rulePathSpeed), w.ruleAt(ruleStoneSpeed), w.ruleAt(ruleCropCost), w.ruleAt(rulePathSteps), w.stonePathsOn()}
	if w.ticking && !f.stale && f.tick == w.tick && f.costs == costs && &f.walls[0] == &walls[0] {
		return f
	}
	f.next = w.readGround(f.next, walls)
	if f.costs != costs || !slices.Equal(f.on, f.next) {
		f.on, f.next = f.next, f.on
		f.costs = costs
		f.price()
		f.gen++
	}
	f.walls, f.tick, f.stale = walls, w.tick, false
	return f
}

// readGround reads off the map what lies on every square.
func (w *World) readGround(on []uint8, walls []bool) []uint8 {
	if on == nil {
		on = make([]uint8, len(w.tiles)+1)
	}
	for t, tile := range w.tiles {
		on[t] = shut
		if tile == Grass {
			on[t] = onGrass
		}
	}
	worn := w.ruleAt(rulePathSteps)
	for t, steps := range w.wear {
		if steps >= worn && on[t] == onGrass {
			on[t] = onPath
		}
	}
	if w.stonePathsOn() {
		for t := range w.stonePaths {
			if on[t] != shut {
				on[t] = onStone
			}
		}
	}
	if w.bridgesOn() {
		for t, done := range w.bridgeTiles {
			if done || on[t] != shut { // a finished bridge is walked like a path
				on[t] = onPath
			}
		}
	}
	for _, f := range w.field {
		if t := f.Y*w.size + f.X; f.Planted && !w.stonePaths[t] {
			on[t] |= crops
		}
	}
	for t, in := range walls {
		if in {
			on[t] |= wall
		}
	}
	return on
}

// price fills queue and cost. A step costs one of four numbers, and each has a
// queue of its own. Equal numbers share the first queue.
func (f *footing) price() {
	c := f.costs
	for dear := range f.queue {
		for on := range f.queue[dear] {
			cost := [footingKinds]int{0, c.stone, 100, c.grass}[on%footingKinds]
			if dear == 1 && on&crops != 0 {
				cost = c.crop
			}
			q := 2
			switch {
			case cost == c.stone:
				q = 0
			case cost == 100:
				q = 1
			case dear == 1 && cost == c.crop:
				q = 3
			}
			if on%footingKinds == shut {
				q = noQueue
			}
			f.queue[dear][on], f.cost[dear][on] = uint8(q), int32(cost)
		}
	}
}

const noQueue = 255

// neighbours builds, once, the neighbour squares of every square in dirs order:
// of two equally quick ways the search takes the one that comes first. Beside
// the edge of the map lies the square after the last, which is shut.
func (w *World) neighbours() [][4]int32 {
	if w.nbrs == nil {
		w.nbrs = make([][4]int32, len(w.tiles))
		for t := range w.nbrs {
			for k, d := range dirs {
				w.nbrs[t][k] = int32(len(w.tiles))
				if x, y := t%w.size+d[0], t/w.size+d[1]; x >= 0 && y >= 0 && x < w.size && y < w.size {
					w.nbrs[t][k] = int32(y*w.size + x)
				}
			}
		}
	}
	return w.nbrs
}

// search looks for the quickest ways from the squares in from, until it comes
// to a square that fits (nil: over the whole map). It returns that square or
// -1, the time to every square it saw (path_speed for a square of grass, 100
// for one of path, crop_cost for a planted square, -1 for a square it did not
// see) and the square before it.
//
// A step costs one of four numbers, so four plain queues stay in order by
// themselves. The cheapest head goes first; ties take stone, then path, then
// grass, then crop.
func (w *World) search(from []int, fits func(t int) bool) (end int, cost, prev []int32) {
	f, n := w.footing(), len(w.tiles)
	on, dear := f.on, 0
	if !w.fieldDest && f.costs.crop != f.costs.grass {
		dear = 1
	}
	queue, price := &f.queue[dear], &f.cost[dear]
	if len(w.bridgeHyp) > 0 { // a bridge being measured is walked like a finished one
		on = slices.Clone(on)
		for t := range w.bridgeHyp {
			on[t] = on[t]&^(footingKinds-1) | onPath
		}
	}
	buf := w.spare
	w.spare = nil // whoever is done with the result gives it back
	if buf == nil {
		buf = make([]int32, 2*n)
	}
	cost, prev = buf[:n], buf[n:]
	if w.unseen == nil {
		w.unseen = make([]int32, n)
		for t := range w.unseen {
			w.unseen[t] = -1
		}
	}
	copy(cost, w.unseen)
	queues := w.queues
	w.queues = [4][]int32{} // fits may search too
	for q := range queues {
		queues[q] = queues[q][:0]
	}
	var next [4]int
	for _, t := range from {
		cost[t] = 0
		queues[1] = append(queues[1], int32(t))
	}
	nbrs := w.neighbours()
	end = -1
	for {
		first, least := -1, int32(0)
		for q := range queues {
			if next[q] < len(queues[q]) {
				if c := cost[queues[q][next[q]]]; first < 0 || c < least {
					first, least = q, c
				}
			}
		}
		if first < 0 {
			break
		}
		t := queues[first][next[first]]
		next[first]++
		if fits != nil && least > 0 && fits(int(t)) {
			end = int(t)
			break
		}
		inside := on[t] & wall
		for _, u := range nbrs[t] {
			k := on[u]
			q := queue[k%wall]
			if q == noQueue || cost[u] >= 0 || k&wall > inside {
				continue
			}
			cost[u], prev[u] = least+price[k%wall], t
			queues[q] = append(queues[q], u)
		}
	}
	w.queues = queues
	return end, cost, prev
}
