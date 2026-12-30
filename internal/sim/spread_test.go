package sim

import "testing"

// The shift comes from the seed and the name alone: stable across
// worlds with the same seed, bounded by spread_max, most near the
// middle, and zero with the rule off.
func TestSpreadShiftDerivation(t *testing.T) {
	a, b := NewWorld(1), NewWorld(1)
	for i := range a.villagers {
		sa, sb := a.ShiftOf(i), b.ShiftOf(i)
		if sa != sb {
			t.Fatalf("villager %d shift %d in one world, %d in another", i, sa, sb)
		}
		if sa < -9 || sa > 9 {
			t.Fatalf("villager %d shift %d outside ±spread_max", i, sa)
		}
	}
	near := 0
	for i := range a.villagers {
		if abs(a.ShiftOf(i)) <= 4 {
			near++
		}
	}
	if near*2 < len(a.villagers) {
		t.Fatalf("only %d of %d shifts near the middle", near, len(a.villagers))
	}
	if err := a.SetRule("spread_day", 0); err != nil {
		t.Fatal(err)
	}
	for i := range a.villagers {
		if a.ShiftOf(i) != 0 || a.DayTrait(i) != "" {
			t.Fatalf("spread off: villager %d has shift %d, trait %q", i, a.ShiftOf(i), a.DayTrait(i))
		}
	}
}

// A child follows a parent it lives with: a parent in another house, or
// a dead parent, does not count. With no parent at home it follows a
// grown-up in its own house, and with nobody at home its own shift.
func TestSpreadChildFollowsParent(t *testing.T) {
	w := NewWorld(1)
	parent := &w.villagers[0]
	parent.Home = 3
	kid := Villager{Name: "Kidling", IsChild: true, Home: 3}
	kid.shift.Parents = [2]int{1, 0}
	w.villagers = append(w.villagers, kid)
	ki := len(w.villagers) - 1
	if got, want := w.ShiftOf(ki), w.spreadRaw(parent.Name); got != want {
		t.Fatalf("child shift %d, want its parent's %d", got, want)
	}
	// The parent moved out: the child follows the grown-up left at home.
	w.villagers[0].Home = 4
	other := &w.villagers[1]
	other.Home = 3
	if got, want := w.ShiftOf(ki), w.spreadRaw(other.Name); got != want {
		t.Fatalf("child shift %d after parent moved, want housemate's %d", got, want)
	}
	// The parent is dead and the house holds no grown-up: its own shift.
	w.villagers[0].Dead, other.Home = true, 4
	if got, want := w.ShiftOf(ki), w.spreadRaw("Kidling"); got != want {
		t.Fatalf("child shift %d with no grown-up at home, want its own %d", got, want)
	}
	// No house at all: its own shift, even though a parent lives.
	w.villagers[0].Dead, w.villagers[0].Home, w.villagers[ki].Home = false, -1, -1
	if got, want := w.ShiftOf(ki), w.spreadRaw("Kidling"); got != want {
		t.Fatalf("houseless child shift %d, want its own %d", got, want)
	}
	// The second parent at home counts when the first is not.
	w.villagers[0].Home, w.villagers[ki].Home = 5, 5
	second := &w.villagers[1]
	second.Home = 5
	w.villagers[ki].shift.Parents = [2]int{2, 1}
	if got, want := w.ShiftOf(ki), w.spreadRaw(second.Name); got != want {
		t.Fatalf("child shift %d, want second parent's %d", got, want)
	}
}

// Growing up ends the following: an adult uses its own name's shift.
func TestSpreadGrownUpUsesOwnShift(t *testing.T) {
	w := NewWorld(1)
	w.villagers[0].Home, w.villagers[1].Home = 3, 3
	kid := Villager{Name: "Kidling", IsChild: true, Home: 3}
	kid.shift.Parents = [2]int{1, 0}
	w.villagers = append(w.villagers, kid)
	ki := len(w.villagers) - 1
	if got := w.ShiftOf(ki); got != w.spreadRaw(w.villagers[0].Name) {
		t.Fatalf("child shift %d, want its parent's %d", got, w.spreadRaw(w.villagers[0].Name))
	}
	w.villagers[ki].IsChild = false
	if got, want := w.ShiftOf(ki), w.spreadRaw("Kidling"); got != want {
		t.Fatalf("grown-up shift %d, want its own %d", got, want)
	}
}

// The trait is the same at every hour of the day, including the school
// morning, when ShiftOf is 0 for a participant.
func TestSpreadTraitStableAllDay(t *testing.T) {
	w := schoolMorningWorld(t, 100)
	w.villagers[0].wasTeacher = true
	// Find a far-out grown-up to teach, so the window really would
	// have hidden its trait through ShiftOf.
	teacher := -1
	for i := range w.villagers {
		if !w.villagers[i].Dead && !w.villagers[i].IsChild && w.DayTrait(i) != "" {
			teacher = i
			break
		}
	}
	if teacher < 0 {
		t.Fatal("no far-out grown-up in the school world to test the trait on")
	}
	w.villagers[teacher].wasTeacher = true
	want := w.DayTrait(teacher)
	if want == "" {
		t.Fatal("chosen teacher has no trait")
	}
	for tod := 0; tod < DayTicks; tod++ {
		w.tick = tod
		if got := w.DayTrait(teacher); got != want {
			t.Fatalf("trait %q at %02d:00, want %q all day", got, tod/6, want)
		}
		if tod >= schoolWalkStart && tod < schoolMorningEnd && w.ShiftOf(teacher) != 0 {
			t.Fatalf("ShiftOf %d at %02d:00, want the common hour 0 for a participant", w.ShiftOf(teacher), tod/6)
		}
	}
}

// A quarrier still walking to a far rock at the evening hour keeps
// its job and its path with spread on: the evening choice would
// reset both, and a walk started late in the day never finishes.
func TestSpreadEveningKeepsWalk(t *testing.T) {
	w := NewWorld(4)
	v := &w.villagers[0]
	v.IsChild, v.Sleeping, v.Energy = false, false, 90
	v.shift.Do = "quarrier"
	v.path = [][2]int{{v.X + 1, v.Y}}
	w.tick = w.Rule("evening_at") + eveningStagger(w, 0)
	w.shiftTick(nil)
	if v.shift.Do != "quarrier" || v.shift.Need {
		t.Fatalf("evening hour reset a walking quarrier: Do=%q Need=%v", v.shift.Do, v.shift.Need)
	}
}

// Far-out people get a word in the panel; the middle gets none.
func TestSpreadTraits(t *testing.T) {
	w := NewWorld(1)
	seen := map[string]bool{}
	for i := range w.villagers {
		seen[w.DayTrait(i)] = true
	}
	if !seen["an early bird"] || !seen["a late riser"] {
		t.Fatalf("no early bird or late riser among %d founders: %v", len(w.villagers), seen)
	}
}
