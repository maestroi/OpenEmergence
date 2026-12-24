package sim

import "fmt"

// M3a (GOAL "What comes first for the stub", line 1 — Stay alive): the
// survival order in the routine layer, the layer that acts without a model.
// A hungry villager (above the routine line 70, below the need line 90 a
// decision owns) gets food from whichever source it can reach soonest: what
// it carries (the routine meal above), the storehouse, a bush, a ripe field,
// fish. It puts work down for the errand and leaves early enough to arrive —
// the errand fires at the routine line, twenty ticks under the health line.
// A starving villager (above the health line) wakes at night and goes to eat
// (engine.go's night-wake rule) — the same errand.

// survivalReach is the Manhattan reach the errand searches for a source:
// past it the walk outruns the twenty ticks of slack the routine line leaves
// under the health line, and the need-ask and the brain own the villager.
const survivalReach = 32

// foodSource is a food source a hungry villager can walk to, and its
// distance in ticks (one tile a tick).
type foodSource struct {
	kind string // "storehouse", "bush", "field", "fish" — GOAL's order
	x, y int
	dist int
}

// soonestFood returns the food source villager i can reach soonest, ties
// going by GOAL's order (storehouse, bush, ripe field, fish — a carrier
// never reaches here: the routine meal owns it). false when no source
// stands within survivalReach. The bush candidate goes through
// nearestGatherTileFor, which keeps tiles other walkers already claimed:
// unclaimed convergence strips one bush and leaves the late walkers to
// wander (measured on seed 1 @4320: 16 vs 13 survivors).
func (w *World) soonestFood(i int) (foodSource, bool) {
	v := &w.villagers[i]
	best, found := foodSource{}, false
	cand := func(kind string, x, y int, ok bool) {
		if !ok || x < 0 {
			return
		}
		d := abs(x-v.X) + abs(y-v.Y)
		if d > survivalReach {
			return
		}
		if !found || d < best.dist { // a tie keeps GOAL's order: the first found
			best = foodSource{kind: kind, x: x, y: y, dist: d}
			found = true
		}
	}
	if w.edibleStock() > 0 {
		x, y, ok := w.nearestTileMatching(v.X, v.Y, survivalReach, func(x, y int) bool {
			return w.nextToStorehouse(y*MapSize + x)
		})
		cand("storehouse", x, y, ok)
	}
	if x, y := w.nearestGatherTileFor(i); x >= 0 {
		cand("bush", x, y, true)
	}
	if x, y, ok := w.nearestFieldTileMatching(v.X, v.Y, func(f FieldTile) bool { return f.Ripe() }); ok {
		cand("field", x, y, true)
	}
	// Fish: the GOAL order's last source, reached by the same walk as the
	// rest — the six ticks a fish while hunger climbs is a real cost, and
	// the measurement keeps the walk in (seed 1 @4320: 16 survivors with
	// the fish candidate in, 12 with it restricted to the shore tile; the
	// goal-4 shore-commute catastrophe — wiki [[State of M1]] — was a
	// 16-tile walk with no closer source, which survivalReach bounds).
	if x, y, ok := w.nearestTileMatching(v.X, v.Y, survivalReach, func(x, y int) bool {
		return w.nextToWater(y*MapSize + x)
	}); ok {
		cand("fish", x, y, true)
	}
	return best, found
}

// survivalErrand sends a hungry villager to the soonest-reachable food: the
// work goes down for it (GOAL "It puts work down for this"), and standing at
// the source takes from it — gather, harvest, fish; the storehouse's meal and
// a carrier's eat are the routine cases above. It returns the routine
// events (nil when there is nothing to do).
func (w *World) survivalErrand(i int) []Event {
	v := &w.villagers[i]
	if v.carryTotal() > 0 {
		return nil // the routine meal owns a carrier
	}
	src, ok := w.soonestFood(i)
	if !ok {
		return nil
	}
	v.workKind, v.workTile = "", -1 // work goes down for the errand
	walk := func(reason string) []Event {
		return w.routineAction(i, Decision{Action: "move_to", Target: fmt.Sprintf("%d,%d", src.x, src.y), Reason: reason})
	}
	switch src.kind {
	case "storehouse":
		if w.nextToStorehouse(v.Y*MapSize + v.X) {
			return nil // the routine storehouse meal owns it
		}
		return walk(fmt.Sprintf("hungry, walking to the storehouse, %d food there", w.edibleStock()))
	case "bush":
		if w.gatherable(v.X, v.Y) {
			return w.routineAction(i, Decision{Action: "gather", Reason: "hungry, picking berries"})
		}
		return walk("hungry, walking to the berry bush")
	case "field":
		if fi := w.fieldAt(v.X, v.Y); fi >= 0 && w.field[fi].Ripe() {
			return w.routineAction(i, Decision{Action: "harvest", Reason: "hungry, harvesting the ripe field"})
		}
		return walk("hungry, walking to the ripe field")
	case "fish":
		if w.nextToWater(v.Y*MapSize + v.X) {
			return w.routineAction(i, Decision{Action: "fish", Reason: "hungry, fishing for food"})
		}
		return walk("hungry, walking to the water to fish")
	}
	return nil
}
