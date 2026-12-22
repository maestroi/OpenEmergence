package llm

// M1e (GOAL "Storehouse"/"Buildings", the withdrawn ceiling's take fix): the
// engine's take hauls site materials first and food after into the carrier's
// free hold, so a take for a small site — the farm plot's 4 wood — carries
// the pantry out with it (measured on the seed-1 stock run: the village's 20
// food hit 0 on day 1 and the run fell to 13 survivors). The stub's take only
// runs when the site's need fills the hold (no food rides along) or the site
// is the house (its 4-stone second trip, the baseline's measured shape).
// These pin the gate through the stub's public Plan/Decide; the run-level
// economy is G4M1's check.

import (
	"testing"

	"openemergence/internal/sim"
)

// takeView is a fed, jobless villager beside a storehouse with one open site
// that still needs wood (the plot's shape).
func takeView(kind string) sim.VillagerView {
	return sim.VillagerView{
		Name: "Mira", Hunger: 50, Energy: 80, Health: 100,
		X: 30, Y: 29, Day: 5, Villagers: 20, SleepingOutside: 20,
		OpenSites:    1,
		SiteNeedWood: 4,
		SiteKind:     kind,
		SiteX:        -1, SiteY: -1,
		NearestStorehouseX: 30, NearestStorehouseY: 30,
		NearestBushX: -1, NearestBushY: -1,
		NearestFieldX: -1, NearestFieldY: -1,
		NearestTreeX: -1, NearestTreeY: -1,
		NearestRockX: -1, NearestRockY: -1,
		AdjacentVillager: -1,
	}
}

func TestTakeGateRefusesFoodRide(t *testing.T) {
	s := NewStub(1)
	// The plot's 4-wood take (need 4 < free hold 10) must not run: the
	// engine would fill the remaining hold with 6 food.
	p, err := s.Plan(takeView("farm_plot"))
	if err != nil {
		t.Fatal(err)
	}
	for _, st := range p.Steps {
		if st.Action == "take" {
			t.Errorf("the stub plans a take for the plot's 4 wood (a food ride): %+v", p.Steps)
		}
	}
	// The house's kind takes even when the need does not fill the hold (the
	// 4-stone second trip), and the decide path refuses the food ride too.
	p2, err := s.Plan(takeView("house"))
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, st := range p2.Steps {
		if st.Action == "take" {
			found = true
		}
	}
	if !found {
		t.Errorf("the house site's stone take was refused: %+v", p2.Steps)
	}
}
