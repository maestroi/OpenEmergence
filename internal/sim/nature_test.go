package sim

import "testing"

// TestNatureForest is goal-8 M1: with natureOn() a felled tree's stump gets
// tree_days instead of stump_regrow_days in chop, and in the stump loop a due
// stump becomes a tree only where a standing tree (tile Tree, not a stump) is
// within 2 squares — decided on the pre-tick forest, so map order cannot
// matter; a lonely stump is due again a day later. Without the rule the loop
// is what it was.

// fullHands stops every villager from carrying anything (and so from ever
// finishing a chop), so a leg's stumps can only change through the loop.
func fullHands(w *World) {
	for i := range w.villagers {
		w.villagers[i].CarryWood = w.Rule("carry_cap")
	}
}

// clearAround makes every tile within 2 squares of the given centres grass,
// except the tiles in keep — the seed forest near a corner must not decide a
// "lonely" leg on its own.
func clearAround(w *World, keep map[int]bool, centres ...int) {
	for _, c := range centres {
		cx, cy := c%w.size, c/w.size
		for dy := -2; dy <= 2; dy++ {
			for dx := -2; dx <= 2; dx++ {
				nx, ny := cx+dx, cy+dy
				if nx < 0 || ny < 0 || nx >= w.size || ny >= w.size {
					continue
				}
				j := ny*w.size + nx
				if !keep[j] {
					w.tiles[j] = Grass
				}
			}
		}
	}
}

func TestNatureForest(t *testing.T) {
	// --- chop: with nature a stump waits tree_days, without it stump_regrow_days ---
	for _, nature := range []int{0, 1} {
		w := NewWorld(1)
		if err := w.Rules().Set("nature", nature); err != nil {
			t.Fatalf("nature %d: %v", nature, err)
		}
		if w.Rule("tree_days") != 4 {
			t.Fatalf("tree_days default %d, want 4 (the first guess M5 swept to the T1 load world's 34; GOAL: numbers are free)", w.Rule("tree_days"))
		}
		ti := 3*w.size + 3
		w.tiles[ti] = Tree
		w.villagers[0].X, w.villagers[0].Y = 4, 3 // beside the tree
		for k := 0; k < w.Rule("chop_work"); k++ {
			if !w.execute(0, Decision{Action: "chop"}) {
				t.Fatalf("nature %d: chop %d refused", nature, k)
			}
		}
		regrow := w.Rule("stump_regrow_days")
		if nature == 1 {
			regrow = w.Rule("tree_days")
		}
		if got := w.stumpAt[ti]; got != w.tick+regrow*DayTicks {
			t.Fatalf("nature %d: stump due at tick %d, want %d (regrow %d days)", nature, got, w.tick+regrow*DayTicks, regrow)
		}
	}

	// --- a stump beside a tree is a tree after tree_days; distance pins the "2 squares" ---
	for _, d := range []int{1, 2} {
		w := NewWorld(2)
		w.Rules().Set("nature", 1)
		fullHands(w)
		sx, sy := 5, 5
		si := sy*w.size + sx
		w.tiles[si] = Tree
		w.tiles[(sy+d)*w.size+sx+d] = Tree // standing tree at Chebyshev distance d
		td := w.Rule("tree_days")
		w.stumpAt[si] = w.tick + td*DayTicks
		for k := 0; k < td*DayTicks+2; k++ {
			w.Tick()
		}
		if _, ok := w.stumpAt[si]; ok {
			t.Fatalf("a stump beside a tree at distance %d is still a stump after tree_days", d)
		}
		if w.tiles[si] != Tree {
			t.Fatalf("the square left the tree tile (now %d)", w.tiles[si])
		}
	}
	// a tree only at distance 3 does not bring it back
	{
		w := NewWorld(2)
		w.Rules().Set("nature", 1)
		fullHands(w)
		si := 5*w.size + 5
		w.tiles[si] = Tree
		w.tiles[8*w.size+8] = Tree // Chebyshev distance 3
		clearAround(w, map[int]bool{si: true, 8*w.size + 8: true}, si)
		td := w.Rule("tree_days")
		w.stumpAt[si] = w.tick + td*DayTicks
		for k := 0; k < td*DayTicks+2; k++ {
			w.Tick()
		}
		if _, ok := w.stumpAt[si]; !ok {
			t.Fatal("a lonely stump grew back next to a tree 3 squares away")
		}
	}

	// --- a lonely stump is still a stump after 30 days ---
	{
		w := NewWorld(3)
		w.Rules().Set("nature", 1)
		fullHands(w)
		si := 5*w.size + 5
		w.tiles[si] = Tree
		clearAround(w, map[int]bool{si: true}, si)
		w.stumpAt[si] = w.tick + w.Rule("tree_days")*DayTicks
		for k := 0; k < 30*DayTicks; k++ {
			w.Tick()
		}
		if _, ok := w.stumpAt[si]; !ok {
			t.Fatal("a lonely stump is a tree after 30 days")
		}
	}

	// --- two lonely stumps side by side, due in the same tick, both stay stumps ---
	{
		w := NewWorld(4)
		w.Rules().Set("nature", 1)
		fullHands(w)
		s1, s2 := 5*w.size+5, 5*w.size+6
		w.tiles[s1], w.tiles[s2] = Tree, Tree
		clearAround(w, map[int]bool{s1: true, s2: true}, s1, s2)
		due := w.tick + 3*DayTicks
		w.stumpAt[s1], w.stumpAt[s2] = due, due
		for k := 0; k < 3*DayTicks+2; k++ {
			w.Tick()
		}
		if _, ok := w.stumpAt[s1]; !ok {
			t.Fatal("stump 1 of a lonely pair became a tree")
		}
		if _, ok := w.stumpAt[s2]; !ok {
			t.Fatal("stump 2 of a lonely pair became a tree")
		}
	}

	// --- a stump that grows back does not pull a lonely stump in, whichever
	// order the map walks them in: four pairs, each lonely stump 2 squares from
	// the regrowing one and 3 from the tree ---
	{
		w := NewWorld(6)
		w.Rules().Set("nature", 1)
		fullHands(w)
		keep := map[int]bool{}
		for p := 0; p < 4; p++ {
			x := 6 * p
			tr, a, b := 20*w.size+x, 21*w.size+x, 23*w.size+x
			w.tiles[tr], w.tiles[a], w.tiles[b] = Tree, Tree, Tree
			keep[tr], keep[a], keep[b] = true, true, true
			w.stumpAt[a], w.stumpAt[b] = w.tick+3*DayTicks, w.tick+3*DayTicks
		}
		clearAround(w, keep, 21*w.size+0, 23*w.size+0, 21*w.size+6, 23*w.size+6, 21*w.size+12, 23*w.size+12, 21*w.size+18, 23*w.size+18)
		for k := 0; k < 3*DayTicks+2; k++ {
			w.Tick()
		}
		for p := 0; p < 4; p++ {
			x := 6 * p
			if _, ok := w.stumpAt[21*w.size+x]; ok {
				t.Fatalf("pair %d: the stump beside the tree did not grow back", p)
			}
			if _, ok := w.stumpAt[23*w.size+x]; !ok {
				t.Fatalf("pair %d: the lonely stump was pulled in by the stump that grew back", p)
			}
		}
	}

	// --- with nature 0 a stump is back after stump_regrow_days, wherever it stands ---
	{
		w := NewWorld(5)
		if err := w.SetRule("nature", 0); err != nil { // the world before the nature rule (goal-8 M5)
			t.Fatal(err)
		}
		fullHands(w)
		si := 5*w.size + 5
		w.tiles[si] = Tree
		w.stumpAt[si] = w.tick + w.Rule("stump_regrow_days")*DayTicks
		for k := 0; k < w.Rule("stump_regrow_days")*DayTicks+2; k++ {
			w.Tick()
		}
		if _, ok := w.stumpAt[si]; ok {
			t.Fatal("with nature 0 the stump did not grow back after stump_regrow_days")
		}
	}

	// --- the same world played 5 times has the same hash ---
	{
		var first uint64
		for k := 0; k < 5; k++ {
			w := NewWorld(11)
			w.Rules().Set("nature", 1)
			fullHands(w)
			for i, at := range []int{5*w.size + 5, 5*w.size + 6, 20*w.size + 20, 21*w.size + 21} {
				w.tiles[at] = Tree
				w.stumpAt[at] = w.tick + (4+i%3)*DayTicks
			}
			w.tiles[6*w.size+5] = Tree // a standing tree beside the first two stumps
			// A stump that regrows sits 2 squares from a lonely due stump: the
			// lonely one must be decided on the pre-tick forest, or the hash
			// would depend on Go's map order.
			w.tiles[10*w.size+10] = Tree
			w.tiles[11*w.size+10], w.tiles[13*w.size+10] = Tree, Tree
			w.stumpAt[11*w.size+10] = w.tick + 4*DayTicks // beside that tree
			w.stumpAt[13*w.size+10] = w.tick + 4*DayTicks // 3 from the tree, 2 from the stump
			for j := 0; j < 1440; j++ {
				w.Tick()
			}
			h := w.StateHash()
			if k == 0 {
				first = h
			} else if h != first {
				t.Fatalf("play %d: state hash %016x, first play %016x", k, h, first)
			}
		}
	}
}
