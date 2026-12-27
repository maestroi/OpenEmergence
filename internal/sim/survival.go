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
	// M3-pre: a gather/fish source pays into the hands — with the hands full
	// of materials it feeds nobody, so the storehouse (a meal goes to hunger,
	// not to the hands) stands as the source even for a loaded carrier.
	handsFull := v.carryTotal() >= w.Rule("carry_cap")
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
			return w.nextToStorehouse(y*w.size + x)
		})
		cand("storehouse", x, y, ok)
	}
	if x, y := w.nearestGatherTileFor(i); x >= 0 && !handsFull {
		cand("bush", x, y, true)
	}
	if x, y, ok := w.nearestFieldTileMatching(v.X, v.Y, func(f FieldTile) bool { return f.Ripe() }); ok && !handsFull {
		cand("field", x, y, true)
	}
	// Fish: the GOAL order's last source, reached by the same walk as the
	// rest — the six ticks a fish while hunger climbs is a real cost, and
	// the measurement keeps the walk in (seed 1 @4320: 16 survivors with
	// the fish candidate in, 12 with it restricted to the shore tile; the
	// goal-4 shore-commute catastrophe — wiki [[State of M1]] — was a
	// 16-tile walk with no closer source, which survivalReach bounds).
	if x, y, ok := w.nearestTileMatching(v.X, v.Y, survivalReach, func(x, y int) bool {
		return w.nextToWater(y*w.size + x)
	}); ok && !handsFull {
		cand("fish", x, y, true)
	}
	return best, found
}

// errandIdle reports whether the routine errand owns villager i: hungry past
// the routine line, awake, carrying no FOOD, not walking. M3-pre widened the
// band (wiki [[State of M3]]: the errand fired only for the plan-less 70<h≤90
// window, so a starving villager holding a day plan — or past the health line
// — stood still while the store held food; 94 of 2361 meals came from the
// storehouse): GOAL L29's stay-alive order owns every hungry idle villager,
// not one band of them. A material carrier (wood/stone in hand) is a hungry
// villager too — Nils starved at t1098 mid-delivery with 42 food in store;
// only a FOOD carrier belongs to the routine meal above.
func (w *World) errandIdle(i int) bool {
	v := &w.villagers[i]
	return v.Hunger > HungerRoutineAt && !v.Sleeping && v.Carry == 0 && v.CarryFish == 0 && len(v.path) == 0
}

// walkerStarving reports whether a mid-walk villager i must re-decide: hunger
// past the health line (the line GOAL's night wake uses for the starving).
// The pin it removes (wiki [[State of M3]]): hunger-100 walkers never
// re-decided and died mid-walk beside food — Bea at t341 beside a 7-berry
// bush, walkers frozen on "delivering materials" until they starved.
func (w *World) walkerStarving(i int) bool {
	v := &w.villagers[i]
	return v.Hunger > HealthHungerAt && len(v.path) > 0 && v.Carry == 0 && v.CarryFish == 0 && !v.Sleeping
}

// foodErrandWork reports whether villager i is mid the survival order's own
// work at a food source — fishing at the shore while hunger is past the
// routine line. The ask must not steal the ticks the errand needs to finish:
// M3-pre measured the thrash (Ana starved beside the water on day 1, a
// "seeking food" ask every six ticks resetting the six-tick fish cycle while
// 27 food stood in the store — GOAL L29's stay-alive order owns the villager
// until the errand completes).
func (w *World) foodErrandWork(i int) bool {
	v := &w.villagers[i]
	return v.workKind == "fish" && v.Hunger > HungerRoutineAt && w.nextToWater(v.Y*w.size+v.X)
}

// survivalErrand sends a hungry villager to the soonest-reachable food: the
// work goes down for it (GOAL "It puts work down for this"), and standing at
// the source takes from it — gather, harvest, fish; the storehouse's meal and
// a carrier's eat are the routine cases above. It returns the routine
// events (nil when there is nothing to do).
func (w *World) survivalErrand(i int) []Event {
	v := &w.villagers[i]
	if v.Carry > 0 || v.CarryFish > 0 {
		return nil // the routine meal owns a food carrier; a material carrier keeps it in hand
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
		if w.nextToStorehouse(v.Y*w.size + v.X) {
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
		if w.nextToWater(v.Y*w.size + v.X) {
			return w.routineAction(i, Decision{Action: "fish", Reason: "hungry, fishing for food"})
		}
		return walk("hungry, walking to the water to fish")
	}
	return nil
}

// nearestFoodTiles is the tile distance from (x, y) to the nearest food the
// village holds — a bush holding berries, a ripe field tile, or the
// storehouse while the store has food (M9's death report, GOAL L9: "how far
// it was from food"). With no food anywhere it falls back to the nearest
// bush — the tile food grows at; with no bushes at all, 0.
// nearestFoodSource is the nearest food the villager knows of — a bush with
// berries, a ripe field crop or a storehouse holding food — with its tile and
// the Manhattan distance to reach it (the same source set as
// nearestFoodTiles); the distance is -1 when nothing is known. GOAL.md "What
// comes first for an AI" tells the model the nearest food it knows of with
// the distance.
func (w *World) nearestFoodSource(x, y int) (string, int, int, int) {
	best, bwhat, bx, by := -1, "", 0, 0
	consider := func(what string, cx, cy int) {
		d := abs(x-cx) + abs(y-cy)
		if best < 0 || d < best {
			best, bwhat, bx, by = d, what, cx, cy
		}
	}
	for _, b := range w.bushes {
		if b.Berries > 0 {
			consider("berry bush", b.X, b.Y)
		}
	}
	for _, f := range w.field {
		if f.Ripe() {
			consider("ripe field crop", f.X, f.Y)
		}
	}
	if w.village.Food+w.village.Fish > 0 {
		for _, b := range w.buildings {
			if b.Kind == "storehouse" && usable(b) {
				consider("storehouse", b.X, b.Y)
			}
		}
	}
	if best < 0 {
		return "", 0, 0, -1
	}
	return bwhat, bx, by, best
}

func (w *World) nearestFoodTiles(x, y int) int {
	best, fallback := -1, -1
	consider := func(bx, by int, food bool) {
		d := abs(x-bx) + abs(y-by)
		if fallback < 0 || d < fallback {
			fallback = d
		}
		if food && (best < 0 || d < best) {
			best = d
		}
	}
	for _, b := range w.bushes {
		consider(b.X, b.Y, b.Berries > 0)
	}
	for _, f := range w.field {
		if f.Ripe() {
			consider(f.X, f.Y, true)
		}
	}
	if w.village.Food+w.village.Fish > 0 {
		for _, b := range w.buildings {
			if b.Kind == "storehouse" && usable(b) {
				consider(b.X, b.Y, true)
			}
		}
	}
	if best >= 0 {
		return best
	}
	if fallback >= 0 {
		return fallback
	}
	return 0
}
