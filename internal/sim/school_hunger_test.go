package sim

import "testing"

// hungerWorld is a prepared world (schoolHomeWorld, with hunger_per_tick
// restored to 1): villager 1 (an older child) stands 34-38 ticks from the storehouse,
// carrying nothing, on a long walk away from the store, with the given
// hunger. w.tick is 40 (daytime), so the day eat line is 60: hunger
// 50 would arrive at 89, hunger 40 at 74-78.
func hungerWorld(t *testing.T, hunger int) *World {
	t.Helper()
	w := schoolHomeWorld(t, 0, 1, 50)
	w.SetRule("hunger_per_tick", 1)
	v := &w.villagers[1]
	v.Home, v.Hunger, v.Energy, v.Sleeping = -1, hunger, 100, false
	v.Carry, v.CarryFish = 0, 0
	placed := false
	for y := 0; y < w.size && !placed; y += 3 {
		for x := 0; x < w.size && !placed; x += 3 {
			v.X, v.Y = x, y
			d, ok := w.ticksToStore(1)
			if !ok || d < 34 || d > 38 {
				continue
			}
			if !w.walkTo(1, w.size-1-x, w.size-1-y, "") || len(v.path) < 30 {
				v.path = nil
				continue
			}
			placed = true
		}
	}
	if !placed {
		t.Fatal("no spot 34-38 ticks from the storehouse with a long walk on")
	}
	w.tick = 40
	return w
}

// TestSchoolHungerRoutineWalkInterrupted — a routine villager below the
// day's eat line (60) but far enough from a full store that the walk
// would arrive above hunger 90 turns round for a meal at once, instead
// of keeping walking empty-handed. Before the fix it walked on past 90.
func TestSchoolHungerRoutineWalkInterrupted(t *testing.T) {
	w := hungerWorld(t, 50)
	w.Tick()
	if w.villagers[1].shift.Goal != "meal" {
		t.Fatalf("at hunger 50 far from the store the goal is %q, want meal", w.villagers[1].shift.Goal)
	}
	maxHunger, ate := 0, false
	for range 80 {
		w.Tick()
		v := &w.villagers[1]
		maxHunger = max(maxHunger, v.Hunger)
		if v.Action == "eat" {
			ate = true
		}
	}
	if !ate {
		t.Fatal("the interrupted villager never ate")
	}
	if maxHunger > HealthHungerAt {
		t.Fatalf("hunger reached %d, want never above %d", maxHunger, HealthHungerAt)
	}
}

// TestSchoolHungerWellFedWalkKeepsGoing — hunger below eat_relief is
// left alone even on a long walk: the projection only fires at or
// above a relief, so a well-fed villager keeps its walk.
func TestSchoolHungerWellFedWalkKeepsGoing(t *testing.T) {
	w := hungerWorld(t, 40)
	before := len(w.villagers[1].path)
	w.Tick()
	v := &w.villagers[1]
	if v.shift.Goal == "meal" {
		t.Fatal("a well-fed villager (hunger 40) turned round for a meal")
	}
	if len(v.path) != before-1 {
		t.Fatalf("the well-fed villager's path went %d -> %d, want one step along the old walk", before, len(v.path))
	}
}
