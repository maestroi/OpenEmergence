package sim

// Goal-4 village state (GOAL.md "How a person uses it" / "Storehouse" /
// "Buildings"): the stock world starts with one finished storehouse beside
// the farm field holding 20 food + 10 wood and no houses; villagers start
// with no job and sleep outside. The village rides the save document and the
// state hash (GOAL "Conventions"), so replay stays exact.

// The stock world's storehouse stock (GOAL.md "How a person uses it").
const (
	StorehouseFood = 20 // the stock storehouse starts holding 20 food
	StorehouseWood = 10 // and 10 wood
)

// Village is the village's shared storehouse stock (GOAL "Storehouse"): the
// items the village holds together. The village's capacity is the sum of its
// storehouses (M1b pins the deposit rules); the stock is what remains. The
// save document carries it as-is (a pre-storehouse document reads zero).
type Village struct {
	Food  int `json:"food"`
	Wood  int `json:"wood"`
	Stone int `json:"stone"`
	Fish  int `json:"fish"`
}

// Building is one village building (GOAL "Buildings"): its kind (house,
// storehouse, fishing_hut, farm_plot), the anchor tile of its 2×2 footprint
// (a farm plot 4×2), and whether it is finished. Construction sites and the
// materials/build work arrive with M1c.
type Building struct {
	Kind string
	X, Y int
	Done bool
}

// VillageStock reports the storehouse stock (GOAL "Storehouse").
func (w *World) VillageStock() Village { return w.village }

// Buildings lists the village's buildings in creation order.
func (w *World) Buildings() []Building { return append([]Building(nil), w.buildings...) }

// placeStorehouse carves the stock world's one storehouse beside the field
// (GOAL.md "How a person uses it"): a 2×2 grass block touching the field,
// its footprint clear of water, trees, bushes and the field itself. The
// block closest to the field in row-major order wins; if the field's margin
// holds none, the first clear block on the whole map does (row-major). The
// building is a finished storehouse holding StorehouseFood food and
// StorehouseWood wood.
func (w *World) placeStorehouse() {
	x0, y0 := FieldX0, FieldY0
	x1, y1 := FieldX0+w.fieldSize-1, FieldY0+w.fieldSize-1
	// footprint reports whether the 2×2 block at (x,y) is buildable grass:
	// every tile grass, off the field and off the bushes.
	footprint := func(x, y int) bool {
		for dy := 0; dy < 2; dy++ {
			for dx := 0; dx < 2; dx++ {
				tx, ty := x+dx, y+dy
				if tx < 0 || ty < 0 || tx >= MapSize || ty >= MapSize {
					return false
				}
				i := ty*MapSize + tx
				if w.tiles[i] != Grass || w.isField(i) || w.isBush(i) {
					return false
				}
			}
		}
		return true
	}
	// clear reports whether the block also stays clear of water, trees and
	// bushes around it (GOAL "Buildings": buildings touch none of them — the
	// field is the one thing a building may touch).
	clear := func(x, y int) bool {
		for dy := -1; dy <= 2; dy++ {
			for dx := -1; dx <= 2; dx++ {
				tx, ty := x+dx, y+dy
				if tx < 0 || ty < 0 || tx >= MapSize || ty >= MapSize {
					return false
				}
				i := ty*MapSize + tx
				if w.tiles[i] != Grass || w.isBush(i) {
					return false
				}
			}
		}
		return true
	}
	// beside reports whether a footprint tile is orthogonally adjacent to a
	// field tile.
	beside := func(x, y int) bool {
		for dy := 0; dy < 2; dy++ {
			for dx := 0; dx < 2; dx++ {
				tx, ty := x+dx, y+dy
				for _, n := range [4][2]int{{tx - 1, ty}, {tx + 1, ty}, {tx, ty - 1}, {tx, ty + 1}} {
					if n[0] >= x0 && n[0] <= x1 && n[1] >= y0 && n[1] <= y1 {
						return true
					}
				}
			}
		}
		return false
	}
	// Pass 1: a clear block beside the field, row-major around its margin.
	for y := y0 - 2; y <= y1+1; y++ {
		for x := x0 - 2; x <= x1+1; x++ {
			if footprint(x, y) && clear(x, y) && beside(x, y) {
				w.addStorehouse(x, y)
				return
			}
		}
	}
	// Pass 2: the field's margin, clear block (no adjacency requirement).
	for y := y0 - 2; y <= y1+1; y++ {
		for x := x0 - 2; x <= x1+1; x++ {
			if footprint(x, y) && clear(x, y) {
				w.addStorehouse(x, y)
				return
			}
		}
	}
	// Pass 3: the whole map, row-major (a defensive fallback).
	for y := 0; y < MapSize-1; y++ {
		for x := 0; x < MapSize-1; x++ {
			if footprint(x, y) {
				w.addStorehouse(x, y)
				return
			}
		}
	}
	// No clear block anywhere: record the storehouse at the field's corner
	// anyway — buildings carry no tile, so the world stays valid.
	w.addStorehouse(x1, y1)
}

// addStorehouse records one finished storehouse and seeds the village stock
// with the GOAL numbers (20 food + 10 wood).
func (w *World) addStorehouse(x, y int) {
	w.buildings = append(w.buildings, Building{Kind: "storehouse", X: x, Y: y, Done: true})
	w.village.Food += StorehouseFood
	w.village.Wood += StorehouseWood
}
