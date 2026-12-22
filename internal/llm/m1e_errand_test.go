package llm

// M1e (GOAL outcome 1, the item's named rework): the material errands
// decouple their stock target from the open site — a zero-material farm_plot
// site must not starve the house chain's stone errand — and the proactive
// chop/quarry stockpiles ahead of site needs (the site-gating is the stub's
// choice, not GOAL's). Reference: GOAL "Buildings" (house 10 wood / 4 stone,
// farm plot 4 wood / 0 stone) and the item's check (G4M1's run legs). These
// pin the decoupling through the stub's public Plan/Decide; the run-level
// economy is the yardstick's.

import (
	"testing"

	"openemergence/internal/sim"
)

// errandView is a fed, jobless, empty-handed villager in the stock world:
// hands to spare (20), the food buffer met, a rock and a tree reachable, a
// bush within the errand's ten-tile gate. buildKind is the engine's next
// phase; openSites/siteNeed* shape the open site. The stone stock sits under
// the house's 4 (the errand's target) and the wood under the plot's 4 (no
// proposal fires), so the only material work the view can match is the
// stock errand itself.
func errandView(buildKind string, openSites, needWood, needStone int, adjRock bool) sim.VillagerView {
	return sim.VillagerView{
		Name: "Mira", Hunger: 50, Energy: 80, Health: 100,
		X: 31, Y: 30, Day: 5, Villagers: 20, SleepingOutside: 20,
		Job:           "",
		Carry:         0,
		OpenSites:     openSites,
		SiteNeedWood:  needWood,
		SiteNeedStone: needStone,
		SiteKind:      "farm_plot",
		SiteX:         60, SiteY: 60, // far: the build-haul walk is not the errand
		NearestStorehouseX: 30, NearestStorehouseY: 30,
		NearestBushX: 30, NearestBushY: 30,
		NearestFieldX: -1, NearestFieldY: -1,
		NearestTreeX: 45, NearestTreeY: 45,
		NearestRockX: 44, NearestRockY: 44,
		NearestWaterX: -1, NearestWaterY: -1,
		AdjacentVillager: -1,
		AdjacentRock:     adjRock,
		VillageFood:      20, VillageFish: 0,
		VillageWood: 3, VillageStone: 0,
		BuildKind: buildKind, BuildX: 32, BuildY: 32,
	}
}

func planHas(t *testing.T, p sim.Plan, action string) bool {
	t.Helper()
	for _, st := range p.Steps {
		if st.Action == action {
			return true
		}
	}
	return false
}

// TestErrandStocksStoneForHouseBehindPlot: with the engine's next phase a
// farm_plot (zero stone need) and the village's stone under the house's 4,
// the stone errand still runs — the target keys to the house chain, not the
// zero-material BuildKind (the fourth measured variant starved the house's
// stone errand exactly here).
func TestErrandStocksStoneForHouseBehindPlot(t *testing.T) {
	s := NewStub(1)
	p, err := s.Plan(errandView("farm_plot", 0, 0, 0, false))
	if err != nil {
		t.Fatal(err)
	}
	if !planHas(t, p, "quarry") {
		t.Errorf("the stone errand starved behind the zero-material plot: %+v", p.Steps)
	}
}

// TestDecideQuarriesForHouseBehindPlot: the same decoupling on the decision
// path — an adjacent rock beside a zero-material plot's BuildKind quarries
// toward the house's 4 stone.
func TestDecideQuarriesForHouseBehindPlot(t *testing.T) {
	s := NewStub(1)
	d, err := s.Decide(errandView("farm_plot", 0, 0, 0, true))
	if err != nil {
		t.Fatal(err)
	}
	if d.Action != "quarry" {
		t.Errorf("decide: got action %q (%s), want quarry", d.Action, d.Reason)
	}
}

// TestErrandStocksAheadWhilePlotSiteBuilding: the proactive errand runs ahead
// of site needs — a farm_plot site whose materials are all delivered (needs
// zero, the build phase) no longer blocks the house chain's stone stockpile.
func TestErrandStocksAheadWhilePlotSiteBuilding(t *testing.T) {
	s := NewStub(1)
	p, err := s.Plan(errandView("house", 1, 0, 0, false))
	if err != nil {
		t.Fatal(err)
	}
	if !planHas(t, p, "quarry") {
		t.Errorf("the stockpile did not run ahead of the building plot site: %+v", p.Steps)
	}
}
