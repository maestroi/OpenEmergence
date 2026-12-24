package sim

// TestBirths pins goal-4 M1d (GOAL.md "Families and births"): two adults each
// scoring the other >=50, sharing a house with a free bed, while the storehouse
// holds >=2 food per villager, have a child at most once every 3 game days per
// house; the child has a seed name and personality, never works (job "none")
// and becomes an adult after 4 game days; the population cap is 60. The child,
// the per-house cooldown and the birth count ride the save and the state hash
// (GOAL "Conventions").
//
// Bed reading (recorded in ARCHITECTURE.md/NOTES): a house sleeps 4 beds and a
// finished house hands all of them out (M1c, TestBuildings), so "sharing a
// house with a free bed" counts a couple (mutual score >=50, same house) as one
// bed — the only reading under which GOAL's own birth rule can ever hold.
// Children sleep outside (M5 gives house beds to sleep-outside villagers).

import (
	"strings"
	"testing"
)

// birthSetup builds a world with one finished house, the given villager IDs
// bedded in it, mutual scores set for the listed pairs, and the storehouse
// stocked above the food rule.
func birthSetup(t *testing.T, ids []int, pairs [][2]int, foodPerVillager int) *World {
	t.Helper()
	w := NewWorld(1)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	w.SetBrain(&recordBrain{})
	w.village.Food = foodPerVillager * len(w.villagers)
	w.buildings = append(w.buildings, Building{Kind: "house", X: 5, Y: 5, Done: true})
	hi := len(w.buildings) - 1
	for _, id := range ids {
		w.villagers[id].Home = hi
	}
	for _, p := range pairs {
		w.relations[p[0]][p[1]] = 60
		w.relations[p[1]][p[0]] = 60
	}
	return w
}

// tickAlive steps to tick n keeping the population fed and healthy — the idle
// test brain never eats, and the long cooldown/growth legs need the couple
// alive.
func tickAlive(w *World, n int) {
	for w.tick < n {
		w.Tick()
		for i := range w.villagers {
			w.villagers[i].Hunger = 20
			w.villagers[i].Health = 100
		}
	}
}

func TestBirths(t *testing.T) {
	// --- the GOAL rule fires: a couple (>=50 both ways) in a house with a
	// free bed, food >= 2 per villager -> a child at the day turn ---
	w := birthSetup(t, []int{0, 1, 2, 3}, [][2]int{{0, 1}}, 10)
	tickTo(w, 144) // the first day turn
	if len(w.villagers) != 21 {
		t.Fatalf("want one child at the day turn, population %d", len(w.villagers))
	}
	child := w.villagers[20]
	if !child.IsChild {
		t.Error("the newcomer must be a child (GOAL 'Families and births')")
	}
	if child.Name == "" || child.Personality == "" {
		t.Errorf("the child must have a seed name and personality, got %q/%q", child.Name, child.Personality)
	}
	if child.Job != "none" {
		t.Errorf("a child never works: job %q, want none", child.Job)
	}
	if child.Home != -1 {
		t.Errorf("a child sleeps outside until a house bed is free for it: home %d", child.Home)
	}
	found := false
	for _, ev := range w.feed {
		if ev.Action == "birth" && strings.Contains(ev.Reason, "have a child") &&
			strings.Contains(ev.Reason, w.villagers[0].Name) && strings.Contains(ev.Reason, w.villagers[1].Name) &&
			strings.Contains(ev.Reason, child.Name) {
			found = true
		}
	}
	if !found {
		t.Error("the feed lacks the '<parent> and <parent> have a child: <child>' line (GOAL)")
	}
	if got := w.Births(); got != 1 {
		t.Errorf("birth count %d, want 1", got)
	}
	tickAlive(w, 288) // the day turn after: the day row counts the birth
	if len(w.dayStats) < 2 || w.dayStats[1].Births != 1 {
		t.Errorf("the day-1 metrics row must count the birth, got %+v", w.dayStats[min(1, len(w.dayStats)-1)])
	}

	// --- the cooldown: at most once every 3 game days per house ---
	tickAlive(w, 432) // 2 game days after the birth (the idle brain's villagers would starve)
	if len(w.villagers) != 21 {
		t.Fatalf("a second child at 2 game days breaks the once-per-3-days cooldown, pop %d", len(w.villagers))
	}
	tickAlive(w, 576) // 3 game days after: the house may birth again
	if len(w.villagers) != 22 {
		t.Fatalf("the house must birth again after 3 game days (GOAL cooldown), pop %d", len(w.villagers))
	}

	// --- the child becomes an adult after 4 game days (born at 144) ---
	if !w.villagers[20].IsChild {
		t.Error("the child is still a child at 3 game days")
	}
	tickAlive(w, 720) // 4 game days after the birth
	if w.villagers[20].IsChild {
		t.Error("the child must be an adult after 4 game days (GOAL)")
	}

	// --- a score below 50 refuses (both sides must hold) ---
	w2 := birthSetup(t, []int{0, 1, 2, 3}, [][2]int{{0, 1}}, 2)
	w2.relations[1][0] = 49 // one side short of 50
	tickTo(w2, 144)
	if len(w2.villagers) != 20 {
		t.Error("a pair scoring the other 49 must not birth (GOAL: both >=50)")
	}

	// --- no free bed: four single adults fill the house ---
	w3 := birthSetup(t, []int{0, 1, 2, 3}, nil, 2)
	tickTo(w3, 144)
	if len(w3.villagers) != 20 {
		t.Error("a full house (4 beds, no couple to share) must not birth (GOAL: a free bed)")
	}

	// --- the food rule: less than 2 food per villager refuses ---
	w4 := birthSetup(t, []int{0, 1, 2, 3}, [][2]int{{0, 1}}, 1)
	tickTo(w4, 144)
	if len(w4.villagers) != 20 {
		t.Error("the storehouse below 2 food per villager must not birth (GOAL)")
	}

	// --- the population cap: 60 is the ceiling ---
	w5 := NewWorldScaled(1, 60, 1)
	w5.SetBrain(&recordBrain{})
	w5.village.Food = 200
	w5.buildings = append(w5.buildings, Building{Kind: "house", X: 5, Y: 5, Done: true})
	w5.villagers[0].Home, w5.villagers[1].Home = len(w5.buildings)-1, len(w5.buildings)-1
	w5.relations[0][1], w5.relations[1][0] = 60, 60
	tickTo(w5, 144)
	if len(w5.villagers) != 60 {
		t.Errorf("the population passed the 60 cap (GOAL), pop %d", len(w5.villagers))
	}

	// --- the couple shares one bed: couple + 2 singles = 3 beds, a free bed
	// remains (the reading that makes GOAL's rule hold in a full house) ---
	w6 := birthSetup(t, []int{0, 1, 2, 3}, [][2]int{{0, 1}}, 2)
	if got := w6.houseBedUsage(len(w6.buildings) - 1); got != 3 {
		t.Errorf("bed usage %d for a couple + 2 singles, want 3 (a couple shares one bed)", got)
	}

	// --- the child, the cooldown and the count ride the save and the hash ---
	doc := w.Snapshot()
	loaded, err := LoadSave(doc)
	if err != nil {
		t.Fatalf("LoadSave: %v", err)
	}
	child2 := w.villagers[21] // born at 576, still a child at 720
	if !loaded.villagers[21].IsChild || loaded.villagers[21].Name != child2.Name {
		t.Errorf("the loaded child %+v, want the child %q", loaded.villagers[21], child2.Name)
	}
	h0 := loaded.StateHash()
	loaded.villagers[21].IsChild = false
	if loaded.StateHash() == h0 {
		t.Error("the state hash must cover the child (GOAL Conventions)")
	}
	loaded2, _ := LoadSave(doc)
	loaded2.villagers[0].Home = -1
	if loaded2.StateHash() == h0 {
		t.Error("the state hash must cover the bed (GOAL Conventions)")
	}
}
