package sim

import (
	"strings"
	"testing"
)

// breakfastWorld is a school world with hunger_per_tick 1 (the home world
// sets it to 0): a school at (20,20) and a house at (26,30) whose door row
// is y=32, near both the storehouse at (29,28) and the school. Pupil 1
// stands at its home's door with the given hunger and nobody carries food,
// so a meal must come from the storehouse. w.tick is 35, so the first
// Tick() is 06:00.
func breakfastWorld(t *testing.T, hunger int) *World {
	t.Helper()
	w := schoolHomeWorld(t, 0, 1, 50)
	w.SetRule("hunger_per_tick", 1)
	w.buildings = append(w.buildings, Building{Kind: "school", X: 20, Y: 20, Done: true})
	home := len(w.buildings)
	w.buildings = append(w.buildings, Building{Kind: "house", X: 26, Y: 30, Done: true})
	v := &w.villagers[1]
	v.X, v.Y, v.Home = 27, 32, home
	v.Energy, v.Hunger = 100, hunger
	for i := range w.villagers {
		w.villagers[i].Carry, w.villagers[i].CarryFish = 0, 0
	}
	w.tick = 35
	return w
}

// runMorning ticks w until the given tick of the day, reporting for i
// whether it went for a meal, ate, and how many ticks it then stood at
// the school's door, and the worst hunger it saw.
func runMorning(w *World, i, until int) (sawMeal, sawEat bool, doorTicks, maxHunger int) {
	for w.tick < until {
		w.Tick()
		v := &w.villagers[i]
		if v.shift.Goal == "meal" {
			sawMeal = true
		}
		if v.Action == "eat" {
			sawEat = true
		}
		if sawEat && w.atSchoolNow(i) {
			doorTicks++
		}
		maxHunger = max(maxHunger, v.Hunger)
	}
	return sawMeal, sawEat, doorTicks, maxHunger
}

func TestSchoolBreakfastPupilEatsThenSchool(t *testing.T) {
	w := breakfastWorld(t, 80)
	sawMeal, sawEat, doorTicks, maxHunger := runMorning(w, 1, schoolMorningEnd-1)
	if !sawMeal {
		t.Fatal("a pupil with hunger 80 at 06:00 never went for a meal")
	}
	if !sawEat {
		t.Fatal("a pupil with hunger 80 at 06:00 never ate")
	}
	if doorTicks < 12 {
		t.Fatalf("the pupil stood at the school's door for %d ticks after eating, want at least 12", doorTicks)
	}
	if maxHunger > HealthHungerAt {
		t.Fatalf("the pupil's hunger reached %d, want never above %d", maxHunger, HealthHungerAt)
	}
}

func TestSchoolBreakfastNotHungryGoesStraightToSchool(t *testing.T) {
	// Hunger 30 reaches only 66 by noon and 81 on a store walk from
	// the door, so no meal is ever needed. (Hunger 40 needs one once
	// the counted hours are in: noon plus the store walk passes 90.)
	w := breakfastWorld(t, 30)
	sawMeal, sawEat, _, _ := runMorning(w, 1, schoolMorningEnd-1)
	if sawMeal || sawEat {
		t.Fatal("a pupil with hunger 30 at 06:00 went for a meal instead of school")
	}
	if !w.atSchoolNow(1) || w.villagers[1].Action != "school" {
		t.Fatalf("a pupil with hunger 30 at 06:00 is at (%d,%d) doing %q, want at the school's door", w.villagers[1].X, w.villagers[1].Y, w.villagers[1].Action)
	}
}

func TestSchoolBreakfastTeacherEatsThenTeaches(t *testing.T) {
	w := breakfastWorld(t, 80)
	teacherName := w.villagers[0].Name
	w.SetBrain(chooseFunc(func(v ChoiceView) Choice {
		if v.Name == teacherName && v.Slot == "morning" {
			return Choice{Do: "teacher"}
		}
		return Choice{Do: "none"}
	}))
	v := &w.villagers[0]
	v.X, v.Y, v.Home = 27, 32, 2 // the house breakfastWorld added
	v.Energy, v.Hunger = 100, 80
	sawMeal, sawEat, doorTicks, maxHunger := runMorning(w, 0, schoolMorningEnd-1)
	if !sawMeal || !sawEat {
		t.Fatalf("the teacher with hunger 80 at 06:00: meal %v, ate %v", sawMeal, sawEat)
	}
	if doorTicks < 12 {
		t.Fatalf("the teacher stood at the school's door for %d ticks after eating, want at least 12", doorTicks)
	}
	if maxHunger > HealthHungerAt {
		t.Fatalf("the teacher's hunger reached %d, want never above %d", maxHunger, HealthHungerAt)
	}
	if w.villagers[0].Action != "teach" {
		t.Fatalf("the teacher at 10:59 is %q, want teach", w.villagers[0].Action)
	}
}

func TestSchoolBreakfastClosedSchoolAtReliefEats(t *testing.T) {
	// School closed (under two days of food): a participant whose hunger
	// has reached eat_relief and would pass 90 before noon is sent for a
	// meal at eat_relief — not kept at the school's door nor idling until
	// the day's eat line (60) — and the meal walk is kept until eaten
	// (shiftStep protects a "meal" goal from the morning drop and from a
	// re-plan, and with the school closed it drops nothing). Hunger 55 at
	// 06:00 reaches 91 by noon; the walk to the storehouse is short, so
	// the tell is when the meal walk starts: at eat_relief, not at 60.
	w := breakfastWorld(t, 55)
	w.village.Food = 100
	if w.schoolOpen() {
		t.Fatal("the school is open with under two days of food in store")
	}
	sawMeal, sawEat, mealHunger, maxHunger := false, false, 0, 0
	for w.tick < schoolMorningEnd-1 {
		w.Tick()
		v := &w.villagers[1]
		if v.Action == "eat" {
			sawEat = true
		}
		if v.shift.Goal == "meal" && !sawMeal {
			sawMeal, mealHunger = true, v.Hunger
		}
		maxHunger = max(maxHunger, v.Hunger)
	}
	if !sawMeal {
		t.Fatal("a pupil with hunger 55 at 06:00 and a short reserve never went for a meal")
	}
	if mealHunger >= eatAtDay {
		t.Fatalf("the pupil went for a meal at hunger %d, want sent at eat_relief before the day's eat line %d", mealHunger, eatAtDay)
	}
	if !sawEat {
		t.Fatal("a pupil with hunger 55 at 06:00 and a short reserve never ate")
	}
	if maxHunger > HealthHungerAt {
		t.Fatalf("the pupil's hunger reached %d, want never above %d", maxHunger, HealthHungerAt)
	}
}

func TestSchoolBreakfastWhenSchoolClosedStillEats(t *testing.T) {
	// Under two days of food: schoolOpen is false, but a hungry child
	// still finds its meal instead of freezing all morning.
	w := breakfastWorld(t, 80)
	w.village.Food = 100
	if w.schoolOpen() {
		t.Fatal("the school is open with under two days of food in store")
	}
	sawMeal, sawEat, _, _ := runMorning(w, 1, 55)
	if !sawMeal || !sawEat {
		t.Fatalf("with a short reserve a hungry child: meal %v, ate %v", sawMeal, sawEat)
	}

	// A building burning: the same.
	w = breakfastWorld(t, 80)
	w.buildings[2].Burn = 1 // the house
	w.fire = &Fire{Kind: "house", X: 26, Y: 30}
	if w.schoolOpen() {
		t.Fatal("the school is open while a building burns")
	}
	sawMeal, sawEat, _, _ = runMorning(w, 1, 55)
	if !sawMeal || !sawEat {
		t.Fatalf("while a building burns a hungry child: meal %v, ate %v", sawMeal, sawEat)
	}
}

func TestSchoolBreakfastEmptyStoreNoBerriesDoesNotStuck(t *testing.T) {
	w := breakfastWorld(t, 80)
	w.village.Food, w.village.Fish = 0, 0
	w.SetRule("berry_regrow_ticks", 144) // no berry regrows in the 20 ticks below
	for i := range w.bushes {
		w.bushes[i].Berries = 0
	}
	for range 20 {
		w.Tick()
	}
	v := &w.villagers[1]
	if v.Dead {
		t.Fatal("a hungry child with an empty store and no berries died")
	}
	if v.Sleeping {
		t.Fatal("a hungry child with an empty store and no berries went to sleep")
	}
	if v.shift.Goal == "meal" {
		t.Fatal("a hungry child with an empty store and no berries is stuck on a meal walk")
	}
}

func TestSchoolBreakfastSaveOnWalkLoadsAndMatches(t *testing.T) {
	w := breakfastWorld(t, 80)
	w.Tick() // 06:00: the walk to the meal begins
	if w.villagers[1].shift.Goal != "meal" {
		t.Fatalf("at 06:00 the pupil's goal is %q, want meal", w.villagers[1].shift.Goal)
	}
	doc := w.Snapshot()
	loaded, err := LoadSave(doc)
	if err != nil {
		t.Fatalf("LoadSave: %v", err)
	}
	if loaded.villagers[1].shift.Goal != "meal" {
		t.Fatalf("the loaded pupil's goal is %q, want meal", loaded.villagers[1].shift.Goal)
	}
	loaded.SetBrain(always("none"))
	for range 30 {
		w.Tick()
		loaded.Tick()
	}
	if loaded.StateHash() != w.StateHash() {
		t.Fatal("a world loaded on the walk to the meal does not go on to the same state")
	}
}

func TestSchoolBreakfastPredicate(t *testing.T) {
	w := breakfastWorld(t, 54)
	w.tick = 36
	if w.schoolBreakfast(1) {
		t.Fatal("hunger 54 at 06:00 reaches only 90 by noon: no breakfast")
	}
	w.villagers[1].Hunger = 55
	if !w.schoolBreakfast(1) {
		t.Fatal("hunger 55 at 06:00 passes 90 by noon: breakfast")
	}
	w.villagers[1].Hunger = 62
	w.tick = 40
	if !w.schoolBreakfast(1) {
		t.Fatal("hunger 62 at 06:40 still passes 90 by noon: breakfast")
	}
	w.villagers[1].Hunger = 30
	if w.schoolBreakfast(1) {
		t.Fatal("after a meal hunger 30 is no breakfast")
	}
}

func TestSchoolBreakfastFocusNamesStorehouse(t *testing.T) {
	w := breakfastWorld(t, 62)
	w.tick = 40 // 62 + 32 ticks to noon = 94: a breakfast
	w.shiftStep(1)
	if w.villagers[1].shift.Goal != "meal" {
		t.Fatalf("the pupil's goal is %q, want meal", w.villagers[1].shift.Goal)
	}
	f := w.Focus(1)
	if !strings.HasPrefix(f.Full, "hungry (62): walking to the storehouse, ") {
		t.Fatalf("focus full = %q, want hungry (62): walking to the storehouse, N food there", f.Full)
	}
	if f.Short != "hungry (62)" {
		t.Fatalf("focus short = %q, want hungry (62)", f.Short)
	}
}
