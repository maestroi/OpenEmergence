package sim

// m1e_sustain_test.go — M1e (GOAL "Resources"/"Fish"/"Buildings"): multi-tick
// work advances one work tick per game tick while the villager stays at the
// work. GOAL counts work in ticks — "6 ticks give 1 fish", "4 ticks of work
// give 2 wood", "6 ticks of work give 1 stone", "build adds 1 work a tick" —
// and the ask economy (at most 10 asks a villager a day, GOAL outcome 5) must
// not have to spend one ask per work tick: a plan step or decision starts the
// work, and the ticks carry it. The work ends when it completes, the villager
// moves, sleeps, or its hunger passes the health line.

import "testing"

// waterEdge returns a grass tile orthogonally next to water, or -1.
func waterEdge(w *World) int {
	for i := range w.tiles {
		if w.tiles[i] != Grass {
			continue
		}
		x, y := i%MapSize, i/MapSize
		for _, d := range dirs {
			nx, ny := x+d[0], y+d[1]
			if nx >= 0 && nx < MapSize && ny >= 0 && ny < MapSize && w.tiles[ny*MapSize+nx] == Water {
				return i
			}
		}
	}
	return -1
}

// treeEdge returns a grass tile orthogonally next to a tree, or -1.
func treeEdge(w *World) int {
	for i := range w.tiles {
		if w.tiles[i] != Grass {
			continue
		}
		x, y := i%MapSize, i/MapSize
		for _, d := range dirs {
			nx, ny := x+d[0], y+d[1]
			if nx >= 0 && nx < MapSize && ny >= 0 && ny < MapSize && w.tiles[ny*MapSize+nx] == Tree {
				return i
			}
		}
	}
	return -1
}

// TestSustainedFishWork pins the GOAL fish number through quiet ticks: one
// applied fish tick at the water's edge, then five ticks with no ask at all —
// the six work ticks give one fish.
func TestSustainedFishWork(t *testing.T) {
	w := NewWorldScaled(1, 16, 1)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	w.village.Food = 40        // above the subsistence line (2 food per villager, 16 villagers): work is sustainable
	spreadVillagers(w)         // no meeting steals the work
	tickTo(w, 36)              // day: the routine sleeps the night
	spot := waterEdge(w)
	if spot < 0 {
		t.Fatal("no grass tile next to water on seed 1")
	}
	v := stand(w, spot)
	v.Hunger = 0
	if !decide(w, "fish") {
		t.Fatal("the first fish tick was refused at the water's edge")
	}
	for k := 0; k < 5; k++ {
		w.Tick()
	}
	got := w.Villagers()[0].CarryFish
	if got != 2 {
		t.Errorf("five quiet ticks after the first fish tick gave %d fish, want 2 (catch_fish 2, rules/thriving.json — T3a; 6 work ticks give one catch; work advances a tick at a time)", got)
	}
}

// TestSustainedChopWork pins the wood number: one chop tick then three quiet
// ticks — 4 work ticks give 2 wood and the tree becomes a stump.
func TestSustainedChopWork(t *testing.T) {
	w := NewWorldScaled(1, 16, 1)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	w.village.Food = 40        // above the subsistence line (2 food per villager, 16 villagers): work is sustainable
	spreadVillagers(w)
	tickTo(w, 36)
	spot := treeEdge(w)
	if spot < 0 {
		t.Fatal("no grass tile next to a tree on seed 1")
	}
	v := stand(w, spot)
	v.Hunger = 0
	if !decide(w, "chop") {
		t.Fatal("the first chop tick was refused next to the tree")
	}
	for k := 0; k < 3; k++ {
		w.Tick()
	}
	got := w.Villagers()[0].CarryWood
	if got != 2 {
		t.Errorf("three quiet ticks after the first chop tick gave %d wood, want 2 (GOAL: 4 work ticks give 2 wood)", got)
	}
}

// TestSustainedWorkEndsOnMove pins that work does not run away: a villager
// that leaves the work tile stops banking work ticks.
func TestSustainedWorkEndsOnMove(t *testing.T) {
	w := NewWorldScaled(1, 16, 1)
	w.village.Food = 40 // above the subsistence line (2 food per villager, 16 villagers): work is sustainable
	spreadVillagers(w)
	tickTo(w, 36)
	spot := waterEdge(w)
	if spot < 0 {
		t.Fatal("no grass tile next to water on seed 1")
	}
	// An inland grass tile: no water in its 8-neighbourhood.
	inland := -1
	for i := range w.tiles {
		if w.tiles[i] != Grass {
			continue
		}
		x, y := i%MapSize, i/MapSize
		near := false
		for dy := -2; dy <= 2 && !near; dy++ {
			for dx := -2; dx <= 2 && !near; dx++ {
				nx, ny := x+dx, y+dy
				if nx >= 0 && ny >= 0 && nx < MapSize && ny < MapSize && w.tiles[ny*MapSize+nx] == Water {
					near = true
				}
			}
		}
		if !near {
			inland = i
			break
		}
	}
	if inland < 0 {
		t.Fatal("no inland grass tile on seed 1")
	}
	v := stand(w, spot)
	v.Hunger = 0
	if !decide(w, "fish") {
		t.Fatal("the first fish tick was refused")
	}
	// Walk away: the work ends, the half-banked fish tick is not carried.
	v.path = [][2]int{{inland % MapSize, inland / MapSize}}
	for k := 0; k < 6; k++ {
		w.Tick()
	}
	got := w.Villagers()[0].CarryFish
	if got != 0 {
		t.Errorf("work after leaving the water's edge gave %d fish, want 0 (the work ends when the villager moves)", got)
	}
}
