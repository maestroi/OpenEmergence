package sim

// M3-pre (wiki [[State of M3]]'s combination as one set): the three levers
// land together — (1) errand coverage widened past the 70<hunger≤90 plan-less
// band, (2) walkers re-deciding under the survival order (the pin that froze
// hunger-100 walkers), (3) the GOAL-L37 rebalanced default set in the rules
// registry (hunger, meals, regrowth, yield, work times, carrying, costs,
// starting stock as one consistent believable set: ≥2 meals a day, gathered
// food, nothing from nowhere). Pinned through the scripted idle brain, never
// the llm stub (sim cannot import it) — the g6m3a_test.go precedent.

import (
	"fmt"
	"testing"
)

func TestG6M3PreErrandBeyondBand(t *testing.T) {
	w := m3aWorld(t)
	for bi := range w.bushes {
		w.bushes[bi].Berries = 0
	}
	w.village.Food = 20
	si := m3aStorehouse(w)
	if si < 0 {
		t.Fatal("the test world has no finished storehouse")
	}
	sb := &w.buildings[si]
	gx, gy := m3aTile(w, sb, 4, 6)
	if gx < 0 {
		t.Fatal("no suitable tile for the beyond-band scenario")
	}
	v := stand(w, gy*MapSize+gx)
	v.Hunger = 95 // past the health line: outside the 70<h≤90 band
	v.Carry, v.CarryFish, v.CarryWood, v.CarryStone = 0, 0, 0, 0
	// and it holds a day plan: outside the plan-less band too. GOAL L29's
	// stay-alive order owns every hungry idle villager, not one band of them.
	v.plan = &Plan{Goal: "stock the storehouse", Steps: []PlanStep{{Action: "gather", Why: "test"}}}
	v.planIdx = 0
	if w.nextToStorehouse(v.Y*MapSize + v.X) {
		t.Fatal("the villager must not stand beside the storehouse (the walk is the point)")
	}
	w.Tick() // hunger ticks to 96 at the top of the tick
	if len(v.path) == 0 {
		t.Fatal("a hungry idle villager past the 70<hunger≤90 plan-less band must still send the errand (M3-pre errand coverage)")
	}
	end := v.path[len(v.path)-1]
	if !w.nextToStorehouse(end[1]*MapSize + end[0]) {
		t.Fatalf("the errand must head for the stocked storehouse, end %d,%d", end[0], end[1])
	}
}

func TestG6M3PreWalkersReDecide(t *testing.T) {
	w := m3aWorld(t)
	for bi := range w.bushes {
		w.bushes[bi].Berries = 0
	}
	w.village.Food = 20
	si := m3aStorehouse(w)
	if si < 0 {
		t.Fatal("the test world has no finished storehouse")
	}
	sb := &w.buildings[si]
	gx, gy := m3aTile(w, sb, 4, 6)
	if gx < 0 {
		t.Fatal("no suitable tile for the walker scenario")
	}
	v := stand(w, gy*MapSize+gx)
	v.Hunger = 95 // starving mid-walk, past the health line
	v.Carry, v.CarryFish, v.CarryWood, v.CarryStone = 0, 0, 0, 0
	// A far passable target, so the walk outlives one tick: the pin the wiki
	// records (hunger-100 walkers never re-decide; Bea t341 beside a bush).
	tx, ty := -1, -1
	for y := 1; y < MapSize-1 && tx < 0; y++ {
		for x := 1; x < MapSize-1 && tx < 0; x++ {
			if !w.passable(x, y) {
				continue
			}
			if abs(x-gx)+abs(y-gy) < 12 || m3aFootprintDist(x, y, sb) < 8 {
				continue
			}
			tx, ty = x, y
		}
	}
	if tx < 0 {
		t.Fatal("no far passable tile for the walker scenario")
	}
	w.routineAction(0, Decision{Action: "move_to", Target: fmt.Sprintf("%d,%d", tx, ty), Reason: "delivering materials to the site"})
	if len(v.path) == 0 {
		t.Fatal("the scenario must start with the villager mid-walk")
	}
	w.Tick()
	if len(v.path) == 0 {
		t.Fatal("a starving walker must keep walking to food (the re-decide errand)")
	}
	end := v.path[len(v.path)-1]
	if !w.nextToStorehouse(end[1]*MapSize + end[0]) {
		t.Fatalf("a starving walker must re-decide to the stocked storehouse, not finish the old walk: end %d,%d", end[0], end[1])
	}
}

func TestG6M3PreRebalancedDefaults(t *testing.T) {
	rs := NewRuleset()
	hungerPerTick, okH := rs.Get("hunger_per_tick")
	regrow, okR := rs.Get("berry_regrow_ticks")
	harvest, okY := rs.Get("harvest_food")
	starting, okS := rs.Get("starting_stock")
	relief, okM := rs.Get("eat_relief")
	if !okH || !okR || !okY || !okS || !okM {
		t.Fatal("the GOAL-L37 rebalanced set must live in the rules registry: hunger_per_tick, berry_regrow_ticks, harvest_food, starting_stock, eat_relief")
	}
	// Believable (GOAL L37): a villager eats at least 2 meals a day.
	mealsPerDay := float64(DayTicks) * float64(hungerPerTick) / float64(relief)
	if mealsPerDay < 2 {
		t.Errorf("a villager must eat at least 2 meals a day: %.2f meals/day at hunger %d/tick, relief %d", mealsPerDay, hungerPerTick, relief)
	}
	// One consistent set: the gathered supply covers the demand — the ledger
	// the wiki records at break-even (~80-90 supply vs ~96 demand) is gone.
	l := NewSupplyLedger(20, 1)
	if float64(l.BushSupply+l.FieldSupply) <= l.Demand {
		t.Errorf("the village must feed itself from gathered food with a margin: supply %d+%d vs demand %.1f", l.BushSupply, l.FieldSupply, l.Demand)
	}
	if l.BushSupply != len(w0(t).Bushes())*DayTicks/regrow {
		t.Errorf("the ledger must track the berry regrow rule: %d vs %d", l.BushSupply, regrow)
	}
	// Nothing from nowhere: yields are gathered, houses cost wood and stone,
	// the starting stock stands in the storehouse at world start.
	if harvest < 1 || regrow < 1 {
		t.Errorf("yields and regrowth must be positive gathered numbers: harvest %d, regrow %d", harvest, regrow)
	}
	wood, stone, _, ok := BuildingSpec("house")
	if !ok || wood < 1 || stone < 1 {
		t.Errorf("houses must cost wood and stone: %d/%d", wood, stone)
	}
	w := w0(t)
	if starting < 1 || starting > StorehouseCap {
		t.Errorf("the starting stock must stand in the storehouse: %d", starting)
	}
	if w.village.Food != starting {
		t.Errorf("the world must start with the starting stock: food %d, want %d", w.village.Food, starting)
	}
	// The engine reads the set: hunger climbs hunger_per_tick a tick.
	h0 := w.villagers[0].Hunger
	w.Tick()
	if d := w.villagers[0].Hunger - h0; d != hungerPerTick {
		t.Errorf("hunger must climb hunger_per_tick a tick: +%d, want %d", d, hungerPerTick)
	}
}

// w0 is a fresh stock world for the defaults test.
func w0(t *testing.T) *World {
	t.Helper()
	return NewWorld(1)
}
