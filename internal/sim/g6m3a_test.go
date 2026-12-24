package sim

// M3a (GOAL "What comes first for the stub", line 1 — Stay alive): the
// survival order runs in the engine's routine layer, the no-model layer —
// food from whichever source it can reach soonest (carry, storehouse, bush,
// ripe field, fish), work put down for it, leaving early enough to arrive,
// and a starving villager wakes at night and goes to eat. Pinned through a
// scripted idle brain (the routine contract stands without a model anywhere,
// the m1b_rules_test.go precedent) — never the llm stub, which sim cannot
// import.

import "testing"

// m3aWorld is a spread, awake-able night world with an idle brain, ten ticks
// past the spawn ask: every ask answers idle, so only the routine layer acts.
func m3aWorld(t *testing.T) *World {
	t.Helper()
	w := NewWorldScaled(1, 20, 1)
	w.SetBrain(&recordBrain{})
	spreadVillagers(w)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the survival order the M3a item landed
	tickTo(w, 10)
	if !w.IsNight() {
		t.Fatalf("the test world must be at night (22:00-06:00), tick %d", w.tick)
	}
	return w
}

// m3aStorehouse returns the first finished storehouse (-1 when none).
func m3aStorehouse(w *World) int {
	for bi := range w.buildings {
		if w.buildings[bi].Kind == "storehouse" && w.buildings[bi].Done {
			return bi
		}
	}
	return -1
}

// m3aFootprintDist is the Manhattan distance from (x,y) to a building's
// 2x2 footprint.
func m3aFootprintDist(x, y int, b *Building) int {
	dx := 0
	if x < b.X {
		dx = b.X - x
	} else if x > b.X+1 {
		dx = x - b.X - 1
	}
	dy := 0
	if y < b.Y {
		dy = b.Y - y
	} else if y > b.Y+1 {
		dy = y - b.Y - 1
	}
	return dx + dy
}

// m3aTile picks a passable tile for villager 0 with: footprint distance in
// [minD,maxD] from the storehouse, no water-adjacent tile within 6 (the fish
// errand stays out), and at least 3 tiles from every other villager (no
// meeting ask). -1,-1 when the map holds none.
func m3aTile(w *World, sb *Building, minD, maxD int) (int, int) {
	for y := 1; y < MapSize-1; y++ {
		for x := 1; x < MapSize-1; x++ {
			if !w.passable(x, y) {
				continue
			}
			d := m3aFootprintDist(x, y, sb)
			if d < minD || d > maxD {
				continue
			}
			if wx, wy, ok := w.nearestTileMatching(x, y, 6, func(x, y int) bool {
				return w.nextToWater(y*MapSize + x)
			}); ok && abs(wx-x)+abs(wy-y) <= 6 {
				continue
			}
			close := false
			for j := range w.villagers {
				if j == 0 || w.villagers[j].Dead {
					continue
				}
				if abs(w.villagers[j].X-x)+abs(w.villagers[j].Y-y) < 3 {
					close = true
					break
				}
			}
			if close {
				continue
			}
			return x, y
		}
	}
	return -1, -1
}

func TestG6M3aStubFoodFirst(t *testing.T) {
	w := m3aWorld(t)
	si := m3aStorehouse(w)
	if si < 0 {
		t.Fatal("the test world has no finished storehouse")
	}
	sb := &w.buildings[si]

	// --- carry comes first: a hungry villager eats what it carries, in place ---
	w.villagers[0].Sleeping = false
	w.villagers[0].Hunger = 80
	w.villagers[0].Carry, w.villagers[0].CarryFish = 2, 0
	w.Tick()
	if w.villagers[0].Carry != 1 || w.villagers[0].Hunger > 51 {
		t.Fatalf("a hungry carrier must eat in place: carry %d (want 1), hunger %d (want <= 51)", w.villagers[0].Carry, w.villagers[0].Hunger)
	}
	if len(w.villagers[0].path) != 0 {
		t.Fatal("eating what it carries must not walk anywhere")
	}

	// --- work goes down for the soonest source: mid-chop, hunger 75 (the
	// routine line, early enough to arrive), every bush empty — the storehouse
	// is the only source, and the villager leaves its work and walks to it ---
	w = m3aWorld(t)
	for bi := range w.bushes {
		w.bushes[bi].Berries = 0
	}
	w.village.Food, w.village.Fish = 20, 0
	gx, gy := m3aTile(w, sb, 4, 6)
	if gx < 0 {
		t.Fatal("no suitable tile for the storehouse-errand scenario")
	}
	v := stand(w, gy*MapSize+gx)
	v.Hunger = 75
	v.Carry, v.CarryFish, v.CarryWood, v.CarryStone = 0, 0, 0, 0
	v.workKind, v.workTile = "chop", -1 // mid-work: the errand puts it down
	w.Tick()
	if w.villagers[0].workKind != "" {
		t.Fatalf("hunger must put work down (GOAL: it puts work down for this), work %q kept", w.villagers[0].workKind)
	}
	if len(w.villagers[0].path) == 0 {
		t.Fatal("a hungry villager with a reachable source must leave for it (GOAL: leaving early enough to arrive)")
	}
	if w.villagers[0].Hunger >= HealthHungerAt {
		t.Fatalf("the errand must leave at the routine line, under the health line: hunger %d", w.villagers[0].Hunger)
	}
	end := w.villagers[0].path[len(w.villagers[0].path)-1]
	if !w.nextToStorehouse(end[1]*MapSize + end[0]) {
		t.Fatalf("the walk must head for the storehouse (the soonest source), end %d,%d", end[0], end[1])
	}

	// --- the soonest source wins: a bush 2-4 tiles away beats a stocked
	// storehouse 10+ tiles away ---
	w = m3aWorld(t)
	w.village.Food, w.village.Fish = 20, 0 // the storehouse holds food, but is far
	for bi := range w.bushes {
		w.bushes[bi].Berries = 0
	}
	found := false
	for bi := range w.bushes {
		w.bushes[bi].Berries = 2
		// a tile 2-4 from this bush's gatherable ring, storehouse far, no water near
		for y := 1; y < MapSize-1 && !found; y++ {
			for x := 1; x < MapSize-1 && !found; x++ {
				if !w.passable(x, y) {
					continue
				}
				gx2, gy2 := w.nearestGatherTile(x, y)
				if gx2 < 0 {
					continue
				}
				d := abs(gx2-x) + abs(gy2-y)
				if d < 2 || d > 4 {
					continue
				}
				if m3aFootprintDist(x, y, sb) < 10 {
					continue
				}
				if _, _, ok := w.nearestTileMatching(x, y, 6, func(x, y int) bool {
					return w.nextToWater(y*MapSize + x)
				}); ok {
					continue
				}
				close := false
				for j := range w.villagers {
					if j == 0 || w.villagers[j].Dead {
						continue
					}
					if abs(w.villagers[j].X-x)+abs(w.villagers[j].Y-y) < 3 {
						close = true
						break
					}
				}
				if close {
					continue
				}
				v := stand(w, y*MapSize+x)
				v.Hunger = 75
				v.Carry, v.CarryFish, v.CarryWood, v.CarryStone = 0, 0, 0, 0
				w.Tick()
				if len(w.villagers[0].path) == 0 {
					t.Fatal("a hungry villager must leave for the soonest source (the nearby bush)")
				}
				end := w.villagers[0].path[len(w.villagers[0].path)-1]
				if !w.gatherable(end[0], end[1]) {
					t.Fatalf("the walk must head for the bush, not the stocked storehouse 10+ tiles away: end %d,%d", end[0], end[1])
				}
				found = true
			}
		}
		if found {
			break
		}
	}
	if !found {
		t.Fatal("no bush-and-tile pair for the soonest-source scenario")
	}
}

func TestG6M3aStarvingWakesAtNight(t *testing.T) {
	w := m3aWorld(t)
	v := &w.villagers[0]
	v.Sleeping, v.Action = true, "sleep"
	v.Hunger, v.Energy = 95, 50 // starving: past the health line
	v.Carry, v.CarryFish = 0, 0
	w.village.Food = 20
	if w.nextToStorehouse(v.Y*MapSize + v.X) {
		t.Fatal("the starving villager must not stand beside the storehouse (the walk is the point)")
	}
	w.Tick() // hunger ticks to 96 at the top of the tick, then the wake
	if v.Sleeping {
		t.Fatal("a starving villager wakes at night and goes to eat (GOAL: stay alive)")
	}
	if v.Action == "sleep" {
		t.Fatal("the woken villager must not fall back asleep at night")
	}
	if len(v.path) == 0 {
		t.Fatal("the woken starving villager must walk to food (GOAL: goes to eat)")
	}
	end := v.path[len(v.path)-1]
	if !w.nextToStorehouse(end[1]*MapSize+end[0]) && !w.gatherable(end[0], end[1]) {
		t.Fatalf("the walk must head for a food source, end %d,%d", end[0], end[1])
	}
}
