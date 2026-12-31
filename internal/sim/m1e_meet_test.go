package sim

// m1e_meet_test.go — M1e lever 3 (GOAL "Families and births", the meeting
// rule): housemates actually meet daily. The measured birth blocker: the
// house-1 residents topped out at 15/50 mutual scores while they scattered on
// food work — talks fire on adjacency, and a scattered pair meets at most
// once a day (metToday). The bed is in the house, so at 21:00 the house's
// residents walk home and share the evening beside each other: the meeting
// ask fires and the talk scores climb toward BirthScoreMin.

import "testing"

// TestHousematesMeetAtNight pins the evening co-location: two bedded adults
// a short walk from their finished house walk home at 21:00 and stand beside
// each other by the night's sleep.
func TestHousematesMeetAtNight(t *testing.T) {
	w := NewWorldScaled(1, 20, 1)
	w.Rules().Set("shifts", 0) // T3a: the default world lives by thriving (shifts on); this test pins the ask-driven world
	tickTo(w, 60)              // day
	w.village.Food = 60        // above the subsistence line (2 food per villager): the evening meet is affordable
	// A finished 2x2 house on grass six-to-nine tiles from the spawn cluster.
	v0 := w.villagers[0]
	hx, hy := -1, -1
	for y := 1; y < MapSize-2 && hx < 0; y++ {
		for x := 1; x < MapSize-2 && hx < 0; x++ {
			d := abs(x-v0.X) + abs(y-v0.Y)
			if d < 6 || d > 9 {
				continue
			}
			ok := true
			for dy := 0; dy < 2 && ok; dy++ {
				for dx := 0; dx < 2 && ok; dx++ {
					i := (y+dy)*MapSize + (x + dx)
					if w.tiles[i] != Grass || w.isBush(i) || w.isField(i) {
						ok = false
					}
				}
			}
			if ok {
				hx, hy = x, y
			}
		}
	}
	if hx < 0 {
		t.Fatal("no 2x2 grass block six-to-nine tiles from the cluster")
	}
	w.buildings = append(w.buildings, Building{Kind: "house", X: hx, Y: hy, Done: true})
	hi := len(w.buildings) - 1
	// Two bedded adults near the cluster (a walk from the house, not home).
	parked := 0
	for i := range w.villagers {
		if parked >= 2 {
			break
		}
		v := &w.villagers[i]
		d := abs(v.X-hx) + abs(v.Y-hy)
		if d < 3 || d > 9 {
			continue
		}
		v.Home = hi
		parked++
	}
	if parked < 2 {
		t.Fatal("no two villagers within a walk of the house")
	}
	tickTo(w, 125) // 20:50 — before the evening walk
	for i := range w.villagers {
		if w.villagers[i].Home == hi {
			w.villagers[i].Hunger, w.villagers[i].Energy, w.villagers[i].Carry = 50, 80, 0
		}
	}
	w.Tick() // 20:50 passes
	tickTo(w, 126)
	w.Tick() // 21:00 — the evening walk home
	var walkers int
	for i := range w.villagers {
		if v := &w.villagers[i]; v.Home == hi && (len(v.path) > 0 || w.buildings[hi].atDoor(v.X, v.Y)) {
			walkers++ // or there already
		}
	}
	if walkers < 2 {
		t.Errorf("only %d of the 2 bedded housemates started the evening walk home — want both (the bed is in the house; housemates must meet daily)", walkers)
	}
	// By the night's sleep they stand beside each other at the house (the
	// walk runs past 22:00 — a walker finishes its walk first).
	tickTo(w, 136)
	a, b := -1, -1
	for i := range w.villagers {
		if w.villagers[i].Home == hi && !w.villagers[i].Dead {
			if a < 0 {
				a = i
			} else if b < 0 {
				b = i
			}
		}
	}
	atHouse := 0
	for _, i := range []int{a, b} {
		v := &w.villagers[i]
		if abs(v.X-hx)+abs(v.Y-hy) <= 2 {
			atHouse++
		}
	}
	if atHouse < 2 {
		t.Errorf("housemates at (%d,%d) and (%d,%d), house at (%d,%d) — want them home by the night", w.villagers[a].X, w.villagers[a].Y, w.villagers[b].X, w.villagers[b].Y, hx, hy)
	}
	if va, vb := w.villagers[a], w.villagers[b]; abs(va.X-vb.X)+abs(va.Y-vb.Y) > 1 { // they share a door, so also its square
		t.Errorf("the housemates ended %d tiles apart — want them beside each other", abs(w.villagers[a].X-w.villagers[b].X)+abs(w.villagers[a].Y-w.villagers[b].Y))
	}
}
