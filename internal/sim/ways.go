package sim

import (
	"math"
	"slices"
)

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
	next  []uint8 // room for the next on
	tiles []int   // the map that bare was made with
	bare  []uint8 // the land and the walls, without anything that lies on it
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
	if f.bare == nil || &f.walls[0] != &walls[0] || !slices.Equal(f.tiles, w.tiles) {
		f.bare, f.tiles = w.readLand(walls), slices.Clone(w.tiles)
	}
	f.next = append(f.next[:0], f.bare...)
	w.readGround(f.next)
	if f.costs != costs {
		w.dropBacks(nil)
		f.costs = costs
		f.price()
	} else if !slices.Equal(f.on, f.next) {
		w.dropBacks(f)
	}
	f.on, f.next = f.next, f.on
	f.walls, f.tick, f.stale = walls, w.tick, false
	return f
}

// readLand reads off the map where there is land and what is a wall. Nothing in
// the game changes either, but for the buildings.
func (w *World) readLand(walls []bool) []uint8 {
	on := make([]uint8, len(w.tiles)+1)
	for t, tile := range w.tiles {
		if tile == Grass {
			on[t] = onGrass
		}
		if walls[t] {
			on[t] |= wall
		}
	}
	return on
}

// readGround adds what lies on the land: paths, stone, bridges and crops.
func (w *World) readGround(on []uint8) {
	worn := w.ruleAt(rulePathSteps)
	for t, steps := range w.wear {
		if steps >= worn && on[t]%footingKinds == onGrass {
			on[t] = on[t]&^(footingKinds-1) | onPath
		}
	}
	if w.stonePathsOn() {
		for t := range w.stonePaths {
			if on[t]%footingKinds != shut {
				on[t] = on[t]&^(footingKinds-1) | onStone
			}
		}
	}
	if w.bridgesOn() {
		for t, done := range w.bridgeTiles {
			if done || on[t]%footingKinds != shut { // a finished bridge is walked like a path
				on[t] = on[t]&^(footingKinds-1) | onPath
			}
		}
	}
	for _, f := range w.field {
		if t := f.Y*w.size + f.X; f.Planted && !w.stonePaths[t] {
			on[t] |= crops
		}
	}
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
	return w.searchAlong(w.footing(), from, fits, nil)
}

// searchAlong is search that only looks at squares on a quickest way from the
// one square in from to guide's destinations (nil: everywhere). The squares it
// leaves out are no part of any quickest way, and it sees the rest in the same
// order as search does, so of equally quick ways it takes the same one. With a
// guide cost is nil, and prev is good until the next such search.
func (w *World) searchAlong(f *footing, from []int, fits func(t int) bool, guide *wayBack) (end int, cost, prev []int32) {
	n, on, dear := len(w.tiles), f.on, w.cropsDear(f)
	var back []int32
	var whole int32 // the time the quickest way takes
	if guide != nil {
		back = guide.cost
		whole = back[from[0]] - f.cost[dear][on[from[0]]%wall]
	}
	queue, price := &f.queue[dear], &f.cost[dear]
	if len(w.bridgeHyp) > 0 { // a bridge being measured is walked like a finished one
		on = slices.Clone(on)
		for t := range w.bridgeHyp {
			on[t] = on[t]&^(footingKinds-1) | onPath
		}
	}
	buf := w.spare
	if guide != nil {
		buf = w.trace
	} else {
		w.spare = nil // whoever is done with the result gives it back
	}
	fresh := buf == nil
	if fresh {
		buf = make([]int32, 2*n)
	}
	cost, prev = buf[:n], buf[n:]
	if fresh || guide == nil {
		copy(cost, w.allUnseen())
	}
	line := w.line
	w.line = queues{} // fits may search too
	line.clear()
	for _, t := range from {
		cost[t] = 0
		line.push(1, 0, int32(t))
	}
	nbrs := w.neighbours()
	end = -1
	for {
		least, t := line.pop()
		if t < 0 {
			break
		}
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
			if back != nil && least+back[u] != whole {
				continue
			}
			cost[u], prev[u] = least+price[k%wall], t
			line.push(q, cost[u], u)
		}
	}
	w.line = line
	if guide != nil {
		for q := range line.at { // wipe what was seen, for the next one
			for _, e := range line.at[q] {
				cost[e&(1<<queueBits-1)] = -1
			}
		}
		w.trace, cost = cost[:cap(cost)], nil
	}
	return end, cost, prev
}

// giveBack keeps the room of a search whose result is no longer needed.
func (w *World) giveBack(cost []int32) {
	if cost != nil {
		w.spare = cost[:cap(cost)]
	}
}

func (w *World) allUnseen() []int32 {
	if w.unseen == nil {
		w.unseen = make([]int32, len(w.tiles))
		for t := range w.unseen {
			w.unseen[t] = -1
		}
	}
	return w.unseen
}

// cropsDear is 1 when a planted square costs crop_cost in a search made now.
func (w *World) cropsDear(f *footing) int {
	if w.fieldDest || f.costs.crop == f.costs.grass {
		return 0
	}
	return 1
}

// queues are the squares a search still has to look at, a queue for each cost.
// An entry is one number: the time to the square, the queue and the square. So
// the smallest of the four heads is the square reached soonest, and of equals
// the one in the first queue.
type queues struct {
	at   [4][]int64
	next [4]int
	head [4]int64
}

const (
	timeBits  = 32
	queueBits = 24
	allDone   = math.MaxInt64
)

func (l *queues) clear() {
	for q := range l.at {
		l.at[q], l.next[q], l.head[q] = l.at[q][:0], 0, allDone
	}
}

func (l *queues) push(q uint8, time, t int32) {
	e := int64(time)<<timeBits | int64(q)<<queueBits | int64(t)
	if l.head[q] == allDone {
		l.head[q] = e
	}
	l.at[q] = append(l.at[q], e)
}

// pop takes the square reached soonest; -1 when all queues are empty.
func (l *queues) pop() (time, t int32) {
	e := min(l.head[0], l.head[1], l.head[2], l.head[3])
	if e == allDone {
		return 0, -1
	}
	q := e >> queueBits & 3
	l.next[q]++
	l.head[q] = allDone
	if n := l.next[q]; n < len(l.at[q]) {
		l.head[q] = l.at[q][n]
	}
	return int32(e >> timeBits), int32(e & (1<<queueBits - 1))
}

// wayBack is the search from a destination back to everybody who walks there:
// cost is the time from a square to the nearest destination, with the step onto
// that square, -1 for a square not seen yet. It is kept until the ground
// changes, and goes on from where it was when somebody further off asks.
type wayBack struct {
	cost   []int32
	line   queues
	steps  map[int]int // stepsToStore by square, for the fields of fieldGen
	fields int
}

type wayBackKey struct {
	to   int // a square, or storeDoors
	dear int
}

const (
	storeDoors = -1
	mostBacks  = 160 // ways back kept at most, or a big map takes a lot of memory
)

// dropBacks forgets the ways back that the change of the ground from f.on to
// f.next can touch, all of them without f. A search that has seen neither the
// changed square nor one beside it would have gone the same way so far.
func (w *World) dropBacks(f *footing) {
	var changed []int
	for t := 0; f != nil && t < len(w.tiles); t++ {
		if f.on[t] != f.next[t] {
			changed = append(changed, t)
		}
	}
	nbrs := w.neighbours()
	for key, b := range w.backs {
		if f != nil && !slices.ContainsFunc(changed, func(t int) bool {
			if key.dear == 0 && (f.on[t]^f.next[t]) == crops {
				return false // a crop costs these searches nothing
			}
			return t == key.to || key.to == storeDoors && w.backsNear[t] || b.cost[t] >= 0 || slices.ContainsFunc(nbrs[t][:], func(u int32) bool { return int(u) < len(b.cost) && b.cost[u] >= 0 })
		}) {
			continue
		}
		w.oldBacks = append(w.oldBacks, b)
		delete(w.backs, key)
	}
}

// wayBack is the search back from a square, or from all doors of a store, as far
// as from. It returns nil when there is no way at all.
func (w *World) wayBack(f *footing, to, from int) *wayBack {
	if to == storeDoors {
		if near := w.storeSquares(); w.backsNear == nil || &w.backsNear[0] != &near[0] {
			for dear := range f.queue {
				delete(w.backs, wayBackKey{storeDoors, dear})
			}
			w.backsNear = near
		}
	}
	key := wayBackKey{to, w.cropsDear(f)}
	queue, price := &f.queue[key.dear], &f.cost[key.dear]
	b := w.backs[key]
	if b == nil {
		if len(w.backs) == mostBacks {
			w.dropBacks(nil)
		}
		if n := len(w.oldBacks); n > 0 {
			b, w.oldBacks = w.oldBacks[n-1], w.oldBacks[:n-1]
		} else {
			b = &wayBack{cost: make([]int32, len(w.tiles))}
		}
		copy(b.cost, w.allUnseen())
		b.line.clear()
		clear(b.steps)
		begin := func(t int) {
			if k := f.on[t] % wall; queue[k] != noQueue {
				b.cost[t] = price[k]
				b.line.push(queue[k], price[k], int32(t))
			}
		}
		if to != storeDoors {
			begin(to)
		} else {
			for t, door := range w.backsNear {
				if door {
					begin(t)
				}
			}
		}
		if w.backs == nil {
			w.backs = map[wayBackKey]*wayBack{}
		}
		w.backs[key] = b
	}
	nbrs := w.neighbours()
	for b.cost[from] < 0 {
		time, t := b.line.pop()
		if t < 0 {
			return nil
		}
		inside := f.on[t] & wall
		for _, u := range nbrs[t] {
			k := f.on[u]
			q := queue[k%wall]
			if q == noQueue || b.cost[u] >= 0 || inside > k&wall { // from u into a building
				continue
			}
			b.cost[u] = time + price[k%wall]
			b.line.push(q, b.cost[u], u)
		}
	}
	return b
}

// searchTo is search from one square to another or to the nearest store's door
// (to is storeDoors). Somebody can stand on a square that is shut by now: no
// way leads back to it, so that is a plain search.
func (w *World) searchTo(from, to int) (end int, cost, prev []int32) {
	fits := func(t int) bool { return t == to }
	if to == storeDoors {
		near := w.storeSquares()
		fits = func(t int) bool { return near[t] }
	}
	f := w.footing()
	var guide *wayBack
	if len(w.bridgeHyp) == 0 && f.on[from]%footingKinds != shut {
		if guide = w.wayBack(f, to, from); guide == nil {
			return -1, nil, nil
		}
	}
	return w.searchAlong(f, []int{from}, fits, guide)
}

// findStore is find for the door of a store.
func (w *World) findStore(i int) (int, int, bool) {
	v := &w.villagers[i]
	from := v.Y*w.size + v.X
	if w.nextToStorehouse(from) {
		return v.X, v.Y, true
	}
	return w.nearestOf(from, func() (int, []int32, []int32) { return w.searchTo(from, storeDoors) })
}

// stepsToStore is how many steps the quickest way from a square to a store's
// door has, 0 when there is none. It is asked several times a tick for everybody
// who gets hungry, so the numbers are kept with the search back from the doors.
func (w *World) stepsToStore(from int) int {
	onField := w.fieldAt(from%w.size, from/w.size) >= 0
	defer func(was bool) { w.fieldDest = was }(w.fieldDest)
	w.fieldDest = w.fieldDest || onField
	var b *wayBack
	if f := w.footing(); f.on[from]%footingKinds != shut {
		if b = w.wayBack(f, storeDoors, from); b == nil {
			return 0
		}
		if b.fields != w.fieldGen {
			clear(b.steps)
			b.fields = w.fieldGen
		}
		if n, ok := b.steps[from]; ok {
			return n
		}
	}
	end, cost, prev := w.searchTo(from, storeDoors)
	n := 0
	for t := end; t >= 0 && t != from; t = int(prev[t]) {
		n++
	}
	w.giveBack(cost)
	if end >= 0 && !onField && w.fieldAt(end%w.size, end/w.size) >= 0 { // crops cost a walk to there nothing extra
		return len(w.route(from%w.size, from/w.size, end%w.size, end/w.size))
	}
	if b != nil {
		if b.steps == nil {
			b.steps = map[int]int{}
		}
		b.steps[from] = n
	}
	return n
}
