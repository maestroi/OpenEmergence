package sim

import "testing"

// TestNaturePlanting is goal-8 M2: woodcutters plant trees. With natureOn()
// and fewer than plant_below% of all tree squares standing, a woodcutter with
// a stump without a sapling beside it works plant_work ticks on it (the new
// plant_tree action, progress in that square's treeWork); the square then is a
// sapling, and stumpAt makes it a tree in sapling_days, with or without trees
// near. Planting needs nothing in hand and works with full hands; with no tree
// to reach the woodcutter walks to the nearest stump without a sapling. A
// sapling cannot be felled. The saplings set rides the save (omitempty) and
// the state hash (hashNature, only with the rule on).

// plantWorld is a world with nature on and an empty grass map, so the forest
// fraction and the stumps are exactly what the leg puts there.
func plantWorld(seed int64) *World {
	w := NewWorld(seed)
	if err := w.Rules().Set("nature", 1); err != nil {
		panic(err)
	}
	for i := range w.tiles {
		w.tiles[i] = Grass
	}
	return w
}

// stumpOnlyWorld is a world with nature on whose every tree square is a stump
// due 30 days out — a map of only stumps (GOAL outcome 6), on the seed
// landscape so the village lives as it does anywhere.
func stumpOnlyWorld(seed int64) *World {
	w := NewWorld(seed)
	if err := w.Rules().Set("nature", 1); err != nil {
		panic(err)
	}
	for i, t := range w.tiles {
		if t == Tree {
			w.stumpAt[i] = w.tick + 30*DayTicks
		}
	}
	w.village.Wood = 0 // the store starts with wood; the village must earn it back
	return w
}

func TestNaturePlanting(t *testing.T) {
	// --- below plant_below a felled tree is followed by a sapling, and that
	// by a tree; the sapling cannot be felled; planting works with full hands ---
	{
		w := plantWorld(21)
		ti := 10*w.size + 10
		w.tiles[ti], w.tiles[ti+1], w.tiles[ti+2] = Tree, Tree, Tree
		w.villagers[0].X, w.villagers[0].Y = 10, 11 // beside (10,10)
		for k := 0; k < w.Rule("chop_work"); k++ {
			if !w.execute(0, Decision{Action: "chop"}) {
				t.Fatalf("chop %d refused", k)
			}
		}
		if _, ok := w.stumpAt[ti]; !ok {
			t.Fatal("the chop left no stump")
		}
		// 2 of 3 tree squares stand: 66% < 70% — and full hands: planting
		// needs nothing in hand.
		fullHands(w)
		for k := 0; k < w.Rule("plant_work"); k++ {
			if act := w.cut(0, true, 2); act != "plant_tree" {
				t.Fatalf("cut %d: action %q, want plant_tree", k, act)
			}
		}
		if _, ok := w.saplings[ti]; !ok {
			t.Fatal("no sapling after plant_work ticks on the stump")
		}
		if got := w.stumpAt[ti]; got != w.tick+w.Rule("sapling_days")*DayTicks {
			t.Fatalf("the sapling is due at %d, want %d", got, w.tick+w.Rule("sapling_days")*DayTicks)
		}
		// a sapling cannot be felled: with the other trees gone, chop refuses
		w.tiles[ti+1], w.tiles[ti+2] = Grass, Grass
		w.villagers[0].CarryWood = 0
		if w.execute(0, Decision{Action: "chop"}) {
			t.Fatal("a sapling was felled")
		}
		// the sapling is a tree in sapling_days, with or without trees near
		for k := 0; k < w.Rule("sapling_days")*DayTicks+2; k++ {
			w.Tick()
		}
		if _, ok := w.stumpAt[ti]; ok {
			t.Fatal("the sapling is still a stump after sapling_days")
		}
		if w.tiles[ti] != Tree {
			t.Fatalf("the sapling square is not a tree tile (now %d)", w.tiles[ti])
		}
		if len(w.saplings) != 0 {
			t.Fatalf("the sapling set still holds %d tiles", len(w.saplings))
		}
	}

	// --- above plant_below nobody plants ---
	{
		w := plantWorld(22)
		ti := 10*w.size + 10
		for x := 10; x < 20; x++ {
			w.tiles[10*w.size+x] = Tree // ten trees, x=10..19
		}
		w.villagers[0].X, w.villagers[0].Y = 10, 11
		for k := 0; k < w.Rule("chop_work"); k++ {
			w.execute(0, Decision{Action: "chop"})
		}
		// 9 of 10 stand: 90% >= 70% — not thin
		fullHands(w)
		for k := 0; k < 10; k++ {
			w.cut(0, true, 2)
		}
		if len(w.saplings) != 0 {
			t.Fatalf("above plant_below somebody planted %d saplings", len(w.saplings))
		}
		if n := w.treeWork[ti]; n != 0 {
			t.Fatalf("above plant_below the stump banked %d plant ticks", n)
		}
	}

	// --- a prepared map of only stumps has standing trees and wood in store
	// within 15 days ---
	{
		w := stumpOnlyWorld(31)
		w.SetBrain(always("woodcutter")) // the job comes from a choice
		for k := 0; k < 15*DayTicks; k++ {
			w.Tick()
		}
		standing := 0
		for i, tl := range w.tiles {
			if tl == Tree && !w.isStump(i) {
				standing++
			}
		}
		if standing == 0 {
			t.Fatal("a map of only stumps has no standing tree after 15 days")
		}
		if w.village.Wood <= 0 {
			t.Fatalf("a map of only stumps has %d wood in store after 15 days", w.village.Wood)
		}
	}

	// --- saved in the middle of planting and with saplings, it goes on
	// exactly the same ---
	{
		w := stumpOnlyWorld(33)
		w.SetBrain(always("woodcutter"))
		mid := false
		for k := 0; k < 15*DayTicks && !mid; k++ {
			w.Tick()
			if len(w.saplings) == 0 {
				continue
			}
			for i := range w.treeWork { // treeWork on a stump is planting work
				if w.isStump(i) && !w.saplings[i] {
					mid = true
					break
				}
			}
		}
		if !mid {
			t.Fatal("the world never had a sapling and planting work in flight")
		}
		doc := w.Snapshot()
		w2, err := LoadSave(doc)
		if err != nil {
			t.Fatalf("LoadSave: %v", err)
		}
		w2.SetBrain(always("woodcutter"))
		for k := 0; k < 300; k++ {
			w.Tick()
			w2.Tick()
		}
		if w.StateHash() != w2.StateHash() {
			t.Fatal("the loaded world went another way")
		}
	}

	// --- with the rule switched off halfway the saplings still become trees
	// and nobody plants new ones ---
	{
		w := stumpOnlyWorld(35)
		w.SetBrain(always("woodcutter"))
		for k := 0; k < 15*DayTicks && len(w.saplings) == 0; k++ {
			w.Tick()
		}
		if len(w.saplings) == 0 {
			t.Fatal("no sapling was planted before the rule went off")
		}
		before := map[int]bool{}
		for i := range w.saplings {
			before[i] = true
		}
		if err := w.Rules().Set("nature", 0); err != nil {
			t.Fatal(err)
		}
		for k := 0; k < w.Rule("sapling_days")*DayTicks+2; k++ {
			w.Tick()
		}
		for i := range before {
			if _, ok := w.stumpAt[i]; ok {
				t.Fatal("a sapling is still a stump after the rule went off")
			}
			if w.tiles[i] != Tree {
				t.Fatal("a sapling did not become a tree after the rule went off")
			}
		}
		for i := range w.saplings {
			if !before[i] {
				t.Fatal("a new sapling was planted after the rule went off")
			}
		}
	}
}
