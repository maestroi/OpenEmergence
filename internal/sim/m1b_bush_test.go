package sim

// M1b-2 (GOAL "When the model is asked"): two villagers standing beside
// the same bush are not both "beside a bush" — the bush regrows four
// berries a game day, not enough for two — so the view offers the one with
// no own bush a different bush and they do not strip the same one.

import "testing"

// TestAskRulesOwnBush pins the shared-bush rule: two villagers standing
// beside the same bush are not both "beside a bush"; the nearest gather
// tile the view offers avoids the shared bush while another bush with
// berries is reachable.
func TestAskRulesOwnBush(t *testing.T) {
	w := NewWorld(1)
	bi, sideA, sideB := -1, [2]int{}, [2]int{}
	for k, b := range w.bushes {
		var sides [][2]int
		for _, d := range dirs {
			x, y := b.X+d[0], b.Y+d[1]
			if w.passable(x, y) && !w.isBush(y*MapSize+x) && !w.isField(y*MapSize+x) {
				sides = append(sides, [2]int{x, y})
			}
		}
		if len(sides) >= 2 {
			bi, sideA, sideB = k, sides[0], sides[1]
			break
		}
	}
	if bi < 0 {
		t.Fatal("no bush with two free sides")
	}
	b := w.bushes[bi]
	w.bushes[bi].Berries = 3
	w.villagers[0].X, w.villagers[0].Y = sideA[0], sideA[1]
	w.villagers[1].X, w.villagers[1].Y = sideB[0], sideB[1]
	if w.view(0).AdjacentBush {
		t.Errorf("beside bush %d,%d which villager 1 also stands beside: must not read as its own bush", b.X, b.Y)
	}
	nx, ny := w.nearestGatherTileFor(0)
	if nx < 0 {
		t.Fatal("no other bush reachable for villager 0")
	}
	if abs(nx-b.X)+abs(ny-b.Y) == 1 {
		t.Errorf("the nearest gather tile %d,%d must avoid the shared bush %d,%d", nx, ny, b.X, b.Y)
	}
}
