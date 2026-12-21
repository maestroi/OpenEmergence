package llm

// M1d-pre Economy (GOAL "Fish"/"Jobs", DIRECTION's unmeasured space): the
// stub's role economy — a hungry villager eats its own catch (a fish eases
// hunger like a berry, GOAL "Fish"), a fisher whose station is the water walks
// to it when the village is scarce and the fisher is well-fed, and a farmer
// tends the field instead of picking the berries beside it. The views are
// hand-built (no world), so these pin the rules, not a run.

import (
	"testing"

	"openemergence/internal/sim"
)

// TestStubEatsOwnCatch: a villager hungry above 70 carrying fish eats — the
// fisher's catch is its own food (the old rule walked a fish-full villager to
// the bushes instead of eating).
func TestStubEatsOwnCatch(t *testing.T) {
	s := NewStub(1)
	v := sim.VillagerView{
		Hunger: 75, CarryFish: 3, AdjacentBush: true,
		NearestBushX: 5, NearestBushY: 5,
		Energy: 60, VillageFood: 0, Villagers: 20,
	}
	d, err := s.Decide(v)
	if err != nil {
		t.Fatalf("Decide: %v", err)
	}
	if d.Action != "eat" {
		t.Errorf("a hungry villager carrying fish must eat its catch, got %q (%s)", d.Action, d.Reason)
	}
}

// TestStubFisherWalksToTheWater: a fisher off the shore in a scarce village,
// well-fed and awake, walks to the nearest fishable tile — the station the
// GOAL fish rule needs. The patrol (a random field row) is not the answer.
func TestStubFisherWalksToTheWater(t *testing.T) {
	s := NewStub(1)
	v := sim.VillagerView{
		Name: "Testa", Job: "fisher", Hunger: 40, Energy: 60,
		NearWater: false, NearestWaterX: 29, NearestWaterY: 50,
		NearestBushX: -1, NearestBushY: -1,
		NearestFieldX: -1, NearestFieldY: -1,
		VillageFood: 10, Villagers: 20,
	}
	d, err := s.Decide(v)
	if err != nil {
		t.Fatalf("Decide: %v", err)
	}
	if d.Action != "move_to" || d.Target != "29,50" {
		t.Errorf("a well-fed fisher off the shore must walk to the water 29,50, got %q -> %q (%s)", d.Action, d.Target, d.Reason)
	}
}

// TestStubFarmerPlansTheField: a farmer with a reachable bush beside it still
// plans the field walk — the role outranks the pantry while the job holds
// (GOAL "Jobs": the job is the day's work; the hungry cases still eat first).
func TestStubFarmerPlansTheField(t *testing.T) {
	s := NewStub(1)
	v := sim.VillagerView{
		Name: "Testb", Job: "farmer", Hunger: 40, Energy: 60,
		AdjacentBush: true, NearestBushX: 5, NearestBushY: 5,
		OnField: false, NearestFieldX: 31, NearestFieldY: 31,
		NearestWaterX: -1, NearestWaterY: -1,
		VillageFood: 10, Villagers: 20,
	}
	p, err := s.Plan(v)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	if len(p.Steps) == 0 || p.Steps[0].Action != "move_to" || p.Steps[0].Target != "31,31" {
		t.Errorf("a farmer off the field must plan the walk to the field 31,31, got %+v", p.Steps)
	}
}
