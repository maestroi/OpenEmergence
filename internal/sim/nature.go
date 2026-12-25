package sim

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
