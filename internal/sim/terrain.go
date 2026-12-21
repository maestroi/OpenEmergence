package sim

import "math/rand"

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
func riverIndex(vertical bool, pos, col int) int {
	if vertical {
		return pos*MapSize + col
	}
	return col*MapSize + pos
}

// riverBand returns the set of tile indices the river corridor occupies
// (ford tiles included — they are grass, not water).
func (w *World) riverBand() map[int]bool {
	band := map[int]bool{}
	for _, row := range w.river {
		for _, col := range row.cols {
			band[riverIndex(w.riverVertical, row.pos, col)] = true
		}
	}
	return band
}

// generateRiver carves the one river (GOAL: 1-2 tiles wide, one edge to the
// opposite, >=2 grass fords). A 1-wide river runs straight; a 2-wide one
// meanders by a tile per row, its bands overlapping so the water stays
// 4-connected. The band never enters the field margin (tiles 28..35 on the
// perpendicular axis), so the field carve below never cuts it.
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
	x := base
	if x < lo {
		x = lo
	}
	if x > hi {
		x = hi
	}
	for pos := 0; pos < MapSize; pos++ {
		if x < lo {
			x = lo
		}
		if x > hi {
			x = hi
		}
		ford := pos == fordA || pos == fordB
		cols := make([]int, width)
		for c := 0; c < width; c++ {
			col := x + c
			cols[c] = col
			i := riverIndex(w.riverVertical, pos, col)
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
	x, y := i%MapSize, i/MapSize
	side := w.fieldSize
	if side <= 0 {
		side = FieldSize
	}
	return x >= FieldX0-2 && x < FieldX0+side+2 && y >= FieldY0-2 && y < FieldY0+side+2
}

// nextToFord reports whether tile i touches a ford tile orthogonally (the
// crossings stay clear so villagers can use them).
func (w *World) nextToFord(i int) bool {
	x, y := i%MapSize, i/MapSize
	for _, d := range dirs {
		nx, ny := x+d[0], y+d[1]
		if nx < 0 || ny < 0 || nx >= MapSize || ny >= MapSize {
			continue
		}
		if w.fordAt[ny*MapSize+nx] {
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
	i := y*MapSize + x
	if w.tiles[i] != Grass || w.fieldMargin(i) || w.nextToFord(i) {
		return false
	}
	for _, d := range dirs {
		nx, ny := x+d[0], y+d[1]
		if nx < 0 || ny < 0 || nx >= MapSize || ny >= MapSize {
			continue
		}
		if w.tiles[ny*MapSize+nx] == Water && !self[ny*MapSize+nx] {
			return false
		}
	}
	return true
}

// forestSpot reports whether a forest tile may stand at (x,y): grass, clear
// of the field margin, the fords and water, and never orthogonally adjacent
// to a tree outside its own patch (forests stay separate 15-60-tile patches).
func (w *World) forestSpot(x, y int, self map[int]bool) bool {
	i := y*MapSize + x
	if w.tiles[i] != Grass || w.fieldMargin(i) || w.nextToFord(i) {
		return false
	}
	for _, d := range dirs {
		nx, ny := x+d[0], y+d[1]
		if nx < 0 || ny < 0 || nx >= MapSize || ny >= MapSize {
			continue
		}
		j := ny*MapSize + nx
		if (w.tiles[j] == Water || w.tiles[j] == Tree) && !self[j] {
			return false
		}
	}
	return true
}

// growBlob grows one connected patch of exactly target tiles of kind. It
// seeds the walk at random tiles (64 attempts), then at the first scan-order
// tile, and gives up only if no seed can reach the target.
func (w *World) growBlob(kind, target int, spot func(x, y int, self map[int]bool) bool) bool {
	for attempt := 0; attempt < 64; attempt++ {
		x, y := w.rng.Intn(MapSize), w.rng.Intn(MapSize)
		if spot(x, y, nil) && w.growFrom(x, y, kind, target, spot) {
			return true
		}
	}
	for y := 0; y < MapSize; y++ {
		for x := 0; x < MapSize; x++ {
			if spot(x, y, nil) && w.growFrom(x, y, kind, target, spot) {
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
	patch := [][2]int{{sx, sy}}
	self := map[int]bool{sy*MapSize + sx: true}
	w.tiles[sy*MapSize+sx] = kind
	for len(patch) < target {
		var cands [][2]int
		seenC := map[int]bool{}
		for _, p := range patch {
			for _, d := range dirs {
				nx, ny := p[0]+d[0], p[1]+d[1]
				if nx < 0 || ny < 0 || nx >= MapSize || ny >= MapSize {
					continue
				}
				j := ny*MapSize + nx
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
			j := c[1]*MapSize + c[0]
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
		w.tiles[p[1]*MapSize+p[0]] = Grass
	}
	return false
}

// keepsGrassConnected reports whether turning (x,y) into kind would leave
// some grass tile unreachable: it flood-fills (x,y) blocked from one grass
// neighbour of (x,y) and requires the tile's other grass neighbours to be
// reached. A tile with fewer than two grass neighbours cannot bridge
// anything away while grass starts connected (the invariant every step
// maintains), so it always passes.
func (w *World) keepsGrassConnected(x, y, kind int) bool {
	var nb [][2]int
	for _, d := range dirs {
		nx, ny := x+d[0], y+d[1]
		if nx < 0 || ny < 0 || nx >= MapSize || ny >= MapSize {
			continue
		}
		if w.tiles[ny*MapSize+nx] == Grass {
			nb = append(nb, [2]int{nx, ny})
		}
	}
	if len(nb) == 0 {
		return true // an isolated grass tile predates this step; nothing to bridge
	}
	if len(nb) == 1 {
		// Blocking (x,y) keeps grass connected iff its single grass neighbour
		// g still reaches every grass tile (g's other edge may lead to a
		// dead-end island, so the whole map must be flooded).
		return w.floodAllGrass(nb[0][0], nb[0][1], x, y)
	}
	i0 := nb[0][1]*MapSize + nb[0][0]
	target := y*MapSize + x
	seen := map[int]bool{i0: true}
	queue := []int{i0}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		px, py := p%MapSize, p/MapSize
		for _, d := range dirs {
			nx, ny := px+d[0], py+d[1]
			if nx < 0 || ny < 0 || nx >= MapSize || ny >= MapSize {
				continue
			}
			j := ny*MapSize + nx
			if j == target || w.tiles[j] != Grass || seen[j] {
				continue
			}
			seen[j] = true
			all := true
			for _, g := range nb {
				if !seen[g[1]*MapSize+g[0]] {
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

// floodAllGrass reports whether every grass tile is reachable from (sx,sy)
// while (bx,by) is blocked — the len(nb)==1 case of keepsGrassConnected,
// where the single neighbour's component must still cover the whole map.
func (w *World) floodAllGrass(sx, sy, bx, by int) bool {
	block := by*MapSize + bx
	start := sy*MapSize + sx
	total := 0
	for _, tl := range w.tiles {
		if tl == Grass {
			total++
		}
	}
	if start == block {
		return false
	}
	seen := map[int]bool{start: true}
	queue := []int{start}
	reached := 1
	for len(queue) > 0 && reached < total {
		p := queue[0]
		queue = queue[1:]
		px, py := p%MapSize, p/MapSize
		for _, d := range dirs {
			nx, ny := px+d[0], py+d[1]
			if nx < 0 || ny < 0 || nx >= MapSize || ny >= MapSize {
				continue
			}
			j := ny*MapSize + nx
			if j == block || w.tiles[j] != Grass || seen[j] {
				continue
			}
			seen[j] = true
			reached++
			queue = append(queue, j)
		}
	}
	return reached == total
}

// generateLakes places the 2-4 lakes (GOAL: connected patches of 12-40
// water tiles).
func (w *World) generateLakes() {
	n := 2 + w.rng.Intn(3)
	for i := 0; i < n; i++ {
		w.growBlob(Water, 12+w.rng.Intn(29), w.lakeSpot)
	}
}

// generateForests places the 3-6 forests (GOAL: connected patches of 15-60
// tree tiles).
func (w *World) generateForests() {
	n := 3 + w.rng.Intn(4)
	for i := 0; i < n; i++ {
		w.growBlob(Tree, 15+w.rng.Intn(46), w.forestSpot)
	}
}

// bushCandidates returns the grass tiles (scan order) orthogonally adjacent
// to at least one tree tile, off the field — the tiles a berry bush may
// stand on (GOAL: the 20 bushes stand on grass next to a forest).
func (w *World) bushCandidates() []int {
	var out []int
	for i, tl := range w.tiles {
		if tl != Grass || w.isField(i) {
			continue
		}
		x, y := i%MapSize, i/MapSize
		for _, d := range dirs {
			nx, ny := x+d[0], y+d[1]
			if nx < 0 || ny < 0 || nx >= MapSize || ny >= MapSize {
				continue
			}
			if w.tiles[ny*MapSize+nx] == Tree {
				out = append(out, i)
				break
			}
		}
	}
	return out
}

// growForestsForBushes extends the forests deterministically until at least
// want grass tiles stand next to a forest — GOAL needs 20 bushes there
// whatever the forest draw. New trees keep the forest rules (clear of water,
// the field margin, the fords) and never enclose grass.
func (w *World) growForestsForBushes(want int) {
	cands := w.bushCandidates()
	trees := 0
	for _, tl := range w.tiles {
		if tl == Tree {
			trees++
		}
	}
	for len(cands) < want && trees < 6*60 {
		progress := false
		for i, tl := range w.tiles {
			if progress || tl != Tree {
				continue
			}
			x, y := i%MapSize, i/MapSize
			for _, d := range dirs {
				nx, ny := x+d[0], y+d[1]
				if nx < 0 || ny < 0 || nx >= MapSize || ny >= MapSize {
					continue
				}
				j := ny*MapSize + nx
				if w.tiles[j] != Grass || w.fieldMargin(j) || w.nextToFord(j) {
					continue
				}
				waterNear := false
				for _, d2 := range dirs {
					mx, my := nx+d2[0], ny+d2[1]
					if mx < 0 || my < 0 || mx >= MapSize || my >= MapSize {
						continue
					}
					if w.tiles[my*MapSize+mx] == Water {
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
		cands = w.bushCandidates()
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
	i := y*MapSize + x
	if w.tiles[i] != Grass || w.fieldMargin(i) {
		return false
	}
	for _, d := range dirs {
		nx, ny := x+d[0], y+d[1]
		if nx < 0 || ny < 0 || nx >= MapSize || ny >= MapSize {
			continue
		}
		j := ny*MapSize + nx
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
	n := RockOutcropMin + w.rockRng.Intn(RockOutcropMax-RockOutcropMin+1)
	for o := 0; o < n; o++ {
		target := RockBlobMin + w.rockRng.Intn(RockBlobMax-RockBlobMin+1)
		for t := target; t >= RockBlobMin; t-- {
			if w.growRockBlob(t) {
				break
			}
		}
	}
}

// growRockBlob places one rock outcrop of exactly target tiles: random
// seeds first (64 attempts), then the scan order (the growBlob pattern).
func (w *World) growRockBlob(target int) bool {
	for attempt := 0; attempt < 64; attempt++ {
		x, y := w.rockRng.Intn(MapSize), w.rockRng.Intn(MapSize)
		if w.rockSpot(x, y, nil) && w.growRockFrom(x, y, target) {
			return true
		}
	}
	for y := 0; y < MapSize; y++ {
		for x := 0; x < MapSize; x++ {
			if w.rockSpot(x, y, nil) && w.growRockFrom(x, y, target) {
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
	self := map[int]bool{sy*MapSize + sx: true}
	w.rockAt[sy*MapSize+sx] = RockStonePerTile
	for len(patch) < target {
		var cands [][2]int
		seenC := map[int]bool{}
		for _, p := range patch {
			for _, d := range dirs {
				nx, ny := p[0]+d[0], p[1]+d[1]
				if nx < 0 || ny < 0 || nx >= MapSize || ny >= MapSize {
					continue
				}
				j := ny*MapSize + nx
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
		j := c[1]*MapSize + c[0]
		w.rockAt[j] = RockStonePerTile
		self[j] = true
		patch = append(patch, c)
	}
	if len(patch) == target {
		return true
	}
	for _, p := range patch {
		delete(w.rockAt, p[1]*MapSize+p[0])
	}
	return false
}
