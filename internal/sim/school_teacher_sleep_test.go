package sim

import "testing"

// schoolTeacherHomeWorld is the teacher's twin of schoolPupilHomeWorld:
// teacher 0 stands at (30,30), a school at (20,20) and a house at
// (40,30) that is its home. Its door is (40,32).
func schoolTeacherHomeWorld(t *testing.T) *World {
	t.Helper()
	w := schoolHomeWorld(t, 0, 1, 50)
	w.buildings = append(w.buildings, Building{Kind: "school", X: 20, Y: 20, Done: true})
	home := len(w.buildings)
	w.buildings = append(w.buildings, Building{Kind: "house", X: 40, Y: 30, Done: true})
	v := &w.villagers[0]
	v.X, v.Y = 30, 30
	v.Home = home
	v.Energy, v.Hunger = 100, 0
	v.wasTeacher = true
	return w
}

// TestSchoolTeacherSleepsAtHomeNightfall — at 22:00 the teacher walks
// to its own door, not to the school.
func TestSchoolTeacherSleepsAtHomeNightfall(t *testing.T) {
	w := schoolTeacherHomeWorld(t)
	w.tick = 132 // 22:00, night
	w.shiftStep(0)
	v := &w.villagers[0]
	if v.Sleeping {
		t.Fatal("the teacher met nightfall away from home and slept where it stood")
	}
	if len(v.path) == 0 {
		t.Fatal("the teacher at nightfall did not walk anywhere")
	}
	if v.shift.TX != 40 || v.shift.TY != 32 {
		t.Fatalf("the teacher at nightfall walks to (%d,%d), want its home's door (40,32)", v.shift.TX, v.shift.TY)
	}
	if v.shift.Goal == "school" {
		t.Fatal("the teacher at nightfall walks to the school instead of home")
	}
}

// TestSchoolTeacherSleepsAtHomeRisesFromSchoolDoor — asleep and rested
// at the school door at 02:40, the teacher rises and walks home.
func TestSchoolTeacherSleepsAtHomeRisesFromSchoolDoor(t *testing.T) {
	w := schoolTeacherHomeWorld(t)
	w.villagers[0].X, w.villagers[0].Y = 20, 23 // the school's door
	w.villagers[0].Sleeping, w.villagers[0].Action = true, "sleep"
	w.villagers[0].Energy = 80
	w.tick = 16 // 02:40
	w.shiftStep(0)
	if w.villagers[0].Sleeping {
		t.Fatal("a rested teacher asleep at the school door stayed asleep at 02:40")
	}
	if len(w.villagers[0].path) == 0 || w.villagers[0].shift.Goal == "school" {
		t.Fatalf("a rested teacher at 02:40 did not walk home: path=%d goal=%q", len(w.villagers[0].path), w.villagers[0].shift.Goal)
	}
	if w.villagers[0].shift.TX != 40 || w.villagers[0].shift.TY != 32 {
		t.Fatalf("a rested teacher at 02:40 walks to (%d,%d), want its home's door (40,32)", w.villagers[0].shift.TX, w.villagers[0].shift.TY)
	}
}

// TestSchoolTeacherSleepsAtHomeStaysAsleepAtHome — asleep at home the
// teacher stays asleep until 06:00.
func TestSchoolTeacherSleepsAtHomeStaysAsleepAtHome(t *testing.T) {
	w := schoolTeacherHomeWorld(t)
	w.villagers[0].X, w.villagers[0].Y = 41, 32 // at its home's door
	w.villagers[0].Sleeping, w.villagers[0].Action = true, "sleep"
	w.villagers[0].Energy = 80
	w.tick = 16 // 02:40
	w.shiftStep(0)
	if !w.villagers[0].Sleeping {
		t.Fatal("a teacher asleep at home rose at 02:40")
	}
	w.tick = 36 // 06:00
	w.shiftStep(0)
	if w.villagers[0].Sleeping {
		t.Fatal("a teacher at home stayed asleep at 06:00")
	}
}

// TestSchoolTeacherSleepsAtHomeChosenInMorningWalksToSchool — chosen as
// teacher in the morning, the teacher walks to the school.
func TestSchoolTeacherSleepsAtHomeChosenInMorningWalksToSchool(t *testing.T) {
	w := schoolTeacherHomeWorld(t)
	w.villagers[0].X, w.villagers[0].Y = 41, 32 // home, as after the night
	w.villagers[0].shift.Do = "teacher"
	w.tick = 36 // 06:00
	w.shiftStep(0)
	if len(w.villagers[0].path) == 0 || w.villagers[0].shift.Goal != "school" {
		t.Fatalf("the teacher chosen in the morning did not walk to the school: path=%d goal=%q", len(w.villagers[0].path), w.villagers[0].shift.Goal)
	}
}

// TestSchoolTeacherSleepsAtHomeNoHomeOrBurningHome — a teacher without
// a home, or whose home burns, sleeps where it stands and does not
// panic.
func TestSchoolTeacherSleepsAtHomeNoHomeOrBurningHome(t *testing.T) {
	w := schoolTeacherHomeWorld(t)
	w.villagers[0].Home = -1
	w.tick = 132 // 22:00
	w.shiftStep(0)
	if !w.villagers[0].Sleeping {
		t.Fatal("a teacher without a home at nightfall did not sleep where it stood")
	}
	if len(w.villagers[0].path) != 0 {
		t.Fatal("a teacher without a home walked somewhere")
	}

	w = schoolTeacherHomeWorld(t)
	w.buildings[w.villagers[0].Home].Burn = 1
	w.tick = 132
	w.shiftStep(0)
	if !w.villagers[0].Sleeping || len(w.villagers[0].path) != 0 {
		t.Fatalf("a teacher whose home burns at nightfall: sleeping=%v path=%d, want sleeping where it stood", w.villagers[0].Sleeping, len(w.villagers[0].path))
	}

	// Rested asleep away from home, the burning home is no home: it
	// stays asleep instead of rising to walk there.
	w = schoolTeacherHomeWorld(t)
	w.buildings[w.villagers[0].Home].Burn = 1
	w.villagers[0].X, w.villagers[0].Y = 20, 23
	w.villagers[0].Sleeping, w.villagers[0].Action = true, "sleep"
	w.villagers[0].Energy = 80
	w.tick = 16 // 02:40
	w.shiftStep(0)
	if !w.villagers[0].Sleeping {
		t.Fatal("a rested teacher with a burning home rose at 02:40 to walk to it")
	}
}

// TestSchoolTeacherSleepsAtHomeSaveAtNightLoadsAndMatches — a save at
// 02:40, on the walk home from the school door, loads and goes on to
// the same state.
func TestSchoolTeacherSleepsAtHomeSaveAtNightLoadsAndMatches(t *testing.T) {
	w := schoolTeacherHomeWorld(t)
	w.villagers[0].X, w.villagers[0].Y = 20, 23
	w.villagers[0].Sleeping, w.villagers[0].Action = true, "sleep"
	w.villagers[0].Energy = 80
	w.tick = 16 // 02:40
	w.shiftStep(0)
	if w.villagers[0].Sleeping || len(w.villagers[0].path) == 0 {
		t.Fatalf("the teacher did not rise and walk home at 02:40: sleeping=%v path=%d", w.villagers[0].Sleeping, len(w.villagers[0].path))
	}
	doc := w.Snapshot()
	loaded, err := LoadSave(doc)
	if err != nil {
		t.Fatalf("LoadSave: %v", err)
	}
	loaded.SetBrain(always("none"))
	for range 30 {
		w.Tick()
		loaded.Tick()
	}
	if loaded.StateHash() != w.StateHash() {
		t.Fatal("a world saved at 02:40 on the walk home does not go on to the same state")
	}
}
