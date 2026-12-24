package sim

// (T3 item 4, 2026-12-24): births count only while the village is below its
// population limit — a full village has no births (main's engine gates births
// at PopulationCap 60, village.go's dayTurnVillage; GOAL outcome 6 and the
// sixth-review ruling: old age is not part of this goal). Pinned here on a
// prepared full village — a qualifying couple, a house with a free bed and
// food above the rule, everything a birth needs except room below the cap —
// with a below-the-cap control so the test can fail if the gate is removed.

import "testing"

// preparedVillage returns a world of n survivors with one finished house, a
// mutually-qualifying couple (score 60 both ways) bedded in it and the
// storehouse above the food rule: every birth condition holds except the
// population cap itself.
func preparedVillage(t *testing.T, n int) *World {
	t.Helper()
	w := NewWorldScaled(1, n, 1)
	w.Rules().Set("shifts", 0) // the idle recordBrain world, as TestBirths pins
	w.SetBrain(&recordBrain{})
	w.village.Food = BirthFoodPerVillager * n // the storehouse holds >= 2 food per villager
	w.buildings = append(w.buildings, Building{Kind: "house", X: 5, Y: 5, Done: true})
	hi := len(w.buildings) - 1
	w.villagers[0].Home = hi
	w.villagers[1].Home = hi
	w.relations[0][1] = 60
	w.relations[1][0] = 60
	return w
}

func TestG6T3FullVillageHasNoBirths(t *testing.T) {
	// A prepared full village: population at the cap, the couple qualified,
	// the house has a free bed, the store holds above the food rule — the
	// day turn must birth nobody (GOAL outcome 6: births count only while
	// the village is below its population limit).
	w := preparedVillage(t, PopulationCap)
	tickTo(w, 144)
	if len(w.villagers) != PopulationCap {
		t.Fatalf("a full village birthed: population %d, cap %d", len(w.villagers), PopulationCap)
	}
	if got := w.Births(); got != 0 {
		t.Errorf("birth count %d on a full village, want 0", got)
	}
	for _, ev := range w.feed {
		if ev.Action == "birth" {
			t.Errorf("a full village must not birth, feed has %q", ev.Reason)
		}
	}

	// Control — the test must be able to fail: the same village one below
	// the cap births exactly one child at the same day turn, so a tree
	// without the cap gate fails the full-village leg above.
	w2 := preparedVillage(t, PopulationCap-1)
	tickTo(w2, 144)
	if len(w2.villagers) != PopulationCap {
		t.Fatalf("a village below the cap must birth up to it, population %d, want %d", len(w2.villagers), PopulationCap)
	}
	if got := w2.Births(); got != 1 {
		t.Errorf("birth count %d below the cap, want 1", got)
	}
}
