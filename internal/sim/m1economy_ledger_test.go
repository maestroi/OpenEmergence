package sim

// M1 economy rework (GOAL "Storehouse"/"Fish"/"Families and births"): the
// storehouse food ledger counts fish. GOAL: "Eating a fish lowers hunger by
// 30, like a berry or a crop" — fish is food — and the birth rule reads the
// storehouse's food, which the fish column holds too. The old ledger read
// only `Food` in both places, so a deposited fish never fed anyone and never
// counted toward the birth gate (the dead Fish column the economy starved
// beside). These tests pin the reworked ledger against the world's own
// surfaces.

import "testing"

// TestLedgerRoutineEatingCountsFish: a villager next to the storehouse above
// hunger 70 with nothing carried eats the storehouse's fish when its food is
// gone (and its food first when both are there) — GOAL "Routine eating takes
// food from the storehouse when a villager is next to it and carries none" +
// "Eating a fish lowers hunger by 30, like a berry or a crop".
func TestLedgerRoutineEatingCountsFish(t *testing.T) {
	// fish-only storehouse: the meal takes a fish
	w := NewWorld(1)
	w.Rules().Set("layout", 0) // the store is open on every side
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	w.SetBrain(&recordBrain{})
	bs := w.Buildings()[0]
	w.villagers[0].X, w.villagers[0].Y = bs.X-1, bs.Y // orthogonally beside the footprint
	w.villagers[0].Hunger = 80
	w.villagers[0].Carry = 0 // the spawn's 3 carried berries would mask the storehouse meal
	w.village.Food = 0
	w.village.Fish = 5
	w.Tick() // the spawn tick: the plan ask owns the villager, no routine yet
	w.Tick() // the routine meal
	if got := w.VillageStock().Fish; got != 4 {
		t.Errorf("a storehouse meal with no food must eat a fish, fish %d, want 4", got)
	}
	if h := w.villagers[0].Hunger; h > 60 {
		t.Errorf("the fish must ease hunger by EatRelief, hunger %d", h)
	}
	// food first: a meal takes the food before the fish
	w2 := NewWorld(1)
	w2.Rules().Set("layout", 0)
	w2.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	w2.SetBrain(&recordBrain{})
	bs2 := w2.Buildings()[0]
	w2.villagers[0].X, w2.villagers[0].Y = bs2.X-1, bs2.Y
	w2.villagers[0].Hunger = 80
	w2.villagers[0].Carry = 0
	w2.village.Food = 5
	w2.village.Fish = 5
	w2.Tick()
	w2.Tick()
	if got := w2.VillageStock(); got.Food != 4 || got.Fish != 5 {
		t.Errorf("a meal must take the food before the fish, got food %d fish %d", got.Food, got.Fish)
	}
}

// TestLedgerBirthGateCountsFish: the birth rule's storehouse food counts the
// fish column — a couple in a house with a free bed births while the
// storehouse holds 2 food per villager across food+fish (GOAL "Families and
// births": the storehouse holds at least 2 food per villager; fish is food).
func TestLedgerBirthGateCountsFish(t *testing.T) {
	w := birthSetup(t, []int{0, 1, 2, 3}, [][2]int{{0, 1}}, 0) // no Food at all
	w.Rules().Set("shifts", 0)                                 // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	w.village.Fish = 2 * len(w.villagers)                      // 2 fish per villager
	tickTo(w, 144)
	if len(w.villagers) != 21 {
		t.Fatalf("the storehouse's fish must count toward the birth food rule, pop %d", len(w.villagers))
	}
	// one fish short of the gate: no birth
	w2 := birthSetup(t, []int{0, 1, 2, 3}, [][2]int{{0, 1}}, 0)
	w2.village.Fish = 2*len(w2.villagers) - 1
	tickTo(w2, 144)
	if len(w2.villagers) != 20 {
		t.Fatalf("a storehouse below 2 food per villager (food+fish) must not birth, pop %d", len(w2.villagers))
	}
}
