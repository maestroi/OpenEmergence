package sim

// terrain_test.go — M3 (GOAL.md "Terrain" is the reference data, seeds 1-20):
// 2-4 lakes, each one connected patch of 12-40 water tiles; one river 1-2
// tiles wide from one edge to the opposite with >=2 grass fords across it;
// 3-6 forests, each one connected patch of 15-60 tree tiles; every grass tile
// reachable from every other; the 16-tile field and the villager starts near
// the middle on grass; the 20 bushes on grass next to a forest; no lone water
// tiles. The numbers below are GOAL.md's, never recorded from this build.

import "testing"

const terrainSeedCount = 20 // GOAL.md: the rules hold "for seeds 1-20"

// compsOf returns the 4-connected components of the tiles of one kind.
func compsOf(tiles []int, kind int) [][]int {
	var comps [][]int
	seen := make([]bool, len(tiles))
	for i, tl := range tiles {
		if tl != kind || seen[i] {
			continue
		}
		var comp []int
		queue := []int{i}
		seen[i] = true
		for len(queue) > 0 {
			p := queue[0]
			queue = queue[1:]
			comp = append(comp, p)
			x, y := p%MapSize, p/MapSize
			for _, d := range dirs {
				nx, ny := x+d[0], y+d[1]
				if nx < 0 || ny < 0 || nx >= MapSize || ny >= MapSize {
					continue
				}
				j := ny*MapSize + nx
				if tiles[j] == kind && !seen[j] {
					seen[j] = true
					queue = append(queue, j)
				}
			}
		}
		comps = append(comps, comp)
	}
	return comps
}

func TestTerrainLakes(t *testing.T) {
	for seed := int64(1); seed <= terrainSeedCount; seed++ {
		w := NewWorld(seed)
		tiles := w.Tiles()
		band := w.riverBand()
		lakes, riverSegs := 0, 0
		for _, c := range compsOf(tiles, Water) {
			isRiver := false
			for _, i := range c {
				if band[i] {
					isRiver = true
					break
				}
			}
			if isRiver {
				riverSegs++
				continue
			}
			lakes++
			if len(c) < 12 || len(c) > 40 {
				t.Fatalf("seed %d: lake of %d water tiles (GOAL: 12-40)", seed, len(c))
			}
		}
		if lakes < 2 || lakes > 4 {
			t.Fatalf("seed %d: %d lakes (GOAL: 2-4)", seed, lakes)
		}
		if riverSegs < 1 {
			t.Fatalf("seed %d: the river carries no water at all", seed)
		}
	}
}

func TestTerrainRiver(t *testing.T) {
	for seed := int64(1); seed <= terrainSeedCount; seed++ {
		w := NewWorld(seed)
		tiles := w.Tiles()
		if len(w.river) != MapSize {
			t.Fatalf("seed %d: river has %d band rows, want %d (one edge to the opposite)", seed, len(w.river), MapSize)
		}
		fords := 0
		for k, row := range w.river {
			if row.pos != k {
				t.Fatalf("seed %d: band row %d sits at pos %d (must cover 0..%d)", seed, k, row.pos, MapSize-1)
			}
			if len(row.cols) < 1 || len(row.cols) > 2 {
				t.Fatalf("seed %d: river is %d tiles wide (GOAL: 1-2)", seed, len(row.cols))
			}
			for c := 1; c < len(row.cols); c++ {
				if row.cols[c] != row.cols[c-1]+1 {
					t.Fatalf("seed %d: band row %d is not contiguous: %v", seed, k, row.cols)
				}
			}
			if k > 0 {
				touch := false
				for _, a := range row.cols {
					for _, b := range w.river[k-1].cols {
						if d := a - b; d >= -1 && d <= 1 {
							touch = true
						}
					}
				}
				if !touch {
					t.Fatalf("seed %d: band rows %d/%d do not touch: %v / %v", seed, k-1, k, w.river[k-1].cols, row.cols)
				}
			}
			if row.ford {
				fords++
				for _, col := range row.cols {
					i := riverIndex(w.riverVertical, row.pos, col)
					if tiles[i] != Grass {
						t.Fatalf("seed %d: ford tile %d is not grass", seed, i)
					}
				}
				// A ford must be crossable: grass on both sides of the band.
				lo, hi := row.cols[0], row.cols[len(row.cols)-1]
				for _, col := range []int{lo - 1, hi + 1} {
					i := riverIndex(w.riverVertical, row.pos, col)
					x, y := i%MapSize, i/MapSize
					if x < 0 || y < 0 || x >= MapSize || y >= MapSize || tiles[i] != Grass {
						t.Fatalf("seed %d: ford band %v row %d has no grass crossing beside col %d", seed, row.cols, row.pos, col)
					}
				}
			} else {
				for _, col := range row.cols {
					i := riverIndex(w.riverVertical, row.pos, col)
					if tiles[i] != Water {
						t.Fatalf("seed %d: river band tile %d is not water", seed, i)
					}
				}
			}
		}
		if fords < 2 {
			t.Fatalf("seed %d: %d fords (GOAL: >=2)", seed, fords)
		}
	}
}

func TestTerrainNoLoneWater(t *testing.T) {
	for seed := int64(1); seed <= terrainSeedCount; seed++ {
		w := NewWorld(seed)
		tiles := w.Tiles()
		for i, tl := range tiles {
			if tl != Water {
				continue
			}
			x, y := i%MapSize, i/MapSize
			touches := false
			for _, d := range dirs {
				nx, ny := x+d[0], y+d[1]
				if nx < 0 || ny < 0 || nx >= MapSize || ny >= MapSize {
					continue
				}
				if tiles[ny*MapSize+nx] == Water {
					touches = true
				}
			}
			if !touches {
				t.Fatalf("seed %d: lone water tile at (%d,%d) (GOAL: every water tile touches another)", seed, x, y)
			}
		}
	}
}

func TestTerrainForests(t *testing.T) {
	for seed := int64(1); seed <= terrainSeedCount; seed++ {
		w := NewWorld(seed)
		comps := compsOf(w.Tiles(), Tree)
		if len(comps) < 3 || len(comps) > 6 {
			t.Fatalf("seed %d: %d forest patches (GOAL: 3-6)", seed, len(comps))
		}
		for k, c := range comps {
			if len(c) < 15 || len(c) > 60 {
				t.Fatalf("seed %d: forest %d has %d tree tiles (GOAL: 15-60)", seed, k, len(c))
			}
		}
	}
}

func TestTerrainBushes(t *testing.T) {
	for seed := int64(1); seed <= terrainSeedCount; seed++ {
		w := NewWorld(seed)
		tiles := w.Tiles()
		bs := w.Bushes()
		if len(bs) != BushCount {
			t.Fatalf("seed %d: %d bushes (GOAL: %d)", seed, len(bs), BushCount)
		}
		seen := map[int]bool{}
		for _, b := range bs {
			i := b.Y*MapSize + b.X
			if tiles[i] != Grass {
				t.Fatalf("seed %d: bush at (%d,%d) is not on grass", seed, b.X, b.Y)
			}
			if w.isField(i) {
				t.Fatalf("seed %d: bush at (%d,%d) stands on the field", seed, b.X, b.Y)
			}
			if seen[i] {
				t.Fatalf("seed %d: two bushes on tile (%d,%d)", seed, b.X, b.Y)
			}
			seen[i] = true
			next := false
			for _, d := range dirs {
				nx, ny := b.X+d[0], b.Y+d[1]
				if nx < 0 || ny < 0 || nx >= MapSize || ny >= MapSize {
					continue
				}
				if tiles[ny*MapSize+nx] == Tree {
					next = true
				}
			}
			if !next {
				t.Fatalf("seed %d: bush at (%d,%d) is not next to a forest (GOAL)", seed, b.X, b.Y)
			}
		}
	}
}

func TestTerrainReachable(t *testing.T) {
	for seed := int64(1); seed <= terrainSeedCount; seed++ {
		w := NewWorld(seed)
		tiles := w.Tiles()
		first := -1
		for i, tl := range tiles {
			if tl == Grass {
				first = i
				break
			}
		}
		if first < 0 {
			t.Fatalf("seed %d: no grass at all", seed)
		}
		reach := map[int]bool{first: true}
		queue := []int{first}
		for len(queue) > 0 {
			p := queue[0]
			queue = queue[1:]
			x, y := p%MapSize, p/MapSize
			for _, d := range dirs {
				nx, ny := x+d[0], y+d[1]
				if nx < 0 || ny < 0 || nx >= MapSize || ny >= MapSize {
					continue
				}
				j := ny*MapSize + nx
				if tiles[j] == Grass && !reach[j] {
					reach[j] = true
					queue = append(queue, j)
				}
			}
		}
		for i, tl := range tiles {
			if tl == Grass && !reach[i] {
				t.Fatalf("seed %d: grass (%d,%d) unreachable from every other grass tile", seed, i%MapSize, i/MapSize)
			}
		}
		if len(w.Field()) != FieldSize*FieldSize {
			t.Fatalf("seed %d: %d field tiles (GOAL: %d)", seed, len(w.Field()), FieldSize*FieldSize)
		}
		for _, f := range w.Field() {
			i := f.Y*MapSize + f.X
			if tiles[i] != Grass || !reach[i] {
				t.Fatalf("seed %d: field tile (%d,%d) is not grass/reachable", seed, f.X, f.Y)
			}
		}
		// Villager starts: near the middle (the field itself sits within 2
		// tiles of it), on grass, distinct.
		c, seenStart := MapSize/2, map[int]bool{}
		for _, v := range w.Villagers() {
			i := v.Y*MapSize + v.X
			if tiles[i] != Grass {
				t.Fatalf("seed %d: villager %s starts on a non-grass tile", seed, v.Name)
			}
			cheb := abs(v.X - c)
			if d := abs(v.Y - c); d > cheb {
				cheb = d
			}
			if cheb > 8 {
				t.Fatalf("seed %d: villager %s starts at (%d,%d), not near the middle", seed, v.Name, v.X, v.Y)
			}
			if seenStart[i] {
				t.Fatalf("seed %d: two villagers start on tile (%d,%d)", seed, v.X, v.Y)
			}
			seenStart[i] = true
		}
	}
}
