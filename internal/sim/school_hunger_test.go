package sim

import "testing"

// sendFar puts villager i on a walk that it would not choose itself, however
// far it is (canMake).
func (w *World) sendFar(i, x, y int) bool {
	w.villagers[i].fights = true
	defer func() { w.villagers[i].fights = false }()
	return w.walkTo(i, x, y, "")
}

// hungerWorld is a prepared world (schoolHomeWorld, with hunger_per_tick
// restored to 1): villager 1 (an older child) stands 34-38 ticks from the
// storehouse, carrying nothing, on a long walk away from the store, with
// the given hunger. w.tick is 40 (daytime), so the day eat line is 60:
// hunger 50 would arrive at 89, hunger 40 at 74-78.
func hungerWorld(t *testing.T, hunger int) *World {
	return hungerWorldFor(t, 1, hunger)
}

// hungerWorldFor is hungerWorld for any villager index (villager 0 is
// a grown-up parent); the walk and hunger setup are the same.
func hungerWorldFor(t *testing.T, idx, hunger int) *World {
	t.Helper()
	w := schoolHomeWorld(t, 0, 1, 50)
	w.SetRule("hunger_per_tick", 1)
	v := &w.villagers[idx]
	v.Home, v.Hunger, v.Energy, v.Sleeping = -1, hunger, 100, false
	v.Carry, v.CarryFish = 0, 0
	placed := false
	for y := 0; y < w.size && !placed; y += 3 {
		for x := 0; x < w.size && !placed; x += 3 {
			v.X, v.Y = x, y
			d, ok := w.ticksToStore(idx)
			if !ok || d < 34 || d > 38 {
				continue
			}
			if !w.sendFar(idx, w.size-1-x, w.size-1-y) || len(v.path) < 30 {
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

// TestSchoolHungerGrownUpAt80TurnsRound — at night (the eat line is
// 85, so the ordinary hungry gate is out of the way) a grown-up
// whose hunger climbs to 80 on this tick turns round for a meal on
// a long walk: the grown-up floor is 80, not eat_relief.
func TestSchoolHungerGrownUpAt80TurnsRound(t *testing.T) {
	w := hungerWorldFor(t, 0, 79)
	w.tick = 140 // night; hunger climbs 79 -> 80 before shiftStep
	w.Tick()
	if w.villagers[0].shift.Goal != "meal" {
		t.Fatalf("a grown-up at hunger 80 far from the store has goal %q, want meal", w.villagers[0].shift.Goal)
	}
}

// TestSchoolHungerGrownUpAt79KeepsWalk — at night a grown-up whose
// hunger climbs only to 79, below the 80 floor, keeps its walk even
// though the store walk would project past the health line.
func TestSchoolHungerGrownUpAt79KeepsWalk(t *testing.T) {
	w := hungerWorldFor(t, 0, 78)
	w.tick = 140 // night; hunger climbs 78 -> 79 before shiftStep
	before := len(w.villagers[0].path)
	w.Tick()
	v := &w.villagers[0]
	if v.shift.Goal == "meal" {
		t.Fatal("a grown-up at hunger 79 turned round for a meal")
	}
	if len(v.path) != before-1 {
		t.Fatalf("the grown-up's path went %d -> %d, want one step along the old walk", before, len(v.path))
	}
}

// TestSchoolHungerAtDoorEatsBeforeNoonStoreWalk — a pupil starting at
// 62 reaches the door hungry enough to pass 90 on a store walk
// started at noon (seen live: Lzusu/Tsipu 91-98 after noon on day 180
// seed 1), but the noon projection alone keeps it at school until
// hunger is 88. Once the two counted hours are in, it must turn for
// a meal before noon, eat, and never pass hunger 90.
func TestSchoolHungerAtDoorEatsBeforeNoonStoreWalk(t *testing.T) {
	w := breakfastWorld(t, 62)
	sawMeal, sawEat, _, maxHunger := runMorning(w, 1, schoolMorningEnd-1)
	if !sawMeal || !sawEat {
		t.Fatalf("a pupil arriving hungry: meal %v ate %v", sawMeal, sawEat)
	}
	if maxHunger > HealthHungerAt {
		t.Fatalf("hunger reached %d, want never above %d", maxHunger, HealthHungerAt)
	}
	if w.villagers[1].atSchoolTicks < schoolMinTicks {
		t.Fatalf("door ticks %d, want at least %d: the counted morning must survive the meal", w.villagers[1].atSchoolTicks, schoolMinTicks)
	}
}

// TestSchoolHungerAtDoorMidMorningTurnsForMeal — a pupil standing on
// the school's door row at 10:40 with hunger 80 (a store walk from
// here plus the ticks to noon passes 90) turns for a meal at once,
// even with no counted door hours yet.
func TestSchoolHungerAtDoorMidMorningTurnsForMeal(t *testing.T) {
	w := breakfastWorld(t, 80)
	v := &w.villagers[1]
	v.X, v.Y, v.path = 21, 23, nil // school door row (school at 20,20)
	w.tick = 64
	if !w.schoolBreakfast(1) {
		t.Fatal("schoolBreakfast is false at the door at hunger 80, tick 64")
	}
	w.Tick()
	if w.villagers[1].shift.Goal != "meal" {
		t.Fatalf("at the door at hunger 80 the goal is %q, want meal", w.villagers[1].shift.Goal)
	}
}

// TestSchoolHungerWalkingThroughDoorTurnsForMeal — a pupil walking
// through the school's door row at hunger 80 turns for a meal: the
// walk gate must not be blinded by school-morning participation
// while the store-walk projection passes 90.
func TestSchoolHungerWalkingThroughDoorTurnsForMeal(t *testing.T) {
	w := breakfastWorld(t, 80)
	v := &w.villagers[1]
	v.X, v.Y = 21, 23 // school door row
	w.tick = 64
	if !w.sendFar(1, 21, 40) {
		t.Fatal("could not set a southward walk through the door row")
	}
	w.Tick()
	if w.villagers[1].shift.Goal != "meal" {
		t.Fatalf("walking through the door at hunger 80: goal is %q, want meal", w.villagers[1].shift.Goal)
	}
}

// TestSchoolHungerParticipantWalkTurnsForMeal — a pupil on a walk
// away from the school (not on the door row, so breakfast does not
// fire) whose store-walk projection passes 90 turns for a meal:
// the walk gate is not blinded by school-morning participation.
func TestSchoolHungerParticipantWalkTurnsForMeal(t *testing.T) {
	w := breakfastWorld(t, 80)
	v := &w.villagers[1]
	v.X, v.Y = 21, 35
	w.tick = 62
	if w.schoolBreakfast(1) {
		t.Fatal("schoolBreakfast fires off the door row; this test wants the walk gate")
	}
	if !w.sendFar(1, 21, 45) {
		t.Fatal("could not set a southward walk")
	}
	w.Tick()
	if w.villagers[1].shift.Goal != "meal" {
		t.Fatalf("participant on a walk at hunger 80: goal is %q, want meal", w.villagers[1].shift.Goal)
	}
}

// TestSchoolHungerSleepingAtDoorWakesForMeal — a pupil asleep at the
// school door wakes for a meal on the breakfast projection instead
// of sleeping on and climbing past 90 on the store walk.
func TestSchoolHungerSleepingAtDoorWakesForMeal(t *testing.T) {
	w := breakfastWorld(t, 76)
	v := &w.villagers[1]
	v.X, v.Y, v.Sleeping, v.Energy = 21, 23, true, 50
	v.atSchoolTicks = schoolMinTicks
	w.tick = 60 // 10:00
	w.Tick()
	v = &w.villagers[1]
	if v.Sleeping || v.shift.Goal != "meal" {
		t.Fatalf("asleep at the door with hunger 76 at 10:00: sleeping=%v goal %q, want awake on a meal", v.Sleeping, v.shift.Goal)
	}
}

// TestSchoolHungerSleeperWakesForStoreWalk — a sleeper whose hunger
// climbs to 85 beside the store (3-5 ticks away) wakes for a meal:
// the short walk lands before hunger 90, whereas sleeping on to
// wakeToEatAt and then walking there climbs past 90 (seen live:
// Lzusu slept to 92 before moving). Far sleepers stay asleep —
// waking them on the projection broke a town seed.
func TestSchoolHungerSleeperWakesForStoreWalk(t *testing.T) {
	w := hungerWorld(t, 84)
	v := &w.villagers[1]
	placed := false
	for y := 0; y < w.size && !placed; y++ {
		for x := 0; x < w.size && !placed; x++ {
			v.X, v.Y = x, y
			if d, ok := w.ticksToStore(1); ok && d >= 3 && d <= 5 {
				placed = true
			}
		}
	}
	if !placed {
		t.Fatal("no spot 3-5 ticks from the storehouse")
	}
	v.Sleeping, v.Energy, v.path = true, 50, nil
	w.Tick()
	v = &w.villagers[1]
	if v.Sleeping || v.shift.Goal != "meal" {
		t.Fatalf("sleeper at hunger 85 beside the store: sleeping=%v goal %q, want awake on a meal", v.Sleeping, v.shift.Goal)
	}
}

// TestSchoolHungerArchiveWriterTurnsForMeal — a grown-up writing at the
// archive's door, far from the store, climbs past hunger 90 while the
// book takes writing_work ticks unless the archive exemption yields to
// the store-arrival projection (seen live: Vpisi 91-97 beside a full
// store). The meal comes first; the book resumes afterwards.
func TestSchoolHungerArchiveWriterTurnsForMeal(t *testing.T) {
	w := schoolHomeWorld(t, 0, 1, 50)
	w.SetRule("hunger_per_tick", 1)
	v := &w.villagers[0]
	v.Home, v.Energy, v.Sleeping = -1, 100, false
	v.Carry, v.CarryFish = 0, 0
	placed := false
	for y := 3; y < w.size && !placed; y++ {
		for x := 0; x < w.size && !placed; x++ {
			v.X, v.Y = x, y
			// d=5 exactly: hunger climbs to 84 before shiftStep, so
			// 84+5 = 89 fires the projection and arrival is 90.
			if d, ok := w.ticksToStore(0); ok && d == 5 {
				placed = true
			}
		}
	}
	if !placed {
		t.Fatal("no spot exactly 5 ticks from the storehouse with room above")
	}
	bi := len(w.buildings)
	w.buildings = append(w.buildings, Building{Kind: "archive", X: v.X, Y: v.Y - 2, Done: true, Work: 30})
	v.Hunger, v.CanWrite = 83, true // climbs to 84 before shiftStep
	v.person.Work[0] = 600          // farmer, level 2: knows it well
	v.shift.Do, v.shift.Goal = "farmer", "archive"
	v.workKind, v.workTile, v.bookWork, v.bookSubject = "write", bi, 10, "farmer"
	if !w.atArchiveNow(0) {
		t.Fatal("the writer does not stand at the archive's door")
	}
	w.tick = 40 // daytime, so the night sleep branch is out of the way
	w.Tick()
	if w.villagers[0].shift.Goal != "meal" {
		t.Fatalf("a writer at hunger 84 beside the store: goal %q, want meal", w.villagers[0].shift.Goal)
	}
	maxHunger, ate := 0, false
	for range 80 {
		w.Tick()
		v := &w.villagers[0]
		maxHunger = max(maxHunger, v.Hunger)
		if v.Action == "eat" {
			ate = true
		}
	}
	if !ate {
		t.Fatal("the interrupted writer never ate")
	}
	if maxHunger > HealthHungerAt {
		t.Fatalf("hunger reached %d, want never above %d", maxHunger, HealthHungerAt)
	}
}

// TestSchoolHungerSchoolWalkTurnsForMeal — a pupil on the walk to the
// school's door whose store-arrival projection passes 90 turns for a
// meal instead of walking on to school and climbing past 90 afterwards.
func TestSchoolHungerSchoolWalkTurnsForMeal(t *testing.T) {
	w := breakfastWorld(t, 80)
	v := &w.villagers[1]
	v.X, v.Y = 21, 35
	w.tick = 62
	if !w.walkTo(1, 21, 23, "school") {
		t.Fatal("could not set a walk to the school's door")
	}
	w.Tick()
	if w.villagers[1].shift.Goal != "meal" {
		t.Fatalf("on the school walk at hunger 80: goal %q, want meal", w.villagers[1].shift.Goal)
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
