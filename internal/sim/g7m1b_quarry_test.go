package sim

// g7m1b_quarry_test.go — goal-7 M1b (GOAL.md "Quarry pit", PLAN M1b): the
// 2x2 quarry pit with a door joins the building specs and costs only wood (a
// wooden camp with no stone at all can site one), the quarry action works at
// it from its door more slowly than a loose rock and it never runs out, and a
// village without a model uses loose rocks first and builds one when the rocks
// it can reach are nearly used up. Prepared worlds only (stub, no model).

import "testing"

// countTicksTo decides "quarry" until the carry holds one stone, at most max
// times, and returns the ticks it took (0 when never).
func countTicksTo(w *World, max int) int {
	for k := 1; k <= max; k++ {
		if !decide(w, "quarry") {
			return 0
		}
		if w.villagers[0].CarryStone > 0 {
			return k
		}
	}
	return 0
}

// findRock returns a rock tile and a passable tile next to it, -1/-1 when the
// world has none.
func findRock(w *World) (int, int) {
	for i := range w.rockAt {
		if a := adjTile(w, i); a >= 0 {
			return i, a
		}
	}
	return -1, -1
}

// placePit adds a done quarry pit whose south-side door covers tile i.
func placePit(w *World, i int) Building {
	x, y := i%w.size, i/w.size
	b := Building{Kind: "quarry_pit", X: x, Y: y - 2, Done: true}
	w.buildings = append(w.buildings, b)
	return b
}

func TestG7M1bQuarryPit(t *testing.T) {
	// --- the spec: 2x2 with a door, wood only, buildable from the wooden camp ---
	w := NewWorld(1)
	wood, stone, work, ok := BuildingSpec("quarry_pit")
	if !ok {
		t.Fatal("buildingSpecs carries no quarry pit (GOAL 'Quarry pit': a building of 2x2 squares with a door)")
	}
	if wood <= 0 || stone != 0 || work <= 0 {
		t.Fatalf("the quarry pit costs wood %d stone %d work %d — want wood only and positive work (GOAL: costs only wood)", wood, stone, work)
	}
	if fw, fh, _ := BuildingSpan("quarry_pit"); fw != 2 || fh != 2 {
		t.Fatalf("the quarry pit is %dx%d, want 2x2", fw, fh)
	}
	if !w.allowed("quarry_pit") {
		t.Fatal("a wooden camp cannot build a quarry pit (GOAL: buildable from the wooden camp on)")
	}
	w.village.Stone = 0
	w.village.Wood = wood
	x, y := w.firstBuildTile("quarry_pit")
	if x < 0 {
		t.Fatal("a wooden camp with no stone at all cannot site a quarry pit")
	}
	if r := w.proposeReason("quarry_pit", x, y); r != "" {
		t.Fatalf("the quarry pit site is refused with no stone in store: %s", r)
	}

	// --- the pit digs from its door, slower than a loose rock, and never runs out ---
	w2 := NewWorld(1)
	rock, rockStand := findRock(w2)
	if rock < 0 {
		t.Fatal("seed-1 world has no rock tile")
	}
	v := stand(w2, rockStand)
	v.Carry, v.CarryWood, v.CarryStone, v.CarryFish = 0, 0, 0, 0
	rockTicks := countTicksTo(w2, 50)
	if rockTicks != w2.Rule("quarry_work") {
		t.Fatalf("a loose rock gives 1 stone in %d ticks, want quarry_work %d (GOAL goal-4 'Stone')", rockTicks, w2.Rule("quarry_work"))
	}
	// a door tile with no rock next to it, and clear rows above for the pit
	door := -1
	for i := range w2.tiles {
		dx, dy := i%w2.size, i/w2.size
		if dx < 1 || dy < 2 || dx >= w2.size-1 || w2.adjacentRock(i) >= 0 || !w2.passable(dx, dy) {
			continue
		}
		clear := true
		for _, j := range []int{(dy-1)*w2.size + dx, (dy-1)*w2.size + dx + 1, (dy-2)*w2.size + dx, (dy-2)*w2.size + dx + 1} {
			if _, rk := w2.rockAt[j]; rk || !w2.passable(j%w2.size, j/w2.size) {
				clear = false
			}
		}
		if clear {
			door = i
			break
		}
	}
	if door < 0 {
		t.Fatal("seed-1 world has no rock-free door spot for a pit")
	}
	pit := placePit(w2, door)
	rocksBefore := len(w2.rockAt)
	v = stand(w2, door)
	v.Carry, v.CarryWood, v.CarryStone, v.CarryFish = 0, 0, 0, 0
	pitTicks := countTicksTo(w2, 50)
	if pitTicks <= rockTicks {
		t.Fatalf("the pit gives 1 stone in %d ticks, slower than the loose rock's %d required (GOAL: gives stone more slowly than a loose rock)", pitTicks, rockTicks)
	}
	if !pit.Done || pit.Kind != "quarry_pit" || len(w2.buildings) == 0 {
		t.Fatal("the pit vanished")
	}
	// never runs out: three stones and the pit still stands, the rocks untouched
	for w2.villagers[0].CarryStone < 3 {
		if !decide(w2, "quarry") {
			t.Fatal("the pit refused to dig while it stands (GOAL: it never runs out)")
		}
	}
	if w2.villagers[0].CarryStone < 3 {
		t.Fatalf("after the pit's cycle the carry holds %d stone, want 3", w2.villagers[0].CarryStone)
	}
	if !w2.buildings[len(w2.buildings)-1].Done {
		t.Fatal("the quarry pit ran out (GOAL: it never runs out)")
	}
	if len(w2.rockAt) != rocksBefore {
		t.Fatalf("the pit's digging spent %d rocks, want 0 (a rock tile is a loose rock)", rocksBefore-len(w2.rockAt))
	}
	// loose rocks first: with a rock next to the door, the rock is what pays
	w3 := NewWorld(1)
	_, rockStand = findRock(w3)
	pit = placePit(w3, rockStand) // the pit's door covers the rock-adjacent tile
	v = stand(w3, rockStand)
	v.Carry, v.CarryWood, v.CarryStone, v.CarryFish = 0, 0, 0, 0
	// the stand tile may touch more than one rock (map order varies), so the
	// check is the rock stone in total: the first stone must come out of it.
	total := 0
	for _, n := range w3.rockAt {
		total += n
	}
	if n := countTicksTo(w3, 50); n != rockTicks {
		t.Fatalf("with a rock beside the pit door the first stone came in %d ticks, want the rock's %d (GOAL: uses loose rocks first)", n, rockTicks)
	}
	after := 0
	for _, n := range w3.rockAt {
		after += n
	}
	if after == total {
		t.Fatalf("the %d-tick stone did not come from the rocks (total %d, was %d)", rockTicks, after, total)
	}

	// --- a model-less village: rocks first, a pit when they are nearly used up ---
	w4 := NewWorld(1)
	if got := w4.lacks(); got == "quarry_pit" {
		t.Fatal("a village with rocks to use wants a quarry pit (GOAL: uses loose rocks first)")
	}
	kept := 0
	for i := range w4.rockAt {
		if kept < 10 { // one rock's stone left: the rocks are nearly used up
			kept += w4.rockAt[i]
			continue
		}
		delete(w4.rockAt, i)
	}
	if got := w4.lacks(); got != "quarry_pit" {
		t.Fatalf("with the rocks nearly used up the village wants %q, want the quarry pit (GOAL 'Quarry pit')", got)
	}
	w4.village.Wood = 50
	w4.village.Stone = 0
	until(t, w4, 20, "a quarry pit site", func() bool {
		for i := 0; i < 2; i++ {
			w4.villagers[i].shift.Do = "builder" // no model: the jobs engine proposes it
		}
		for _, b := range w4.buildings {
			if b.Kind == "quarry_pit" {
				return true
			}
		}
		return false
	})
}
