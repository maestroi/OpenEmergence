package sim

import "slices"

// nature.go — goal-8 "living nature": the forest that has to be looked after.
// natureOn() is the one switch everything new asks first (PLAN goal 8); with
// nature 0 the world is exactly the world from before this goal.

func (w *World) natureOn() bool { return w.Rule("nature") > 0 && w.evolveOn() }

// treeNear reports whether a standing tree — tile Tree, not a stump — is
// within 2 squares (Chebyshev) of tile i. It reads only tiles and stumpAt and
// changes nothing, so a tick can decide every due stump on the forest as it
// was before the tick, and Go's map order cannot matter.
func (w *World) treeNear(i int) bool {
	x, y := i%w.size, i/w.size
	for dy := -2; dy <= 2; dy++ {
		for dx := -2; dx <= 2; dx++ {
			nx, ny := x+dx, y+dy
			if nx < 0 || ny < 0 || nx >= w.size || ny >= w.size {
				continue
			}
			j := ny*w.size + nx
			if w.tiles[j] == Tree && !w.isStump(j) {
				return true
			}
		}
	}
	return false
}

// forestThin reports whether fewer than plant_below% of all tree squares stand
// (goal-8 M2: the square stays a tree square through the stump and the
// sapling, so they count in the whole; a standing tree is tile Tree and not a
// stump). With no tree square at all the forest is not thin — there is nothing
// to plant into either.
func (w *World) forestThin() bool {
	total, standing := 0, 0
	for i, t := range w.tiles {
		if t == Tree {
			total++
			if !w.isStump(i) {
				standing++
			}
		}
	}
	if total == 0 {
		return false
	}
	return standing*100 < w.Rule("plant_below")*total
}

// adjacentStumpToPlant returns an orthogonally adjacent stump that has no
// sapling yet (goal-8 M2: the woodcutter plants where a tree fell), -1 when
// none — a sapling is in stumpAt too, so it is neither chopable nor plantable.
func (w *World) adjacentStumpToPlant(i int) int {
	x, y := i%w.size, i/w.size
	for _, d := range dirs {
		nx, ny := x+d[0], y+d[1]
		if nx < 0 || ny < 0 || nx >= w.size || ny >= w.size {
			continue
		}
		j := ny*w.size + nx
		if w.tiles[j] == Tree && w.isStump(j) {
			if _, sap := w.saplings[j]; !sap {
				return j
			}
		}
	}
	return -1
}

// stumpsToPlant counts the stumps without a sapling.
func (w *World) stumpsToPlant() int {
	n := 0
	for i := range w.stumpAt {
		if !w.saplings[i] {
			n++
		}
	}
	return n
}

// rootsNow reports whether a square planted now holds roots instead of grain
// (goal-8 M3): with natureOn() in winter, and in autumn when a crop planted
// now would not ripen before winter in dry weather (fewer than CropRipeTicks
// ticks left, from Season() — Until is the days before winter). With years 0
// there is no winter and the Season is empty: only grain, ever.
func (w *World) rootsNow() bool {
	if !w.natureOn() {
		return false
	}
	s := w.Season()
	if s.Name == "winter" {
		return true
	}
	return s.Name == "autumn" && s.Until >= 0 && s.Until*DayTicks < CropRipeTicks
}

// hashNature adds what the rule knows to the state hash (GOAL
// "Conventions"): the saplings in the ground and the field squares that hold
// roots (goal-8 M3). It runs only with the rule on,
// so a nature-0 world keeps the hash from before this goal. treeWork already
// rides the hash for every world, planting progress with it.
func (w *World) hashNature(h *quickHash) {
	m := make(map[int]int, len(w.saplings))
	for i := range w.saplings {
		m[i] = 1
	}
	putResourceMap(h, m)
	r := make(map[int]int)
	for f := range w.field {
		if w.field[f].Roots {
			r[f] = 1
		}
	}
	putResourceMap(h, r)
	for i := range w.buildings { // goal-8 M4: the hens and the eggs lying ready
		putInt(h, int64(w.buildings[i].Hens))
		putInt(h, int64(w.buildings[i].Eggs))
	}
	putInt(h, int64(w.henSlain)) // goal-8 M7: the slaughter counter
}

// Saplings returns the tiles that are a sapling, sorted (goal-8 M7: the page
// draws them where they stand).
func (w *World) Saplings() []int {
	out := make([]int, 0, len(w.saplings))
	for i := range w.saplings {
		out = append(out, i)
	}
	slices.Sort(out)
	return out
}

// rootsPlanted is called after a square takes its crop (goal-8 M7): the feed
// tells of the first winter roots — "first" is read from the world (no other
// square holds roots), so it is not told again after loading.
func (w *World) rootsPlanted(fi int) {
	if !w.field[fi].Roots {
		return
	}
	n := 0
	for f := range w.field {
		if w.field[f].Roots {
			n++
		}
	}
	if n == 1 {
		w.say("The first winter roots go into the field.")
	}
}
