package sim

import (
	"math/rand"
	"slices"
)

// terrain.go — GOAL.md "Terrain": the seeded landscape. 2-4 lakes (connected
// patches of 12-40 water tiles), one 1-2-tile river from one edge to the
// opposite with >=2 grass fords across it, 3-6 forests (connected patches of
// 15-60 tree tiles), the field and the villager starts near the middle on
// grass, 20 bushes on grass next to a forest, no lone water tiles, and every
// grass tile reachable from every other. Everything draws from the world's
// seeded rng (determinism is a hard goal); blob growth never encloses a grass
// tile, and features stay clear of the field margin and of the fords.

// riverRow is one band row of the river: pos is the row (vertical river) or
// column (horizontal river) it spans, cols the band's contiguous tile
// coordinates on the perpendicular axis, ford marks a grass crossing (GOAL:
// the river has at least 2 fords).
type riverRow struct {
	pos  int
	cols []int
	ford bool
}

// riverIndex maps one band row's tile (pos, col) to its tile index.
func (w *World) riverIndex(pos, col int) int {
	if w.riverVertical {
		return pos*w.size + col
	}
	return col*w.size + pos
}

// margin is how far the middle of the map, a square of the default size, is
// from the edges. It is 0 on a map of that size.
func (w *World) margin() int { return (w.size - DefaultMapSize) / 2 }

// inMiddle reports whether tile i lies in the middle of the map. The middle is
// made like a whole map of the default size, so that a village finds the same
// within reach on every map.
func (w *World) inMiddle(i int) bool {
	x, y, m := i%w.size, i/w.size, w.margin()
	return x >= m && x < w.size-m && y >= m && y < w.size-m
}

// around is how many of something the land around the middle holds, to be as
// full as a middle with n of them.
func (w *World) around(n int) int {
	const middle = DefaultMapSize * DefaultMapSize
	return (n*(w.size*w.size-middle) + middle/2) / middle
}

// somewhere draws a tile in the middle, or around it on a bigger map.
func (w *World) somewhere(rng *rand.Rand, middle bool) (x, y int) {
	if m := w.margin(); middle {
		return m + rng.Intn(DefaultMapSize), m + rng.Intn(DefaultMapSize)
	}
	for {
		if x, y = rng.Intn(w.size), rng.Intn(w.size); !w.inMiddle(y*w.size + x) {
			return x, y
		}
	}
}

// riverBand returns the set of tile indices the river corridor occupies
// (ford tiles included — they are grass, not water).
func (w *World) riverBand() map[int]bool {
	band := map[int]bool{}
	for _, row := range w.river {
		for _, col := range row.cols {
			band[w.riverIndex(row.pos, col)] = true
		}
	}
	return band
}

// generateRiver carves the one river (GOAL: 1-2 tiles wide, one edge to the
// opposite, >=2 grass fords). A 1-wide river runs straight; a 2-wide one
// meanders by a tile per row, its bands overlapping so the water stays
// 4-connected. The band never enters the field margin (tiles 28..35 of the
// middle on the perpendicular axis), so the field carve below never cuts it.
func (w *World) generateRiver() {
	w.riverVertical = w.rng.Intn(2) == 0
	width := 1 + w.rng.Intn(2) // GOAL: 1 or 2 tiles wide
	var lo, hi, base int
	if w.rng.Intn(2) == 0 { // left / top side
		lo, hi = 4, 27-width
		base = 10 + w.rng.Intn(16)
	} else { // right / bottom side
		lo, hi = 36, 60-width
		base = 38 + w.rng.Intn(16)
	}
	fordA := 8 + w.rng.Intn(14)  // two well-spaced fords (GOAL: >=2)
	fordB := 36 + w.rng.Intn(14) // segments between them stay >=8 tiles
	m := w.margin()
	fords := []int{m + fordA, m + fordB}
	if m > 0 { // and one on either side of the middle
		fords = append(fords, m/4+w.rng.Intn(m/2), w.size-m+m/4+w.rng.Intn(m/2))
	}
	lo, hi, base = lo+m, hi+m, base+m
	x := base
	if x < lo {
		x = lo
	}
	if x > hi {
		x = hi
	}
	for pos := 0; pos < w.size; pos++ {
		if x < lo {
			x = lo
		}
		if x > hi {
			x = hi
		}
		ford := slices.Contains(fords, pos)
		cols := make([]int, width)
		for c := 0; c < width; c++ {
			col := x + c
			cols[c] = col
			i := w.riverIndex(pos, col)
			if ford {
				w.tiles[i] = Grass
				w.fordAt[i] = true
			} else {
				w.tiles[i] = Water
			}
		}
		w.river = append(w.river, riverRow{pos: pos, cols: cols, ford: ford})
		if width == 2 {
			x += w.rng.Intn(3) - 1
		}
	}
}

// fieldMargin reports whether tile i lies within two tiles of the farm field
// (features never touch the field's neighbourhood).
func (w *World) fieldMargin(i int) bool {
	x, y := i%w.size, i/w.size
	side := w.fieldSize
	if side <= 0 {
		side = FieldSize
	}
	x, y = x-w.margin(), y-w.margin()
	return x >= FieldX0-2 && x < FieldX0+side+2 && y >= FieldY0-2 && y < FieldY0+side+2
}

// nextToFord reports whether tile i touches a ford tile orthogonally (the
// crossings stay clear so villagers can use them).
func (w *World) nextToFord(i int) bool {
	x, y := i%w.size, i/w.size
	for _, d := range dirs {
		nx, ny := x+d[0], y+d[1]
		if nx < 0 || ny < 0 || nx >= w.size || ny >= w.size {
			continue
		}
		if w.fordAt[ny*w.size+nx] {
			return true
		}
	}
	return false
}

// lakeSpot reports whether a lake tile may stand at (x,y): grass, clear of
// the field margin and the fords, and never orthogonally adjacent to water
// outside its own patch (lakes stay separate 12-40-tile patches, clear of
// the river).
func (w *World) lakeSpot(x, y int, self map[int]bool) bool {
	i := y*w.size + x
	if w.tiles[i] != Grass || w.fieldMargin(i) || w.nextToFord(i) {
		return false
	}
	for _, d := range dirs {
		nx, ny := x+d[0], y+d[1]
		if nx < 0 || ny < 0 || nx >= w.size || ny >= w.size {
			continue
		}
		if w.tiles[ny*w.size+nx] == Water && !self[ny*w.size+nx] {
			return false
		}
	}
	return true
}

// forestSpot reports whether a forest tile may stand at (x,y): grass, clear
// of the field margin, the fords and water, and never orthogonally adjacent
// to a tree outside its own patch (forests stay separate 15-60-tile patches).
func (w *World) forestSpot(x, y int, self map[int]bool) bool {
	i := y*w.size + x
	if w.tiles[i] != Grass || w.fieldMargin(i) || w.nextToFord(i) {
		return false
	}
	for _, d := range dirs {
		nx, ny := x+d[0], y+d[1]
		if nx < 0 || ny < 0 || nx >= w.size || ny >= w.size {
			continue
		}
		j := ny*w.size + nx
		if (w.tiles[j] == Water || w.tiles[j] == Tree) && !self[j] {
			return false
		}
	}
	return true
}

// growBlob grows one connected patch of exactly target tiles of kind. It
// seeds the walk at random tiles (64 attempts), then at the first scan-order
// tile, and gives up only if no seed can reach the target. middle says where
// the patch begins.
func (w *World) growBlob(kind, target int, spot func(x, y int, self map[int]bool) bool, middle bool) bool {
	for attempt := 0; attempt < 64; attempt++ {
		x, y := w.somewhere(w.rng, middle)
		if spot(x, y, nil) && w.growFrom(x, y, kind, target, spot) {
			return true
		}
	}
	for y := 0; y < w.size; y++ {
		for x := 0; x < w.size; x++ {
			if w.inMiddle(y*w.size+x) == middle && spot(x, y, nil) && w.growFrom(x, y, kind, target, spot) {
				return true
			}
		}
	}
	return false
}

// growFrom walks one patch outward from (sx,sy) until it holds target tiles;
// a stuck walk undoes itself and reports false. Growth never encloses a
// grass tile (GOAL: every grass tile reachable).
func (w *World) growFrom(sx, sy, kind, target int, spot func(x, y int, self map[int]bool) bool) bool {
	// The first tile can shut a pocket of grass off too. On the default size that
	// goes unchecked, or some of its maps would change.
	if w.margin() > 0 && !w.keepsGrassConnected(sx, sy, kind) {
		return false
	}
	patch := [][2]int{{sx, sy}}
	self := map[int]bool{sy*w.size + sx: true}
	w.tiles[sy*w.size+sx] = kind
	for len(patch) < target {
		var cands [][2]int
		seenC := map[int]bool{}
		for _, p := range patch {
			for _, d := range dirs {
				nx, ny := p[0]+d[0], p[1]+d[1]
				if nx < 0 || ny < 0 || nx >= w.size || ny >= w.size {
					continue
				}
				j := ny*w.size + nx
				if seenC[j] || !spot(nx, ny, self) {
					continue
				}
				seenC[j] = true
				cands = append(cands, [2]int{nx, ny})
			}
		}
		if len(cands) == 0 {
			break
		}
		w.rng.Shuffle(len(cands), func(i, j int) { cands[i], cands[j] = cands[j], cands[i] })
		placed := false
		for _, c := range cands {
			if !w.keepsGrassConnected(c[0], c[1], kind) {
				continue
			}
			j := c[1]*w.size + c[0]
			w.tiles[j] = kind
			self[j] = true
			patch = append(patch, c)
			placed = true
			break
		}
		if !placed {
			break
		}
	}
	if len(patch) == target {
		return true
	}
	for _, p := range patch {
		w.tiles[p[1]*w.size+p[0]] = Grass
	}
	return false
}

// keepsGrassConnected reports whether turning (x,y) into kind would leave
// some grass tile unreachable: it flood-fills (x,y) blocked from one grass
// neighbour of (x,y) and requires the tile's other grass neighbours to be
// reached.
func (w *World) keepsGrassConnected(x, y, kind int) bool {
	var nb [][2]int
	for _, d := range dirs {
		nx, ny := x+d[0], y+d[1]
		if nx < 0 || ny < 0 || nx >= w.size || ny >= w.size {
			continue
		}
		if w.tiles[ny*w.size+nx] == Grass {
			nb = append(nb, [2]int{nx, ny})
		}
	}
	if len(nb) == 0 {
		return true // an isolated grass tile predates this step; nothing to bridge
	}
	if len(nb) == 1 {
		return false // the end of a dead end is never taken, or every map would change
	}
	i0 := nb[0][1]*w.size + nb[0][0]
	target := y*w.size + x
	seen := make([]bool, len(w.tiles))
	seen[i0] = true
	queue := []int{i0}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		px, py := p%w.size, p/w.size
		for _, d := range dirs {
			nx, ny := px+d[0], py+d[1]
			if nx < 0 || ny < 0 || nx >= w.size || ny >= w.size {
				continue
			}
			j := ny*w.size + nx
			if j == target || w.tiles[j] != Grass || seen[j] {
				continue
			}
			seen[j] = true
			all := true
			for _, g := range nb {
				if !seen[g[1]*w.size+g[0]] {
					all = false
					break
				}
			}
			if all {
				return true // every neighbour reached: nothing bridged away
			}
			queue = append(queue, j)
		}
	}
	return false
}

// generateLakes places the 2-4 lakes (GOAL: connected patches of 12-40
// water tiles).
func (w *World) generateLakes() {
	river := w.TerrainCounts()["water"]
	n := 2 + w.rng.Intn(3)
	for i := 0; i < n; i++ {
		w.growBlob(Water, 12+w.rng.Intn(29), w.lakeSpot, true)
	}
	if w.margin() == 0 {
		return
	}
	// The one river does not fill a bigger map as well: lakes, of 26 tiles on
	// average, make up for it.
	n = w.around(2+w.rng.Intn(3)) + river*(w.size-DefaultMapSize)/DefaultMapSize/26
	for i := 0; i < n; i++ {
		w.growBlob(Water, 12+w.rng.Intn(29), w.lakeSpot, false)
	}
}

// generateForests places the 3-6 forests (GOAL: connected patches of 15-60
// tree tiles).
func (w *World) generateForests() {
	n := 3 + w.rng.Intn(4)
	for i := 0; i < n; i++ {
		w.growBlob(Tree, 15+w.rng.Intn(46), w.forestSpot, true)
	}
	if w.margin() == 0 {
		return
	}
	n = w.around(3 + w.rng.Intn(4))
	for i := 0; i < n; i++ {
		w.growBlob(Tree, 15+w.rng.Intn(46), w.forestSpot, false)
	}
}

// bushCandidates returns the grass tiles (scan order) orthogonally adjacent
// to at least one tree tile, off the field — the tiles a berry bush may
// stand on (GOAL: the 20 bushes stand on grass next to a forest) — in the
// middle of the map, or around it.
func (w *World) bushCandidates(middle bool) []int {
	var out []int
	for i, tl := range w.tiles {
		if tl != Grass || w.isField(i) || w.inMiddle(i) != middle {
			continue
		}
		x, y := i%w.size, i/w.size
		for _, d := range dirs {
			nx, ny := x+d[0], y+d[1]
			if nx < 0 || ny < 0 || nx >= w.size || ny >= w.size {
				continue
			}
			if w.tiles[ny*w.size+nx] == Tree {
				out = append(out, i)
				break
			}
		}
	}
	return out
}

// growForestsForBushes extends the forests deterministically until at least
// want grass tiles in the middle stand next to a forest — GOAL needs 20 bushes there
// whatever the forest draw. New trees keep the forest rules (clear of water,
// the field margin, the fords) and never enclose grass.
func (w *World) growForestsForBushes(want int) {
	cands := w.bushCandidates(true)
	trees := 0
	for i, tl := range w.tiles {
		if tl == Tree && w.inMiddle(i) {
			trees++
		}
	}
	for len(cands) < want && trees < 6*60 {
		progress := false
		for i, tl := range w.tiles {
			if progress || tl != Tree || !w.inMiddle(i) {
				continue
			}
			x, y := i%w.size, i/w.size
			for _, d := range dirs {
				nx, ny := x+d[0], y+d[1]
				if nx < 0 || ny < 0 || nx >= w.size || ny >= w.size {
					continue
				}
				j := ny*w.size + nx
				if w.tiles[j] != Grass || w.fieldMargin(j) || w.nextToFord(j) {
					continue
				}
				waterNear := false
				for _, d2 := range dirs {
					mx, my := nx+d2[0], ny+d2[1]
					if mx < 0 || my < 0 || mx >= w.size || my >= w.size {
						continue
					}
					if w.tiles[my*w.size+mx] == Water {
						waterNear = true
					}
				}
				if waterNear || !w.keepsGrassConnected(nx, ny, Tree) {
					continue
				}
				w.tiles[j] = Tree
				trees++
				progress = true
				break
			}
		}
		if !progress {
			break
		}
		cands = w.bushCandidates(true)
	}
}

// TerrainCounts counts the map's tiles by kind — what `run --metrics`
// reports (GOAL outcome 3). It works for a fresh and a loaded world alike.
func (w *World) TerrainCounts() map[string]int {
	c := map[string]int{"grass": 0, "tree": 0, "water": 0}
	for _, tl := range w.tiles {
		switch tl {
		case Tree:
			c["tree"]++
		case Water:
			c["water"]++
		default:
			c["grass"]++
		}
	}
	return c
}

// rockSpot reports whether a rock tile may stand at (x,y): grass, clear of
// the field margin, and never orthogonally adjacent to water, trees, bushes
// or another rock outside its own patch (outcrops stay separate patches of
// 6-20 tiles, GOAL goal-4 "Stone").
func (w *World) rockSpot(x, y int, self map[int]bool) bool {
	i := y*w.size + x
	if w.tiles[i] != Grass || w.fieldMargin(i) {
		return false
	}
	for _, d := range dirs {
		nx, ny := x+d[0], y+d[1]
		if nx < 0 || ny < 0 || nx >= w.size || ny >= w.size {
			continue
		}
		j := ny*w.size + nx
		if w.tiles[j] == Water || w.tiles[j] == Tree || w.isBush(j) {
			return false
		}
		if _, ok := w.rockAt[j]; ok && !self[j] {
			return false
		}
	}
	return true
}

// generateRocks carves the terrain's rock outcrops (GOAL goal-4 "Stone"):
// 2-4 connected outcrops of 6-20 rock tiles on grass. A rock tile is an
// overlay on a grass tile — the tile stays Grass, so outcrops are walkable
// and the grass connectivity never moves; each tile holds
// RockStonePerTile stone and the quarry drains it to plain grass. An
// outcrop that cannot reach its target shrinks toward RockBlobMin before
// the walk gives up.
func (w *World) generateRocks() {
	w.rockAt = map[int]int{}
	// The outcrops draw from their own seeded stream: the landscape rng (and
	// with it every river, lake, forest, bush and start of the pre-goal-4
	// worlds) never moves — the rocks are an overlay on the old map (GOAL
	// outcome 6's goldens and the M5 rain-vs-dry field comparison keep
	// their seeds-1 terrain).
	w.rockRng = rand.New(rand.NewSource(w.seed ^ 0x526F636B)) // "Rock"
	w.growRocks(RockOutcropMin+w.rockRng.Intn(RockOutcropMax-RockOutcropMin+1), true)
	if w.margin() > 0 {
		w.growRocks(w.around(RockOutcropMin+w.rockRng.Intn(RockOutcropMax-RockOutcropMin+1)), false)
	}
}

func (w *World) growRocks(n int, middle bool) {
	for o := 0; o < n; o++ {
		target := RockBlobMin + w.rockRng.Intn(RockBlobMax-RockBlobMin+1)
		for t := target; t >= RockBlobMin; t-- {
			if w.growRockBlob(t, middle) {
				break
			}
		}
	}
}

// growRockBlob places one rock outcrop of exactly target tiles: random
// seeds first (64 attempts), then the scan order (the growBlob pattern).
func (w *World) growRockBlob(target int, middle bool) bool {
	for attempt := 0; attempt < 64; attempt++ {
		x, y := w.somewhere(w.rockRng, middle)
		if w.rockSpot(x, y, nil) && w.growRockFrom(x, y, target) {
			return true
		}
	}
	for y := 0; y < w.size; y++ {
		for x := 0; x < w.size; x++ {
			if w.inMiddle(y*w.size+x) == middle && w.rockSpot(x, y, nil) && w.growRockFrom(x, y, target) {
				return true
			}
		}
	}
	return false
}

// growRockFrom walks one outcrop outward from (sx,sy) until it holds target
// tiles; a stuck walk undoes itself and reports false.
func (w *World) growRockFrom(sx, sy, target int) bool {
	patch := [][2]int{{sx, sy}}
	self := map[int]bool{sy*w.size + sx: true}
	w.rockAt[sy*w.size+sx] = RockStonePerTile
	for len(patch) < target {
		var cands [][2]int
		seenC := map[int]bool{}
		for _, p := range patch {
			for _, d := range dirs {
				nx, ny := p[0]+d[0], p[1]+d[1]
				if nx < 0 || ny < 0 || nx >= w.size || ny >= w.size {
					continue
				}
				j := ny*w.size + nx
				if seenC[j] || !w.rockSpot(nx, ny, self) {
					continue
				}
				if _, owned := w.rockAt[j]; owned {
					continue // the patch's own tile, not a new one
				}
				seenC[j] = true
				cands = append(cands, [2]int{nx, ny})
			}
		}
		if len(cands) == 0 {
			break
		}
		w.rockRng.Shuffle(len(cands), func(i, j int) { cands[i], cands[j] = cands[j], cands[i] })
		c := cands[0]
		j := c[1]*w.size + c[0]
		w.rockAt[j] = RockStonePerTile
		self[j] = true
		patch = append(patch, c)
	}
	if len(patch) == target {
		return true
	}
	for _, p := range patch {
		delete(w.rockAt, p[1]*w.size+p[0])
	}
	return false
}
