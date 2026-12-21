package llm

// M1 economy rework (GOAL "Buildings"): the village raises its houses. The
// engine's build rule has no hunger condition — once a site's materials are
// all there, build adds 1 work a tick and the house is done. The stub's build
// cases were gated on Hunger < 70, so in the food-bound stock village (the
// seed-1 4320 run ends with the storehouse at 0-3 food) the hungry cases ate
// every ask and the house site never rose: measured on the committed tree the
// site opened on day 26, its materials landed by day 28 and exactly ONE work
// tick banked in the remaining two days (save: house work 1, done false).
//
// The rule these tests pin: a ready site is raised by whoever stands beside
// it while self-preservation allows — a hungry villager under the health line
// (HealthHungerAt 90, above which health falls and the hunger errand owns the
// ask) banks build ticks; at or past it the villager still walks to food.
// Reference: GOAL "Buildings" (build adds 1 work a tick; a house sleeps 4) —
// no hunger condition — and the run-level leg of the item's check.

import (
	"testing"

	"openemergence/internal/sim"
)

// readySiteView is a villager standing beside an open site whose materials are
// all delivered (SiteReady), hungry in the 70-89 band: no food in hand, no
// bush beside it, the nearest bush reachable (the old rules walked it to food
// and left the site unbuilt).
func readySiteView(hunger int) sim.VillagerView {
	return sim.VillagerView{
		Name: "Builder", Hunger: hunger, Energy: 80, Health: 100,
		OpenSites: 1, SiteAdjacent: true, SiteReady: true,
		NearestBushX: 40, NearestBushY: 40,
		Night: false, Villagers: 20, VillageFood: 0,
	}
}

// TestStubRaisesReadySiteWhileHungry: a hungry villager under the health line
// beside a ready site raises it (decide); at or past the health line the same
// villager keeps its hunger errand (walk to the nearest bush) — self-
// preservation above the village work, as GOAL's order always put it.
func TestStubRaisesReadySiteWhileHungry(t *testing.T) {
	s := NewStub(1)
	d, err := s.Decide(readySiteView(80))
	if err != nil {
		t.Fatalf("Decide: %v", err)
	}
	if d.Action != "build" {
		t.Errorf("a hungry (80) villager beside a ready site must build, got %q (%s)", d.Action, d.Reason)
	}
	// At the health line the hunger errand owns the ask: walk to food.
	d, err = s.Decide(readySiteView(sim.HealthHungerAt + 5))
	if err != nil {
		t.Fatalf("Decide: %v", err)
	}
	if d.Action == "build" {
		t.Errorf("a villager past the health line (%d) must not build, got %q", sim.HealthHungerAt+5, d.Reason)
	}
	if d.Action != "move_to" || d.Target != "40,40" {
		t.Errorf("a villager past the health line must seek food, got %q %q (%s)", d.Action, d.Target, d.Reason)
	}
}

// TestStubPlansBuildWhileHungry: the day plan mirrors the rule — a hungry
// villager beside a ready site plans to raise it (the plan side is what the
// stub actually answers at the wake and arrival triggers).
func TestStubPlansBuildWhileHungry(t *testing.T) {
	s := NewStub(1)
	p, err := s.Plan(readySiteView(80))
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	if len(p.Steps) == 0 || p.Steps[0].Action != "build" {
		t.Errorf("a hungry villager beside a ready site must plan to build, got %+v (goal %q)", p.Steps, p.Goal)
	}
}

// TestHouseFinishesInStockRun: the item's run leg — the stock world (seed 1,
// 20 villagers, stub) over 30 game days raises at least one house. This is
// the leg the ledger rework regressed (maxHouse 0 on the committed tree).
func TestHouseFinishesInStockRun(t *testing.T) {
	w := sim.NewWorld(1)
	w.SetBrain(NewStub(1))
	for i := 0; i < 30*sim.DayTicks; i++ {
		w.Tick()
	}
	done := 0
	for _, b := range w.Buildings() {
		if b.Kind == "house" && b.Done {
			done++
		}
	}
	if done < 1 {
		t.Errorf("no house finished in the 30-game-day stock run (buildings: %+v)", w.Buildings())
	}
}
