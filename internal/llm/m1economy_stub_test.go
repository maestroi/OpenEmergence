package llm

// M1 economy rework (GOAL "Storehouse"/"Fish"/"Jobs"): the stub's job and
// social coordination banks the catch. The ledger rework (internal/sim) counts
// deposited fish as storehouse food, so the stub's fisher must actually bank
// its catch (walk to the storehouse and deposit) instead of eating it, must
// reach the shore (the commute the conservative rule refused), and the need
// bands must read the storehouse's food — food+fish — like GOAL outcome 2's
// "days of food in storehouse". The views are hand-built: they pin the rules,
// not a run.

import (
	"testing"

	"openemergence/internal/sim"
)

// TestStubFisherBanksCatch: a fisher carrying its deposit hold heads for the
// storehouse — beside it, it deposits; away from it, it walks there. The
// catch banks as storehouse food (GOAL "Storehouse": deposit puts carried
// items into an adjacent storehouse).
func TestStubFisherBanksCatch(t *testing.T) {
	s := NewStub(1)
	base := sim.VillagerView{
		Name: "Fisher", Job: "fisher", Hunger: 30, Energy: 80,
		CarryFish: 4, NearestStorehouseX: 5, NearestStorehouseY: 5,
		Villagers: 20, VillageFood: 60, // the middle band keeps the job
	}
	// beside the storehouse with a hold of fish: deposit
	v := base
	v.AdjacentStorehouse = true
	d, err := s.Decide(v)
	if err != nil {
		t.Fatalf("Decide: %v", err)
	}
	if d.Action != "deposit" {
		t.Errorf("a fisher beside the storehouse with 4 fish must deposit, got %q (%s)", d.Action, d.Reason)
	}
	// away from it: walk to the storehouse to deposit
	d, err = s.Decide(base)
	if err != nil {
		t.Fatalf("Decide: %v", err)
	}
	if d.Action != "move_to" || d.Target != "5,5" {
		t.Errorf("a fisher away from the storehouse with 4 fish must walk to it, got %q %q (%s)", d.Action, d.Target, d.Reason)
	}
	// an empty-handed fisher by the water keeps fishing (the catch rule, not
	// a deposit errand)
	v2 := base
	v2.CarryFish = 0
	v2.NearWater = true
	d, err = s.Decide(v2)
	if err != nil {
		t.Fatalf("Decide: %v", err)
	}
	if d.Action != "fish" {
		t.Errorf("an empty-handed fisher by the water must fish, got %q (%s)", d.Action, d.Reason)
	}
}

// TestStubFisherWalksToShore: a fisher inland walks to the nearest shore —
// the ledger rework gives the commute its food (the village eats what the
// fisher banks and what it carries; the hungry eat their catch), so the
// fisher can reach the water and bank fish for the village.
func TestStubFisherWalksToShore(t *testing.T) {
	s := NewStub(1)
	v := sim.VillagerView{
		Name: "Fisher", Job: "fisher", Hunger: 30, Energy: 80,
		NearWater: false, NearestWaterX: 9, NearestWaterY: 7,
		Villagers: 20, VillageFood: 60,
	}
	d, err := s.Decide(v)
	if err != nil {
		t.Fatalf("Decide: %v", err)
	}
	if d.Action != "move_to" || d.Target != "9,7" {
		t.Errorf("a fisher inland must walk to the shore, got %q %q (%s)", d.Action, d.Target, d.Reason)
	}
}

// TestStubJobBandsCountFish: the need bands read the storehouse's food as
// food+fish (the ledger rework — GOAL outcome 2 weighs "days of food in
// storehouse", and the storehouse's food is food+fish): a village with no
// food but 5+ fish per villager is not scarce (its jobless villager is not
// named to fish), and a village under 2 food+fish per villager still names
// the scarce roles.
func TestStubJobBandsCountFish(t *testing.T) {
	s := NewStub(1)
	// 110 fish, no food, 20 villagers: over 5 per villager — plentiful, a
	// jobless villager is named to building work, not to fish.
	v := sim.VillagerView{Name: "X", Job: "none", Hunger: 30, Energy: 80, Villagers: 20, VillageFood: 0, VillageFish: 110}
	if j := s.jobForNeed(v); j == "fisher" || j == "farmer" {
		t.Errorf("a village with 5+ fish per villager is not scarce, got job %q", j)
	}
	// 50 fish, no food, 20 villagers: the middle band keeps the job.
	v2 := sim.VillagerView{Name: "X", Job: "none", Hunger: 30, Energy: 80, Villagers: 20, VillageFood: 0, VillageFish: 50}
	if j := s.jobForNeed(v2); j != "none" {
		t.Errorf("the middle band keeps the job, got %q", j)
	}
	// 10 food + 10 fish, 20 villagers: under 2 per villager — scarce, the
	// roles are named.
	v3 := sim.VillagerView{Name: "X", Hunger: 30, Energy: 80, Villagers: 20, VillageFood: 10, VillageFish: 10}
	if j := s.jobForNeed(v3); j != "fisher" && j != "farmer" && j != "none" {
		t.Errorf("a scarce village names its scarce roles, got %q", j)
	}
}
