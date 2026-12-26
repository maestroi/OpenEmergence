package sim

// goal-9 M4 (GOAL "Who helps"): people carry water. Every tick of a fire
// callHelpers() sets `fights` on the adults who answer; fightStep(i), called
// first in shiftStep, then gives each helper its tick: without a bucket it
// draws at the nearest shore, with one it pours on the nearest burning
// building from a square beside it. A helper stays one until the fire ends or
// its hunger, energy or health passes the limits; no reachable water or no
// way to the fire and it is no helper and lives on normally. Children never
// help and no question goes to the model.

// fitHelper reports whether villager i may still fight: a living adult with
// hunger under 85, energy of 10 or more and health of 30 or more.
func (w *World) fitHelper(i int) bool {
	v := &w.villagers[i]
	return !v.Dead && !v.IsChild && v.Hunger < 85 && v.Energy >= 10 && v.Health >= 30
}

// fireDistance is the Manhattan distance from villager i to the nearest
// square of building j.
func (w *World) fireDistance(i, j int) int {
	v, b := &w.villagers[i], &w.buildings[j]
	fw, fh, _ := BuildingSpan(b.Kind)
	best := -1
	for y := b.Y; y < b.Y+fh; y++ {
		for x := b.X; x < b.X+fw; x++ {
			if d := abs(v.X-x) + abs(v.Y-y); best < 0 || d < best {
				best = d
			}
		}
	}
	return best
}

// nearestBurning is the closest building that burns, -1 when none does.
func (w *World) nearestBurning(i int) int {
	best, bestD := -1, -1
	for j := range w.buildings {
		if w.buildings[j].Burn == 0 {
			continue
		}
		if d := w.fireDistance(i, j); bestD < 0 || d < bestD {
			best, bestD = j, d
		}
	}
	return best
}

// callHelpers runs each tick of a fire: it sets `fights` on every living
// adult within `fire_near` squares (Manhattan) of a burning building who is
// fit, awake or asleep — it wakes them and clears their path and work. A
// helper stays one until the fire ends or it passes the limits (fire.go's
// endFire resets the rest); one that passes them is no helper any more.
func (w *World) callHelpers() {
	if w.fire == nil {
		return
	}
	for i := range w.villagers {
		v := &w.villagers[i]
		if w.isTrapped(i) { // goal-9 M8a: the one trapped inside does not help
			continue
		}
		if v.fights {
			if !w.fitHelper(i) {
				v.fights, v.bucket = false, false
			}
			continue
		}
		if !w.fitHelper(i) || w.fire == nil {
			continue
		}
		near := false
		for j := range w.buildings {
			if w.buildings[j].Burn > 0 && w.fireDistance(i, j) <= w.Rule("fire_near") {
				near = true
				break
			}
		}
		if !near {
			continue
		}
		v.fights = true
		v.Sleeping = false // awake or asleep: it is woken to fight
		v.path, v.shift.Goal, v.workKind = nil, "", ""
	}
}

// besideBurning reports whether (x, y) is a square beside building j: not
// inside its footprint, and not on the door row the fire has closed.
func (w *World) besideBurning(x, y, j int) bool {
	b := &w.buildings[j]
	fw, fh, _ := BuildingSpan(b.Kind)
	if x >= b.X && x < b.X+fw && y >= b.Y && y < b.Y+fh {
		return false
	}
	if w.layoutOn() && y == b.Y+fh && x >= b.X && x < b.X+fw {
		return false
	}
	for _, d := range dirs {
		if nx, ny := x+d[0], y+d[1]; nx >= b.X && nx < b.X+fw && ny >= b.Y && ny < b.Y+fh {
			return true
		}
	}
	return false
}

// fightStep is one tick of helper i's fight, called first in shiftStep; it
// reports true when it used the tick. It keeps its path until the path is
// walked, so the pathfinding never repeats each tick. Goods in its hands stay
// there: the fight touches nothing it carries.
func (w *World) fightStep(i int) bool {
	v := &w.villagers[i]
	if w.fire == nil || !v.fights {
		return false
	}
	if !w.fitHelper(i) {
		v.fights, v.bucket = false, false
		return false
	}
	if len(v.path) > 0 {
		w.walk(i)
		v.Action = "carry_water"
		return true
	}
	if !v.bucket {
		if w.nextToWater(v.Y*w.size+v.X) || w.nextToWell(v.Y*w.size+v.X) {
			v.bucket, v.Action = true, "carry_water" // drawn at the shore or the well, one tick
			return true
		}
		x, y, ok := w.find(i, func(t int) bool { return w.nextToWater(t) || w.nextToWell(t) })
		if !ok || !w.walkTo(i, x, y, "") {
			v.fights, v.bucket = false, false // no reachable water: it lives on
			return false
		}
		v.Action = "carry_water"
		return true
	}
	bi := w.nearestBurning(i)
	if bi < 0 {
		v.fights, v.bucket = false, false
		return false
	}
	if w.besideBurning(v.X, v.Y, bi) {
		b := &w.buildings[bi]
		b.Wet--
		v.bucket, v.poured = false, v.poured+1
		w.fire.Fought++
		if b.Wet <= 0 {
			b.Burn = 0        // out by water, and whole (a saved building stays Done)
			w.wakeTrapped(bi) // goal-9 M8a: the building is saved, the trapped one wakes
		}
		v.Action = "carry_water"
		return true
	}
	x, y, ok := w.find(i, func(t int) bool { return w.besideBurning(t%w.size, t/w.size, bi) })
	if !ok || !w.walkTo(i, x, y, "") {
		v.fights = false // no way to the fire: it lives on
		return false
	}
	v.Action = "carry_water"
	return true
}
